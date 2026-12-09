package repositories

import (
	"context"

	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"

	"pos/api/internal/database"
	"pos/api/modules/reporting/internal/models"
)

type Repositories struct {
	Docs  database.Repo[models.Doc]
	Lines database.Repo[models.Line]
}

func New(db *database.DB) *Repositories {
	return &Repositories{
		Docs:  database.NewRepo[models.Doc](db, models.DocCollection),
		Lines: database.NewRepo[models.Line](db, models.LineCollection),
	}
}

func (r *Repositories) Indexes(ctx context.Context) error {
	for c, ix := range map[*mongo.Collection][]mongo.IndexModel{
		r.Docs.C: {
			database.Index(bson.D{{Key: "date", Value: 1}, {Key: "branch_id", Value: 1}}, false),
			database.Index(bson.D{{Key: "branch_id", Value: 1}, {Key: "date", Value: 1}}, false),
			database.Index(bson.D{{Key: "sale_id", Value: 1}}, false),
		},
		r.Lines.C: {
			database.Index(bson.D{{Key: "date", Value: 1}, {Key: "branch_id", Value: 1}}, false),
			database.Index(bson.D{{Key: "branch_id", Value: 1}, {Key: "date", Value: 1}}, false),
			database.Index(bson.D{{Key: "doc_id", Value: 1}}, false),
		},
	} {
		if _, err := c.Indexes().CreateMany(ctx, ix); err != nil {
			return err
		}
	}
	return nil
}

// Save upserts docs and lines. Ids are derived from the source records, so saving twice is harmless.
func (r *Repositories) Save(ctx context.Context, docs []models.Doc, lines []models.Line) error {
	if len(docs) > 0 {
		ws := make([]mongo.WriteModel, len(docs))
		for i, d := range docs {
			ws[i] = mongo.NewReplaceOneModel().SetFilter(bson.M{"_id": d.ID}).SetReplacement(d).SetUpsert(true)
		}
		if _, err := r.Docs.C.BulkWrite(ctx, ws, options.BulkWrite().SetOrdered(false)); err != nil {
			return err
		}
	}
	if len(lines) > 0 {
		ws := make([]mongo.WriteModel, len(lines))
		for i, l := range lines {
			ws[i] = mongo.NewReplaceOneModel().SetFilter(bson.M{"_id": l.ID}).SetReplacement(l).SetUpsert(true)
		}
		if _, err := r.Lines.C.BulkWrite(ctx, ws, options.BulkWrite().SetOrdered(false)); err != nil {
			return err
		}
	}
	return nil
}

// Aggregate runs a pipeline on c and decodes every result.
func Aggregate[T any](ctx context.Context, c *mongo.Collection, pipeline any) ([]T, error) {
	cur, err := c.Aggregate(ctx, pipeline)
	if err != nil {
		return nil, err
	}
	out := []T{}
	return out, cur.All(ctx, &out)
}
