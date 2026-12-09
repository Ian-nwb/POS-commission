package repositories

import (
	"context"
	"time"

	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"

	"pos/api/internal/database"
	"pos/api/modules/iam/internal/models"
)

type Repositories struct {
	Users  database.Repo[models.User]
	Roles  database.Repo[models.Role]
	Tokens database.Repo[models.RefreshToken]
}

func New(db *database.DB) *Repositories {
	return &Repositories{
		Users:  database.NewRepo[models.User](db, models.UserCollection),
		Roles:  database.NewRepo[models.Role](db, models.RoleCollection),
		Tokens: database.NewRepo[models.RefreshToken](db, models.RefreshTokenCollection),
	}
}

func (r *Repositories) Indexes(ctx context.Context) error {
	if _, err := r.Users.C.Indexes().CreateMany(ctx, []mongo.IndexModel{
		database.Index(bson.D{{Key: "username", Value: 1}}, true),
		database.Index(bson.D{{Key: "role_id", Value: 1}}, false),
		database.Index(bson.D{{Key: "branch_ids", Value: 1}}, false),
	}); err != nil {
		return err
	}
	if _, err := r.Roles.C.Indexes().CreateMany(ctx, []mongo.IndexModel{
		database.Index(bson.D{{Key: "name", Value: 1}}, true),
		{Keys: bson.D{{Key: "key", Value: 1}}, Options: options.Index().SetUnique(true).SetSparse(true)},
	}); err != nil {
		return err
	}
	_, err := r.Tokens.C.Indexes().CreateMany(ctx, []mongo.IndexModel{
		database.Index(bson.D{{Key: "family_id", Value: 1}}, false),
		database.Index(bson.D{{Key: "user_id", Value: 1}}, false),
		{Keys: bson.D{{Key: "expires_at", Value: 1}}, Options: options.Index().SetExpireAfterSeconds(0)},
	})
	return err
}

// UseToken atomically marks an unused, unrevoked token as used. ErrNoDocuments means
// the token is unknown, already used (possible theft) or revoked.
func (r *Repositories) UseToken(ctx context.Context, hash string, now time.Time) (models.RefreshToken, error) {
	var t models.RefreshToken
	err := r.Tokens.C.FindOneAndUpdate(ctx,
		bson.M{"_id": hash, "used_at": nil, "revoked_at": nil},
		bson.M{"$set": bson.M{"used_at": now}},
	).Decode(&t)
	return t, err
}

func (r *Repositories) RevokeFamily(ctx context.Context, family string, now time.Time) error {
	_, err := r.Tokens.C.UpdateMany(ctx, bson.M{"family_id": family, "revoked_at": nil}, bson.M{"$set": bson.M{"revoked_at": now}})
	return err
}

func (r *Repositories) RevokeUser(ctx context.Context, userID bson.ObjectID, now time.Time) error {
	_, err := r.Tokens.C.UpdateMany(ctx, bson.M{"user_id": userID, "revoked_at": nil}, bson.M{"$set": bson.M{"revoked_at": now}})
	return err
}

func (r *Repositories) CountUsers(ctx context.Context, filter any) (int64, error) {
	return r.Users.C.CountDocuments(ctx, filter)
}

func (r *Repositories) SetLastLogin(ctx context.Context, id bson.ObjectID, at time.Time) error {
	_, err := r.Users.C.UpdateOne(ctx, bson.M{"_id": id}, bson.M{"$set": bson.M{"last_login_at": at}})
	return err
}

func (r *Repositories) SetField(ctx context.Context, id bson.ObjectID, field string, value any, at time.Time) error {
	_, err := r.Users.C.UpdateOne(ctx, bson.M{"_id": id}, bson.M{"$set": bson.M{field: value, "updated_at": at}})
	return err
}

func (r *Repositories) DeleteRole(ctx context.Context, id bson.ObjectID) error {
	_, err := r.Roles.C.DeleteOne(ctx, bson.M{"_id": id})
	return err
}
