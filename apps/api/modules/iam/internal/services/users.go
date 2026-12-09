package services

import (
	"context"
	"strings"

	"go.mongodb.org/mongo-driver/v2/bson"

	"pos/api/internal/core/auth"
	"pos/api/internal/database"
	"pos/api/internal/utils/apperror"
	"pos/api/internal/utils/export"
	"pos/api/internal/utils/pagination"
	"pos/api/modules/iam/internal/dto"
	"pos/api/modules/iam/internal/models"
)

var userSort = map[string]string{"username": "username", "name": "name", "status": "status", "created_at": "created_at", "last_login_at": "last_login_at"}

// visibleUsers limits a caller without all-branch access to users who share one of their branches.
func visibleUsers(ctx context.Context, status string) (bson.M, error) {
	p, _ := auth.FromContext(ctx)
	f := bson.M{}
	if status == models.StatusActive || status == models.StatusArchived {
		f["status"] = status
	}
	if !p.AllBranches {
		ids, err := database.IDs(p.BranchIDs)
		if err != nil {
			return nil, err
		}
		f["all_branches"] = false
		f["branch_ids"] = bson.M{"$in": ids}
	}
	return f, nil
}

// ListUsers lists the users the caller may see. branch, when set, keeps those assigned to that
// branch by name (not all-branches users).
func (s *Service) ListUsers(ctx context.Context, p pagination.Params, status, branch string) (pagination.List[dto.UserResponse], error) {
	f, err := visibleUsers(ctx, status)
	if err != nil {
		return pagination.List[dto.UserResponse]{}, err
	}
	if branch != "" {
		b, err := bson.ObjectIDFromHex(branch)
		if err != nil {
			return pagination.List[dto.UserResponse]{}, apperror.Field("branch", "Unknown branch.")
		}
		f = bson.M{"$and": bson.A{f, bson.M{"branch_ids": b}}}
	}
	if q := database.Search(p.Q, "username", "name"); len(q) > 0 {
		f = bson.M{"$and": bson.A{f, q}}
	}
	us, total, err := s.repo.Users.Page(ctx, f, p, userSort, bson.D{{Key: "name", Value: 1}})
	out := make([]dto.UserResponse, len(us))
	for i, u := range us {
		out[i] = dto.NewUserResponse(u)
	}
	return pagination.NewList(out, p, total), err
}

func (s *Service) GetUser(ctx context.Context, id bson.ObjectID) (models.User, error) {
	f, err := visibleUsers(ctx, "")
	if err != nil {
		return models.User{}, err
	}
	f["_id"] = id
	u, err := s.repo.Users.Get(ctx, f)
	if database.IsNotFound(err) {
		return u, apperror.NotFound("User")
	}
	return u, err
}

func (s *Service) role(ctx context.Context, hexID string) (models.Role, error) {
	id, _ := bson.ObjectIDFromHex(hexID)
	r, err := s.repo.Roles.ByID(ctx, id)
	if database.IsNotFound(err) {
		return r, apperror.Field("role_id", "Role not found.")
	}
	return r, err
}

func (s *Service) CreateUser(ctx context.Context, in dto.UserCreate) (models.User, error) {
	actor, _ := auth.FromContext(ctx)
	role, err := s.role(ctx, in.RoleID)
	if err != nil {
		return models.User{}, err
	}
	if err := canManageUser(actor, role, in.AllBranches, in.BranchIDs); err != nil {
		return models.User{}, err
	}
	if err := s.validateBranches(ctx, in.AllBranches, in.BranchIDs); err != nil {
		return models.User{}, err
	}
	u := models.User{ID: bson.NewObjectID(), Username: normalizeUsername(in.Username), Name: strings.TrimSpace(in.Name),
		RoleID: role.ID, AllBranches: in.AllBranches, Status: models.StatusActive, CreatedAt: now(), UpdatedAt: now()}
	if !in.AllBranches {
		u.BranchIDs, _ = database.IDs(in.BranchIDs)
	} else {
		u.BranchIDs = []bson.ObjectID{}
	}
	if u.PasswordHash, err = hashSecret(in.Password); err != nil {
		return u, err
	}
	if in.PIN != "" {
		if u.PINHash, err = hashSecret(in.PIN); err != nil {
			return u, err
		}
	}
	err = s.db.Tx(ctx, func(ctx context.Context) error {
		if err := s.repo.Users.Insert(ctx, u); err != nil {
			return err
		}
		return s.audit.Record(ctx, "iam.user.create", "user", u.ID.Hex(), nil, u.AuditView())
	})
	if database.IsDuplicate(err) {
		return u, apperror.Field("username", "This username is already taken.")
	}
	return u, err
}

func (s *Service) UpdateUser(ctx context.Context, id bson.ObjectID, in dto.UserUpdate) (models.User, error) {
	actor, _ := auth.FromContext(ctx)
	before, err := s.GetUser(ctx, id)
	if err != nil {
		return before, err
	}
	if actor.UserID == id.Hex() && (in.RoleID != before.RoleID.Hex() || in.Status != models.StatusActive ||
		in.AllBranches != before.AllBranches) {
		return before, apperror.Forbidden("You can't change your own role, branch access or status.")
	}
	current, err := s.repo.Roles.ByID(ctx, before.RoleID)
	if err != nil {
		return before, err
	}
	if err := canManageUser(actor, current, before.AllBranches, hexIDs(before.BranchIDs)); err != nil {
		return before, err
	}
	role, err := s.role(ctx, in.RoleID)
	if err != nil {
		return before, err
	}
	if err := canManageUser(actor, role, in.AllBranches, in.BranchIDs); err != nil {
		return before, err
	}
	if err := s.validateBranches(ctx, in.AllBranches, in.BranchIDs); err != nil {
		return before, err
	}
	after := before
	after.Name, after.RoleID, after.AllBranches, after.Status, after.UpdatedAt = strings.TrimSpace(in.Name), role.ID, in.AllBranches, in.Status, now()
	after.BranchIDs = []bson.ObjectID{}
	if !in.AllBranches {
		after.BranchIDs, _ = database.IDs(in.BranchIDs)
	}
	return after, s.db.Tx(ctx, func(ctx context.Context) error {
		if err := s.repo.Users.Replace(ctx, id, after); err != nil {
			return err
		}
		if after.Status != models.StatusActive || after.RoleID != before.RoleID {
			if err := s.repo.RevokeUser(ctx, id, now()); err != nil {
				return err
			}
		}
		return s.audit.Record(ctx, "iam.user.update", "user", id.Hex(), before.AuditView(), after.AuditView())
	})
}

// setSecret resets a password or PIN for a user the caller may manage.
func (s *Service) setSecret(ctx context.Context, id bson.ObjectID, field, secret, action string) error {
	actor, _ := auth.FromContext(ctx)
	u, err := s.GetUser(ctx, id)
	if err != nil {
		return err
	}
	role, err := s.repo.Roles.ByID(ctx, u.RoleID)
	if err != nil {
		return err
	}
	if err := canManageUser(actor, role, u.AllBranches, hexIDs(u.BranchIDs)); err != nil {
		return err
	}
	h, err := hashSecret(secret)
	if err != nil {
		return err
	}
	return s.db.Tx(ctx, func(ctx context.Context) error {
		if err := s.repo.SetField(ctx, id, field, h, now()); err != nil {
			return err
		}
		if field == "password_hash" {
			if err := s.repo.RevokeUser(ctx, id, now()); err != nil {
				return err
			}
		}
		return s.audit.Record(ctx, action, "user", id.Hex(), nil, nil)
	})
}

func (s *Service) ResetPassword(ctx context.Context, id bson.ObjectID, pw string) error {
	return s.setSecret(ctx, id, "password_hash", pw, "iam.user.reset_password")
}

func (s *Service) SetPIN(ctx context.Context, id bson.ObjectID, pin string) error {
	return s.setSecret(ctx, id, "pin_hash", pin, "iam.user.set_pin")
}

func (s *Service) UsersTable(ctx context.Context, p pagination.Params, status string) (export.Table, error) {
	p.Page, p.Limit = 1, 100000
	list, err := s.ListUsers(ctx, p, status, "")
	if err != nil {
		return export.Table{}, err
	}
	roles, err := s.repo.Roles.All(ctx, bson.M{}, nil)
	if err != nil {
		return export.Table{}, err
	}
	roleName := map[bson.ObjectID]string{}
	for _, r := range roles {
		roleName[r.ID] = r.Name
	}
	company, err := s.branches.Company(ctx)
	if err != nil {
		return export.Table{}, err
	}
	actor, _ := auth.FromContext(ctx)
	t := export.Table{Title: "Users", Company: company.Name, Timezone: company.Timezone, GeneratedBy: actor.Name,
		Columns: []export.Column{{Header: "Username", Width: 2}, {Header: "Name", Width: 3}, {Header: "Role", Width: 2},
			{Header: "Branches", Width: 2}, {Header: "Status"}, {Header: "Last sign-in", Width: 2}}}
	if p.Q != "" {
		t.Filters = append(t.Filters, "Search: "+p.Q)
	}
	if status != "" {
		t.Filters = append(t.Filters, "Status: "+status)
	}
	for _, u := range list.Data {
		branches := "All"
		if !u.AllBranches {
			branches = strings.Join(s.branchCodes(ctx, hexIDs(u.BranchIDs)), ", ")
		}
		last := ""
		if u.LastLoginAt != nil {
			last = t.Time(*u.LastLoginAt)
		}
		t.Rows = append(t.Rows, []string{u.Username, u.Name, roleName[u.RoleID], branches, u.Status, last})
	}
	return t, s.audit.Record(ctx, "iam.user.export", "user", "", nil, map[string]int{"rows": len(t.Rows)})
}

func (s *Service) branchCodes(ctx context.Context, ids []string) []string {
	bs, err := s.branches.Branches(ctx, ids)
	if err != nil {
		return nil
	}
	out := make([]string, len(bs))
	for i, b := range bs {
		out[i] = b.Code
	}
	return out
}
