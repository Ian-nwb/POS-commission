package services

import (
	"context"
	"slices"
	"strings"

	"pos/api/internal/core/auth"
	"pos/api/internal/utils/apperror"
	"pos/api/modules/iam/internal/models"
)

func normalizeUsername(u string) string { return strings.ToLower(strings.TrimSpace(u)) }

// canGrantPermissions stops anyone from handing out permissions they don't hold themselves.
func canGrantPermissions(actor auth.Principal, perms []string) bool {
	if actor.Has(auth.AllPermissions) {
		return true
	}
	for _, p := range perms {
		if p == auth.AllPermissions || !actor.Has(p) {
			return false
		}
	}
	return true
}

// canManageUser checks the actor may assign this role and these branches.
func canManageUser(actor auth.Principal, role models.Role, allBranches bool, branchIDs []string) error {
	if !canGrantPermissions(actor, role.Permissions) {
		return apperror.Forbidden("You can't assign a role with more permissions than your own.")
	}
	if allBranches && !actor.AllBranches {
		return apperror.Forbidden("Only users with access to all branches can grant it.")
	}
	if !actor.AllBranches {
		for _, b := range branchIDs {
			if !slices.Contains(actor.BranchIDs, b) {
				return apperror.Forbidden("You can only assign branches you have access to.")
			}
		}
	}
	return nil
}

// validateBranches checks every branch ID exists and is active.
func (s *Service) validateBranches(ctx context.Context, allBranches bool, ids []string) error {
	if allBranches {
		return nil
	}
	if len(ids) == 0 {
		return apperror.Field("branch_ids", "Assign at least one branch.")
	}
	found, err := s.branches.Branches(ctx, ids)
	if err != nil {
		return err
	}
	active := 0
	for _, b := range found {
		if b.Active {
			active++
		}
	}
	if active != len(slices.Compact(slices.Sorted(slices.Values(ids)))) {
		return apperror.Field("branch_ids", "One or more branches don't exist or are archived.")
	}
	return nil
}
