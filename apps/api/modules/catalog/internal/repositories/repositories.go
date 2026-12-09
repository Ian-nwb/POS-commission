package repositories

import (
	"context"

	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"

	"pos/api/internal/database"
	"pos/api/modules/catalog/internal/models"
)

type Repositories struct {
	Categories   database.Repo[models.Category]
	Products     database.Repo[models.Product]
	PriceHistory database.Repo[models.PriceChange]
	Promos       database.Repo[models.Promo]
}

func New(db *database.DB) *Repositories {
	return &Repositories{
		Categories:   database.NewRepo[models.Category](db, models.CategoryCollection),
		Products:     database.NewRepo[models.Product](db, models.ProductCollection),
		PriceHistory: database.NewRepo[models.PriceChange](db, models.PriceHistoryCollection),
		Promos:       database.NewRepo[models.Promo](db, models.PromoCollection),
	}
}

func (r *Repositories) Indexes(ctx context.Context) error {
	barcodes := mongo.IndexModel{Keys: bson.D{{Key: "barcodes", Value: 1}},
		Options: options.Index().SetUnique(true).SetPartialFilterExpression(bson.M{"barcodes": bson.M{"$exists": true}})}
	for c, ix := range map[*mongo.Collection][]mongo.IndexModel{
		r.Categories.C: {database.Index(bson.D{{Key: "name", Value: 1}}, true), database.SinceIndex},
		r.Products.C: {
			database.Index(bson.D{{Key: "sku", Value: 1}}, true),
			barcodes,
			database.Index(bson.D{{Key: "status", Value: 1}, {Key: "name", Value: 1}}, false),
			database.Index(bson.D{{Key: "category_id", Value: 1}}, false),
			database.SinceIndex,
		},
		r.PriceHistory.C: {database.Index(bson.D{{Key: "product_id", Value: 1}, {Key: "at", Value: -1}}, false)},
		r.Promos.C:       {database.Index(bson.D{{Key: "ends_at", Value: 1}}, false), database.SinceIndex},
	} {
		if _, err := c.Indexes().CreateMany(ctx, ix); err != nil {
			return err
		}
	}
	return nil
}

// ByIDs returns the products with the given ids, in no particular order.
func (r *Repositories) ByIDs(ctx context.Context, ids []bson.ObjectID) ([]models.Product, error) {
	return r.Products.All(ctx, bson.M{"_id": bson.M{"$in": ids}}, nil)
}
