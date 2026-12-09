package models

import (
	"time"

	"go.mongodb.org/mongo-driver/v2/bson"
)

const DeviceCollection = "sync_devices"

// Device is a counter PC set up as a register. Its token is shown once; only the hash is kept.
type Device struct {
	ID              bson.ObjectID `bson:"_id" json:"id"`
	TokenHash       string        `bson:"token_hash" json:"-"`
	BranchID        bson.ObjectID `bson:"branch_id" json:"branch_id"`
	RegisterID      bson.ObjectID `bson:"register_id" json:"register_id"`
	Name            string        `bson:"name" json:"name"`
	CreatedBy       string        `bson:"created_by" json:"created_by"`
	CreatedAt       time.Time     `bson:"created_at" json:"created_at"`
	LastSeenAt      *time.Time    `bson:"last_seen_at" json:"last_seen_at"`
	LastPushAt      *time.Time    `bson:"last_push_at" json:"last_push_at"`
	LastPullAt      *time.Time    `bson:"last_pull_at" json:"last_pull_at"`
	AppVersion      string        `bson:"app_version" json:"app_version"`
	Pending         int           `bson:"pending" json:"pending"` // unsynced records the register reported
	OldestPendingAt *time.Time    `bson:"oldest_pending_at" json:"oldest_pending_at"`
	Persisted       *bool         `bson:"persisted" json:"persisted"` // browser storage persistence granted
	RevokedAt       *time.Time    `bson:"revoked_at" json:"revoked_at"`
	StaleNotifiedAt *time.Time    `bson:"stale_notified_at" json:"-"` // cleared by the next sync
	RevokedBy       string        `bson:"revoked_by,omitempty" json:"revoked_by,omitempty"`
}
