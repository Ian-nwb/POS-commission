// Package events is an in-process event bus backed by a transactional outbox.
//
// Publish stores the event in the caller's transaction, so an event exists if and
// only if the change that caused it was committed. A background dispatcher then
// delivers it to each subscribed consumer. A consumer's handler runs in a
// transaction together with the removal of that consumer from the event's
// pending list, which makes delivery effectively exactly-once for MongoDB writes.
package events

import (
	"context"
	"fmt"
	"log/slog"
	"maps"
	"slices"
	"sync"
	"time"

	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"

	"pos/api/internal/database"
)

const Collection = "outbox"

type Handler func(ctx context.Context, payload bson.Raw) error

type record struct {
	ID          bson.ObjectID `bson:"_id"`
	Type        string        `bson:"type"`
	Payload     bson.Raw      `bson:"payload"`
	OccurredAt  time.Time     `bson:"occurred_at"`
	Status      string        `bson:"status"` // pending | done
	Pending     []string      `bson:"pending"`
	Attempts    int           `bson:"attempts"`
	NextAt      time.Time     `bson:"next_at"`
	LockedUntil time.Time     `bson:"locked_until"`
	LastError   string        `bson:"last_error,omitempty"`
	DoneAt      *time.Time    `bson:"done_at,omitempty"`
}

type Bus struct {
	db   *database.DB
	c    *mongo.Collection
	log  *slog.Logger
	mu   sync.RWMutex
	subs map[string]map[string]Handler // event type -> consumer -> handler
	Poll time.Duration
}

func New(db *database.DB, log *slog.Logger) *Bus {
	return &Bus{db: db, c: db.Collection(Collection), log: log, subs: map[string]map[string]Handler{}, Poll: 500 * time.Millisecond}
}

func (b *Bus) Indexes(ctx context.Context) error {
	_, err := b.c.Indexes().CreateMany(ctx, []mongo.IndexModel{
		database.Index(bson.D{{Key: "status", Value: 1}, {Key: "next_at", Value: 1}, {Key: "_id", Value: 1}}, false),
		{Keys: bson.D{{Key: "done_at", Value: 1}}, Options: options.Index().SetExpireAfterSeconds(30 * 24 * 3600)},
	})
	return err
}

// Subscribe registers a consumer. Call it at boot, before any Publish.
func (b *Bus) Subscribe(eventType, consumer string, h Handler) {
	b.mu.Lock()
	defer b.mu.Unlock()
	if b.subs[eventType] == nil {
		b.subs[eventType] = map[string]Handler{}
	}
	b.subs[eventType][consumer] = h
}

// Publish stores an event. Pass the transaction ctx so the event commits with the change.
func (b *Bus) Publish(ctx context.Context, eventType string, payload any) error {
	b.mu.RLock()
	consumers := slices.Sorted(maps.Keys(b.subs[eventType]))
	b.mu.RUnlock()
	if len(consumers) == 0 {
		return nil
	}
	raw, err := bson.Marshal(payload)
	if err != nil {
		return fmt.Errorf("event %s payload: %w", eventType, err)
	}
	now := time.Now().UTC()
	_, err = b.c.InsertOne(ctx, record{ID: bson.NewObjectID(), Type: eventType, Payload: raw, OccurredAt: now,
		Status: "pending", Pending: consumers, NextAt: now})
	return err
}

// Run dispatches events until ctx is cancelled.
func (b *Bus) Run(ctx context.Context) {
	t := time.NewTicker(b.Poll)
	defer t.Stop()
	for {
		b.Drain(ctx)
		select {
		case <-ctx.Done():
			return
		case <-t.C:
		}
	}
}

// Drain delivers every event that is due right now.
func (b *Bus) Drain(ctx context.Context) {
	for ctx.Err() == nil {
		rec, err := b.claim(ctx)
		if err != nil {
			if !database.IsNotFound(err) {
				b.log.Error("outbox claim", "err", err)
			}
			return
		}
		b.deliver(ctx, rec)
	}
}

func (b *Bus) claim(ctx context.Context) (record, error) {
	now := time.Now().UTC()
	var rec record
	err := b.c.FindOneAndUpdate(ctx,
		bson.M{"status": "pending", "next_at": bson.M{"$lte": now}, "locked_until": bson.M{"$lte": now}},
		bson.M{"$set": bson.M{"locked_until": now.Add(30 * time.Second)}},
		options.FindOneAndUpdate().SetSort(bson.D{{Key: "_id", Value: 1}}).SetReturnDocument(options.After),
	).Decode(&rec)
	return rec, err
}

func (b *Bus) deliver(ctx context.Context, rec record) {
	failed := false
	for _, consumer := range rec.Pending {
		b.mu.RLock()
		h := b.subs[rec.Type][consumer]
		b.mu.RUnlock()
		if h == nil {
			b.log.Warn("outbox consumer not registered (module disabled?)", "type", rec.Type, "consumer", consumer)
			failed = true
			continue
		}
		err := b.db.Tx(ctx, func(tx context.Context) error {
			if err := h(tx, rec.Payload); err != nil {
				return err
			}
			_, err := b.c.UpdateOne(tx, bson.M{"_id": rec.ID}, bson.M{"$pull": bson.M{"pending": consumer}})
			return err
		})
		if err != nil {
			failed = true
			b.log.Error("event handler failed", "type", rec.Type, "consumer", consumer, "event", rec.ID.Hex(), "err", err)
			rec.LastError = consumer + ": " + err.Error()
		}
	}

	now := time.Now().UTC()
	if !failed {
		_, err := b.c.UpdateOne(ctx, bson.M{"_id": rec.ID, "pending": bson.M{"$size": 0}},
			bson.M{"$set": bson.M{"status": "done", "done_at": now, "locked_until": time.Time{}}})
		if err != nil {
			b.log.Error("outbox mark done", "err", err)
		}
		return
	}
	backoff := min(time.Duration(1<<min(rec.Attempts, 9))*time.Second, 5*time.Minute)
	_, err := b.c.UpdateOne(ctx, bson.M{"_id": rec.ID}, bson.M{
		"$inc": bson.M{"attempts": 1},
		"$set": bson.M{"next_at": now.Add(backoff), "locked_until": time.Time{}, "last_error": rec.LastError},
	})
	if err != nil {
		b.log.Error("outbox reschedule", "err", err)
	}
}
