package database

import (
	"context"
	"regexp"
	"strings"

	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"

	"pos/api/internal/utils/pagination"
)

// Repo is the shared CRUD base that module repositories embed.
type Repo[T any] struct{ C *mongo.Collection }

func NewRepo[T any](db *DB, collection string) Repo[T] { return Repo[T]{C: db.Collection(collection)} }

func (r Repo[T]) Get(ctx context.Context, filter any) (T, error) {
	var v T
	err := r.C.FindOne(ctx, filter).Decode(&v)
	return v, err
}

func (r Repo[T]) ByID(ctx context.Context, id bson.ObjectID) (T, error) {
	return r.Get(ctx, bson.M{"_id": id})
}

func (r Repo[T]) All(ctx context.Context, filter any, sort bson.D) ([]T, error) {
	opts := options.Find()
	if len(sort) > 0 {
		opts.SetSort(sort)
	}
	cur, err := r.C.Find(ctx, filter, opts)
	if err != nil {
		return nil, err
	}
	out := []T{}
	err = cur.All(ctx, &out)
	return out, err
}

// Page returns one page plus the total count. sortable maps API sort keys to document fields.
func (r Repo[T]) Page(ctx context.Context, filter any, p pagination.Params, sortable map[string]string, def bson.D) ([]T, int64, error) {
	sort := def
	if field, ok := sortable[strings.TrimPrefix(p.Sort, "-")]; ok {
		dir := 1
		if strings.HasPrefix(p.Sort, "-") {
			dir = -1
		}
		sort = bson.D{{Key: field, Value: dir}, {Key: "_id", Value: 1}}
	}
	total, err := r.C.CountDocuments(ctx, filter)
	if err != nil {
		return nil, 0, err
	}
	cur, err := r.C.Find(ctx, filter, options.Find().SetSort(sort).SetSkip(p.Skip()).SetLimit(int64(p.Limit)))
	if err != nil {
		return nil, 0, err
	}
	out := []T{}
	err = cur.All(ctx, &out)
	return out, total, err
}

func (r Repo[T]) Insert(ctx context.Context, v T) error {
	_, err := r.C.InsertOne(ctx, v)
	return err
}

// Replace overwrites the document with the given id; it returns ErrNoDocuments if missing.
func (r Repo[T]) Replace(ctx context.Context, id any, v T) error {
	res, err := r.C.ReplaceOne(ctx, bson.M{"_id": id}, v)
	if err == nil && res.MatchedCount == 0 {
		return mongo.ErrNoDocuments
	}
	return err
}

// Search builds a case-insensitive "contains" filter over the given fields.
func Search(q string, fields ...string) bson.M {
	if q == "" {
		return bson.M{}
	}
	rx := bson.Regex{Pattern: regexp.QuoteMeta(q), Options: "i"}
	or := make(bson.A, len(fields))
	for i, f := range fields {
		or[i] = bson.M{f: rx}
	}
	return bson.M{"$or": or}
}
