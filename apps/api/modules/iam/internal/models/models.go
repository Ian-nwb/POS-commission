package models

import (
	"time"

	"go.mongodb.org/mongo-driver/v2/bson"
)

const (
	UserCollection         = "iam_users"
	RoleCollection         = "iam_roles"
	RefreshTokenCollection = "iam_refresh_tokens"
	StatusActive           = "active"
	StatusArchived         = "archived"
	RoleOwner              = "owner"
)

type User struct {
	ID           bson.ObjectID   `bson:"_id" json:"id"`
	Username     string          `bson:"username" json:"username"`
	Name         string          `bson:"name" json:"name"`
	PasswordHash string          `bson:"password_hash" json:"-"`
	PINHash      string          `bson:"pin_hash,omitempty" json:"-"`
	RoleID       bson.ObjectID   `bson:"role_id" json:"role_id"`
	AllBranches  bool            `bson:"all_branches" json:"all_branches"`
	BranchIDs    []bson.ObjectID `bson:"branch_ids" json:"branch_ids"`
	Status       string          `bson:"status" json:"status"`
	LastLoginAt  *time.Time      `bson:"last_login_at,omitempty" json:"last_login_at"`
	CreatedAt    time.Time       `bson:"created_at" json:"created_at"`
	UpdatedAt    time.Time       `bson:"updated_at" json:"updated_at"`
}

// HasPIN is exposed so the UI can show whether a PIN is set without revealing it.
func (u User) HasPIN() bool { return u.PINHash != "" }

// AuditView is what goes into the audit log: never password or PIN hashes.
func (u User) AuditView() map[string]any {
	return map[string]any{"username": u.Username, "name": u.Name, "role_id": u.RoleID.Hex(),
		"all_branches": u.AllBranches, "branch_ids": u.BranchIDs, "status": u.Status, "has_pin": u.HasPIN()}
}

type Role struct {
	ID          bson.ObjectID `bson:"_id" json:"id"`
	Key         string        `bson:"key,omitempty" json:"key,omitempty"` // set on built-in roles
	Name        string        `bson:"name" json:"name"`
	Description string        `bson:"description" json:"description"`
	Permissions []string      `bson:"permissions" json:"permissions"`
	System      bool          `bson:"system" json:"system"`
	CreatedAt   time.Time     `bson:"created_at" json:"created_at"`
	UpdatedAt   time.Time     `bson:"updated_at" json:"updated_at"`
}

type RefreshToken struct {
	ID        string        `bson:"_id"` // sha256 of the token
	UserID    bson.ObjectID `bson:"user_id"`
	FamilyID  string        `bson:"family_id"`
	ExpiresAt time.Time     `bson:"expires_at"`
	UsedAt    *time.Time    `bson:"used_at,omitempty"`
	RevokedAt *time.Time    `bson:"revoked_at,omitempty"`
	CreatedAt time.Time     `bson:"created_at"`
	UserAgent string        `bson:"user_agent,omitempty"`
}
