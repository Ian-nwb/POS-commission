package repositories

import (
	"context"

	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"

	"pos/api/internal/database"
	"pos/api/modules/sales/internal/models"
)

type Repositories struct {
	Sales         database.Repo[models.Sale]
	Returns       database.Repo[models.Return]
	Shifts        database.Repo[models.Shift]
	CashMovements database.Repo[models.CashMovement]
	Exceptions    database.Repo[models.Exception]
	Approvals     database.Repo[models.Approval]
	Settings      database.Repo[models.Settings]
}

func New(db *database.DB) *Repositories {
	return &Repositories{
		Sales:         database.NewRepo[models.Sale](db, models.SaleCollection),
		Returns:       database.NewRepo[models.Return](db, models.ReturnCollection),
		Shifts:        database.NewRepo[models.Shift](db, models.ShiftCollection),
		CashMovements: database.NewRepo[models.CashMovement](db, models.CashMovementCollection),
		Exceptions:    database.NewRepo[models.Exception](db, models.ExceptionCollection),
		Approvals:     database.NewRepo[models.Approval](db, models.ApprovalCollection),
		Settings:      database.NewRepo[models.Settings](db, models.SettingsCollection),
	}
}

func (r *Repositories) Indexes(ctx context.Context) error {
	ix := func(keys ...string) mongo.IndexModel {
		d := bson.D{}
		for _, k := range keys {
			dir := 1
			if k[0] == '-' {
				k, dir = k[1:], -1
			}
			d = append(d, bson.E{Key: k, Value: dir})
		}
		return database.Index(d, false)
	}
	for c, list := range map[*mongo.Collection][]mongo.IndexModel{
		r.Sales.C: {
			ix("branch_id", "-at"),
			ix("register_id", "number"),
			ix("shift_id"),
			ix("branch_id", "exception_codes", "-at"),
		},
		r.Returns.C:       {ix("branch_id", "-at"), ix("sale_id"), ix("shift_id"), ix("register_id", "number")},
		r.Shifts.C:        {ix("branch_id", "-opened_at"), ix("register_id", "status")},
		r.CashMovements.C: {ix("shift_id")},
		r.Exceptions.C:    {ix("branch_id", "status", "-created_at")},
		r.Approvals.C:     {ix("branch_id", "-at")},
	} {
		if _, err := c.Indexes().CreateMany(ctx, list); err != nil {
			return err
		}
	}
	return nil
}

func (r *Repositories) EnsureSettings(ctx context.Context, def models.Settings) error {
	_, err := r.Settings.C.UpdateOne(ctx, bson.M{"_id": def.ID}, bson.M{"$setOnInsert": def}, options.UpdateOne().SetUpsert(true))
	return err
}
