package database

import (
	"context"
	"errors"
	"fmt"
	"time"

	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
)

type DB struct {
	Client *mongo.Client
	*mongo.Database
}

func Connect(ctx context.Context, uri, name string) (*DB, error) {
	client, err := mongo.Connect(options.Client().ApplyURI(uri).SetTimeout(15 * time.Second))
	if err != nil {
		return nil, fmt.Errorf("mongo connect: %w", err)
	}
	if err := client.Ping(ctx, nil); err != nil {
		return nil, fmt.Errorf("mongo ping: %w", err)
	}
	return &DB{Client: client, Database: client.Database(name)}, nil
}

// Tx runs fn inside a multi-document transaction. Repositories must use the ctx passed to fn.
func (db *DB) Tx(ctx context.Context, fn func(ctx context.Context) error) error {
	sess, err := db.Client.StartSession()
	if err != nil {
		return err
	}
	defer sess.EndSession(ctx)
	_, err = sess.WithTransaction(ctx, func(ctx context.Context) (any, error) {
		return nil, fn(ctx)
	})
	return err
}

// Index is a shorthand for a single index definition.
func Index(keys bson.D, unique bool) mongo.IndexModel {
	m := mongo.IndexModel{Keys: keys}
	if unique {
		m.Options = options.Index().SetUnique(true)
	}
	return m
}

func IsNotFound(err error) bool { return errors.Is(err, mongo.ErrNoDocuments) }

func IsDuplicate(err error) bool { return mongo.IsDuplicateKeyError(err) }

// IDs parses hex strings into ObjectIDs, failing on the first invalid one.
func IDs(hex []string) ([]bson.ObjectID, error) {
	out := make([]bson.ObjectID, 0, len(hex))
	for _, h := range hex {
		id, err := bson.ObjectIDFromHex(h)
		if err != nil {
			return nil, fmt.Errorf("invalid id %q", h)
		}
		out = append(out, id)
	}
	return out, nil
}
