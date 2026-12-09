package repositories

import (
	"context"

	"go.mongodb.org/mongo-driver/v2/bson"

	"go.mongodb.org/mongo-driver/v2/mongo"

	"pos/api/internal/database"
	"pos/api/modules/possync/internal/models"
)

type Repositories struct {
	Devices database.Repo[models.Device]
}

func New(db *database.DB) *Repositories {
	return &Repositories{Devices: database.NewRepo[models.Device](db, models.DeviceCollection)}
}

func (r *Repositories) Indexes(ctx context.Context) error {
	_, err := r.Devices.C.Indexes().CreateMany(ctx, []mongo.IndexModel{
		database.Index(bson.D{{Key: "token_hash", Value: 1}}, true),
		database.Index(bson.D{{Key: "branch_id", Value: 1}, {Key: "register_id", Value: 1}}, false),
	})
	return err
}
