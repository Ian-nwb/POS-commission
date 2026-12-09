// Package contract is the only part of the possync module other modules may import.
package contract

import "time"

// EventRegisterStale is raised once when a register with unsynced records or an open shift
// stops syncing for longer than the stale threshold. It is raised again only after it syncs.
const EventRegisterStale = "possync.register_stale"

type RegisterStale struct {
	BranchID     string    `bson:"branch_id"`
	RegisterID   string    `bson:"register_id"`
	RegisterName string    `bson:"register_name"`
	RegisterCode string    `bson:"register_code"`
	LastSeenAt   time.Time `bson:"last_seen_at"`
	Pending      int       `bson:"pending"`
	OpenShift    bool      `bson:"open_shift"`
}
