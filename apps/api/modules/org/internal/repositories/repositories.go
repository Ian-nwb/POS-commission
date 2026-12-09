package repositories

import (
	"context"

	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"

	"pos/api/internal/database"
	"pos/api/modules/org/internal/models"
)

type Repositories struct {
	Company        database.Repo[models.Company]
	Branches       database.Repo[models.Branch]
	Registers      database.Repo[models.Register]
	PaymentMethods database.Repo[models.PaymentMethod]
	TaxRates       database.Repo[models.TaxRate]
	DiscountTypes  database.Repo[models.DiscountType]
	Notifications  database.Repo[models.Notification]
}

func New(db *database.DB) *Repositories {
	return &Repositories{
		Company:        database.NewRepo[models.Company](db, models.CompanyCollection),
		Branches:       database.NewRepo[models.Branch](db, models.BranchCollection),
		Registers:      database.NewRepo[models.Register](db, models.RegisterCollection),
		PaymentMethods: database.NewRepo[models.PaymentMethod](db, models.PaymentMethodCollection),
		TaxRates:       database.NewRepo[models.TaxRate](db, models.TaxRateCollection),
		DiscountTypes:  database.NewRepo[models.DiscountType](db, models.DiscountTypeCollection),
		Notifications:  database.NewRepo[models.Notification](db, models.NotificationCollection),
	}
}

func (r *Repositories) Indexes(ctx context.Context) error {
	for c, ix := range map[*mongo.Collection][]mongo.IndexModel{
		r.Branches.C:       {database.Index(bson.D{{Key: "code", Value: 1}}, true)},
		r.Registers.C:      {database.Index(bson.D{{Key: "branch_id", Value: 1}, {Key: "code", Value: 1}}, true)},
		r.PaymentMethods.C: {database.Index(bson.D{{Key: "name", Value: 1}}, true)},
		r.TaxRates.C:       {database.Index(bson.D{{Key: "name", Value: 1}}, true)},
		r.DiscountTypes.C:  {database.Index(bson.D{{Key: "name", Value: 1}}, true)},
		r.Notifications.C: {
			database.Index(bson.D{{Key: "branch_id", Value: 1}, {Key: "created_at", Value: -1}}, false),
			// Old notifications expire after 90 days.
			{Keys: bson.D{{Key: "created_at", Value: 1}}, Options: options.Index().SetExpireAfterSeconds(90 * 24 * 3600)},
		},
	} {
		if _, err := c.Indexes().CreateMany(ctx, ix); err != nil {
			return err
		}
	}
	return nil
}

// ClearDefaultTax unsets is_default on every tax rate except keep.
func (r *Repositories) ClearDefaultTax(ctx context.Context, keep bson.ObjectID) error {
	_, err := r.TaxRates.C.UpdateMany(ctx, bson.M{"_id": bson.M{"$ne": keep}, "is_default": true},
		bson.M{"$set": bson.M{"is_default": false}})
	return err
}

func (r *Repositories) EnsureCompany(ctx context.Context, c models.Company) error {
	_, err := r.Company.C.UpdateOne(ctx, bson.M{"_id": models.CompanyID}, bson.M{"$setOnInsert": c},
		optsUpsert())
	return err
}

func (r *Repositories) EnsureCashMethod(ctx context.Context, m models.PaymentMethod) error {
	_, err := r.PaymentMethods.C.UpdateOne(ctx, bson.M{"system": true, "kind": models.PaymentKindCash},
		bson.M{"$setOnInsert": m}, optsUpsert())
	return err
}
