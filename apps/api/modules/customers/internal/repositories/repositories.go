package repositories

import (
	"context"

	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"

	"pos/api/internal/database"
	"pos/api/modules/customers/internal/models"
)

type Repositories struct {
	Customers database.Repo[models.Customer]
	Entries   database.Repo[models.Entry]
}

func New(db *database.DB) *Repositories {
	return &Repositories{
		Customers: database.NewRepo[models.Customer](db, models.CustomerCollection),
		Entries:   database.NewRepo[models.Entry](db, models.EntryCollection),
	}
}

func (r *Repositories) Indexes(ctx context.Context) error {
	if _, err := r.Customers.C.Indexes().CreateMany(ctx, []mongo.IndexModel{
		database.Index(bson.D{{Key: "name", Value: 1}}, true),
		database.Index(bson.D{{Key: "active", Value: 1}, {Key: "credit_limit", Value: 1}}, false),
	}); err != nil {
		return err
	}
	_, err := r.Entries.C.Indexes().CreateMany(ctx, []mongo.IndexModel{
		database.Index(bson.D{{Key: "customer_id", Value: 1}, {Key: "at", Value: -1}}, false),
		// One entry per source document and kind: a redelivered event can't post twice.
		database.Index(bson.D{{Key: "type", Value: 1}, {Key: "ref_id", Value: 1}}, true),
	})
	return err
}
