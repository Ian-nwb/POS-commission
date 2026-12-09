package database

import (
	"context"
	"time"

	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
)

// Key is a position in a change feed ordered by (updated_at, _id).
// The zero Key is the start of the feed; a Key with an empty ID resumes at At, inclusive.
type Key struct {
	At time.Time `json:"t"`
	ID string    `json:"id,omitempty"`
}

// SinceIndex is the index a collection needs to serve Since efficiently.
var SinceIndex = Index(bson.D{{Key: "updated_at", Value: 1}, {Key: "_id", Value: 1}}, false)

// Since returns up to limit documents matching filter that come after key in (updated_at, _id) order.
func Since[T any](ctx context.Context, c *mongo.Collection, filter bson.M, after Key, limit int) ([]T, error) {
	pos := bson.M{"updated_at": bson.M{"$gte": after.At}}
	if after.ID != "" {
		var id any = after.ID
		if oid, err := bson.ObjectIDFromHex(after.ID); err == nil {
			id = oid
		}
		pos = bson.M{"$or": bson.A{
			bson.M{"updated_at": bson.M{"$gt": after.At}},
			bson.M{"updated_at": after.At, "_id": bson.M{"$gt": id}},
		}}
	}
	f := bson.M{"$and": bson.A{pos, filter}}
	cur, err := c.Find(ctx, f, options.Find().SetSort(bson.D{{Key: "updated_at", Value: 1}, {Key: "_id", Value: 1}}).SetLimit(int64(limit)))
	if err != nil {
		return nil, err
	}
	out := []T{}
	err = cur.All(ctx, &out)
	return out, err
}
