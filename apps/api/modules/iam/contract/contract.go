// Package contract is the only part of the iam module other modules may import.
package contract

import (
	"context"
	"slices"
)

type User struct {
	ID          string
	Username    string
	Name        string
	Active      bool
	Permissions []string // from the user's role; "*" means everything
	AllBranches bool
	BranchIDs   []string
	PINHash     string // bcrypt; empty if no PIN is set
}

// Has reports whether the user holds the permission.
func (u User) Has(perm string) bool {
	return slices.Contains(u.Permissions, "*") || slices.Contains(u.Permissions, perm)
}

// InBranch reports whether the user may work in the branch.
func (u User) InBranch(branchID string) bool {
	return u.AllBranches || slices.Contains(u.BranchIDs, branchID)
}

type Reader interface {
	// Users returns the users with the given IDs; unknown IDs are simply absent.
	Users(ctx context.Context, ids []string) ([]User, error)
	// BranchUsers returns every user who may work in the branch, active or not.
	BranchUsers(ctx context.Context, branchID string) ([]User, error)
}
