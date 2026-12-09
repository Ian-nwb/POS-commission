package events

import (
	"context"
	"errors"
	"io"
	"log/slog"
	"os"
	"testing"

	"go.mongodb.org/mongo-driver/v2/bson"

	"pos/api/internal/database"
)

// Needs a MongoDB replica set: MONGO_TEST_URI=mongodb://127.0.0.1:27017/?replicaSet=rs0
func testDB(t *testing.T) *database.DB {
	uri := os.Getenv("MONGO_TEST_URI")
	if uri == "" {
		t.Skip("MONGO_TEST_URI not set")
	}
	db, err := database.Connect(context.Background(), uri, "pos_test_events")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = db.Drop(context.Background()) })
	return db
}

func TestOutboxDeliversOnceAndRetries(t *testing.T) {
	ctx := context.Background()
	db := testDB(t)
	bus := New(db, slog.New(slog.NewTextHandler(io.Discard, nil)))
	if err := bus.Indexes(ctx); err != nil {
		t.Fatal(err)
	}

	type payload struct{ N int }
	var okCalls, flakyCalls int
	bus.Subscribe("test.happened", "ok", func(ctx context.Context, raw bson.Raw) error {
		okCalls++
		_, err := db.Collection("side_effects").InsertOne(ctx, bson.M{"consumer": "ok"})
		return err
	})
	bus.Subscribe("test.happened", "flaky", func(ctx context.Context, raw bson.Raw) error {
		flakyCalls++
		if flakyCalls == 1 {
			return errors.New("temporary failure")
		}
		var p payload
		if err := bson.Unmarshal(raw, &p); err != nil || p.N != 7 {
			t.Errorf("payload = %+v, %v", p, err)
		}
		return nil
	})

	// An event published inside a rolled-back transaction must never be delivered.
	_ = db.Tx(ctx, func(ctx context.Context) error {
		if err := bus.Publish(ctx, "test.happened", payload{N: 1}); err != nil {
			t.Fatal(err)
		}
		return errors.New("rollback")
	})
	if err := db.Tx(ctx, func(ctx context.Context) error { return bus.Publish(ctx, "test.happened", payload{N: 7}) }); err != nil {
		t.Fatal(err)
	}

	bus.Drain(ctx) // ok succeeds, flaky fails and is rescheduled
	if _, err := db.Collection(Collection).UpdateMany(ctx, bson.M{}, bson.M{"$set": bson.M{"next_at": bson.DateTime(0)}}); err != nil {
		t.Fatal(err)
	}
	bus.Drain(ctx) // only flaky is retried
	bus.Drain(ctx) // nothing left

	if okCalls != 1 || flakyCalls != 2 {
		t.Fatalf("calls ok=%d flaky=%d, want 1 and 2", okCalls, flakyCalls)
	}
	n, _ := db.Collection("side_effects").CountDocuments(ctx, bson.M{})
	if n != 1 {
		t.Fatalf("side effects = %d, want 1", n)
	}
	var rec record
	if err := db.Collection(Collection).FindOne(ctx, bson.M{}).Decode(&rec); err != nil {
		t.Fatal(err)
	}
	if rec.Status != "done" || len(rec.Pending) != 0 || rec.Attempts != 1 {
		t.Fatalf("record = status %s pending %v attempts %d", rec.Status, rec.Pending, rec.Attempts)
	}
}
