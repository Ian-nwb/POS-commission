package database

import (
	"context"

	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
)

// NextSeq atomically increments and returns the counter key in the given
// (module-owned) collection. Use it inside the transaction that consumes the number.
func NextSeq(ctx context.Context, c *mongo.Collection, key string) (int64, error) {
	var doc struct {
		Seq int64 `bson:"seq"`
	}
	err := c.FindOneAndUpdate(ctx, bson.M{"_id": key}, bson.M{"$inc": bson.M{"seq": 1}},
		options.FindOneAndUpdate().SetUpsert(true).SetReturnDocument(options.After)).Decode(&doc)
	return doc.Seq, err
}
