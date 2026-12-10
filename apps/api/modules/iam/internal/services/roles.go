package services

import (
	"context"
	"log/slog"
	"slices"
	"strings"

	"go.mongodb.org/mongo-driver/v2/bson"

	"pos/api/internal/core/auth"
	"pos/api/internal/database"
	"pos/api/internal/utils/apperror"
	"pos/api/modules/iam/internal/dto"
	"pos/api/modules/iam/internal/models"
)

func (s *Service) Permissions() []auth.Permission { return s.perms.List() }

func (s *Service) Roles(ctx context.Context) ([]models.Role, error) {
	return s.repo.Roles.All(ctx, bson.M{}, bson.D{{Key: "name", Value: 1}})
}

func (s *Service) checkPerms(ctx context.Context, perms []string) ([]string, error) {
	actor, _ := auth.FromContext(ctx)
	clean := slices.Compact(slices.Sorted(slices.Values(perms)))
	for _, p := range clean {
		if p == auth.AllPermissions || !s.perms.Known(p) {
			return nil, apperror.Field("permissions", "Unknown permission: "+p)
		}
	}
	if !canGrantPermissions(actor, clean) {
		return nil, apperror.Forbidden("You can't grant permissions you don't have.")
	}
	return clean, nil
}

func (s *Service) CreateRole(ctx context.Context, in dto.Role) (models.Role, error) {
	perms, err := s.checkPerms(ctx, in.Permissions)
	if err != nil {
		return models.Role{}, err
	}
	r := models.Role{ID: bson.NewObjectID(), Name: strings.TrimSpace(in.Name), Description: in.Description,
		Permissions: perms, CreatedAt: now(), UpdatedAt: now()}
	err = s.db.Tx(ctx, func(ctx context.Context) error {
		if err := s.repo.Roles.Insert(ctx, r); err != nil {
			return err
		}
		return s.audit.Record(ctx, "iam.role.create", "role", r.ID.Hex(), nil, r)
	})
	if database.IsDuplicate(err) {
		return r, apperror.Field("name", "A role with this name already exists.")
	}
	return r, err
}

func (s *Service) UpdateRole(ctx context.Context, id bson.ObjectID, in dto.Role) (models.Role, error) {
	before, err := s.repo.Roles.ByID(ctx, id)
	if database.IsNotFound(err) {
		return before, apperror.NotFound("Role")
	}
	if err != nil {
		return before, err
	}
	if before.Key == models.RoleOwner {
		return before, apperror.Forbidden("The Owner role always has every permission and can't be edited.")
	}
	actor, _ := auth.FromContext(ctx)
	if actor.RoleID == id.Hex() && !actor.Has(auth.AllPermissions) {
		return before, apperror.Forbidden("You can't edit your own role.")
	}
	if !canGrantPermissions(actor, before.Permissions) {
		return before, apperror.Forbidden("You can't edit a role with more permissions than your own.")
	}
	perms, err := s.checkPerms(ctx, in.Permissions)
	if err != nil {
		return before, err
	}
	after := before
	after.Name, after.Description, after.Permissions, after.UpdatedAt = strings.TrimSpace(in.Name), in.Description, perms, now()
	err = s.db.Tx(ctx, func(ctx context.Context) error {
		if err := s.repo.Roles.Replace(ctx, id, after); err != nil {
			return err
		}
		return s.audit.Record(ctx, "iam.role.update", "role", id.Hex(), before, after)
	})
	if database.IsDuplicate(err) {
		return after, apperror.Field("name", "A role with this name already exists.")
	}
	return after, err
}

func (s *Service) DeleteRole(ctx context.Context, id bson.ObjectID) error {
	r, err := s.repo.Roles.ByID(ctx, id)
	if database.IsNotFound(err) {
		return apperror.NotFound("Role")
	}
	if err != nil {
		return err
	}
	if r.System {
		return apperror.Conflict("ROLE_BUILT_IN", "Built-in roles can't be deleted.")
	}
	actor, _ := auth.FromContext(ctx)
	if !canGrantPermissions(actor, r.Permissions) {
		return apperror.Forbidden("You can't delete a role with more permissions than your own.")
	}
	n, err := s.repo.CountUsers(ctx, bson.M{"role_id": id})
	if err != nil {
		return err
	}
	if n > 0 {
		return apperror.Conflict("ROLE_IN_USE", "This role is assigned to users. Move them to another role first.")
	}
	return s.db.Tx(ctx, func(ctx context.Context) error {
		if err := s.repo.DeleteRole(ctx, id); err != nil {
			return err
		}
		return s.audit.Record(ctx, "iam.role.delete", "role", id.Hex(), r, nil)
	})
}

// defaultRoles are created once; after that, owners edit them freely.
var defaultRoles = []models.Role{
	{Key: models.RoleOwner, Name: "Owner", Description: "Everything, in every branch.", Permissions: []string{auth.AllPermissions}},
	{Key: "branch_manager", Name: "Branch Manager", Description: "Runs assigned branches and approves overrides.",
		Permissions: []string{"iam.users.view", "iam.users.manage", "org.registers.manage",
			"inventory.stock_in.create", "inventory.adjustments.create", "inventory.adjustments.approve",
			"inventory.counts.manage", "inventory.counts.post", "inventory.suppliers.manage", "inventory.settings.manage", "inventory.transfers.manage",
			"inventory.reports.view", "sales.view", "sales.exceptions.manage", "sales.sell", "sales.void.approve", "sales.return.approve",
			"sales.discount.approve", "sales.price.override", "sales.shift.approve", "possync.devices.manage", "reporting.view",
			"customers.view", "customers.manage", "customers.payments.record"}},
	{Key: "cashier", Name: "Cashier", Description: "Point of sale only, in assigned branches.", Permissions: []string{"sales.sell"}},
	{Key: "inventory_clerk", Name: "Inventory Clerk", Description: "Stock in, counts, transfers and adjustments.",
		Permissions: []string{"inventory.stock_in.create", "inventory.adjustments.create", "inventory.counts.manage", "inventory.suppliers.manage", "inventory.transfers.manage", "inventory.reports.view"}},
	{Key: "viewer", Name: "Viewer", Description: "Read-only reports and exports.", Permissions: []string{"sales.view", "reporting.view", "inventory.reports.view", "customers.view"}},
}

// Seed ensures the built-in roles exist and creates the first Owner account from config.
func (s *Service) Seed(ctx context.Context, log *slog.Logger) error {
	for _, r := range defaultRoles {
		_, err := s.repo.Roles.Get(ctx, bson.M{"key": r.Key})
		if err == nil {
			continue
		}
		if !database.IsNotFound(err) {
			return err
		}
		r.ID, r.System, r.CreatedAt, r.UpdatedAt = bson.NewObjectID(), true, now(), now()
		if err := s.repo.Roles.Insert(ctx, r); err != nil {
			return err
		}
	}

	n, err := s.repo.CountUsers(ctx, bson.M{})
	if err != nil || n > 0 {
		return err
	}
	if s.cfg.BootstrapOwnerUsername == "" || s.cfg.BootstrapOwnerPassword == "" {
		log.Warn("no users exist; set BOOTSTRAP_OWNER_USERNAME and BOOTSTRAP_OWNER_PASSWORD to create the first Owner")
		return nil
	}
	owner, err := s.repo.Roles.Get(ctx, bson.M{"key": models.RoleOwner})
	if err != nil {
		return err
	}
	h, err := hashSecret(s.cfg.BootstrapOwnerPassword)
	if err != nil {
		return err
	}
	u := models.User{ID: bson.NewObjectID(), Username: normalizeUsername(s.cfg.BootstrapOwnerUsername), Name: s.cfg.BootstrapOwnerName,
		PasswordHash: h, RoleID: owner.ID, AllBranches: true, BranchIDs: []bson.ObjectID{}, Status: models.StatusActive,
		CreatedAt: now(), UpdatedAt: now()}
	if err := s.repo.Users.Insert(ctx, u); err != nil {
		return err
	}
	log.Info("created first Owner account", "username", u.Username)
	return nil
}
