// Package audit records who changed what. Services call Record inside the same
// context (and transaction, when there is one) as the change itself.
package audit

import (
	"context"
	"time"

	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"

	"pos/api/internal/core/auth"
	"pos/api/internal/database"
)

const Collection = "audit_log"

type Entry struct {
	ID       bson.ObjectID `bson:"_id"`
	At       time.Time     `bson:"at"`
	ActorID  string        `bson:"actor_id,omitempty"`
	Actor    string        `bson:"actor,omitempty"`
	BranchID string        `bson:"branch_id,omitempty"`
	Action   string        `bson:"action"` // e.g. "iam.user.create"
	Entity   string        `bson:"entity"`
	EntityID string        `bson:"entity_id,omitempty"`
	Before   any           `bson:"before,omitempty"`
	After    any           `bson:"after,omitempty"`
}

type Recorder struct{ c *mongo.Collection }

func New(db *database.DB) *Recorder { return &Recorder{c: db.Collection(Collection)} }

func (r *Recorder) Indexes(ctx context.Context) error {
	_, err := r.c.Indexes().CreateMany(ctx, []mongo.IndexModel{
		database.Index(bson.D{{Key: "at", Value: -1}}, false),
		database.Index(bson.D{{Key: "entity", Value: 1}, {Key: "entity_id", Value: 1}}, false),
		database.Index(bson.D{{Key: "actor_id", Value: 1}, {Key: "at", Value: -1}}, false),
	})
	return err
}

func (r *Recorder) Record(ctx context.Context, action, entity, entityID string, before, after any) error {
	e := Entry{ID: bson.NewObjectID(), At: time.Now().UTC(), Action: action, Entity: entity, EntityID: entityID,
		Before: before, After: after, BranchID: auth.BranchFrom(ctx)}
	if p, ok := auth.FromContext(ctx); ok {
		e.ActorID, e.Actor = p.UserID, p.Username
	}
	_, err := r.c.InsertOne(ctx, e)
	return err
}
