package services

import (
	"context"

	"go.mongodb.org/mongo-driver/v2/bson"

	"pos/api/internal/database"
	"pos/api/internal/utils/apperror"
	"pos/api/modules/iam/contract"
	"pos/api/modules/iam/internal/models"
)

func (s *Service) Reader() contract.Reader { return reader{s} }

type reader struct{ s *Service }

func (r reader) toContract(ctx context.Context, us []models.User) ([]contract.User, error) {
	roles, err := r.s.repo.Roles.All(ctx, bson.M{}, nil)
	if err != nil {
		return nil, err
	}
	perms := map[bson.ObjectID][]string{}
	for _, ro := range roles {
		perms[ro.ID] = ro.Permissions
	}
	out := make([]contract.User, len(us))
	for i, u := range us {
		out[i] = contract.User{ID: u.ID.Hex(), Username: u.Username, Name: u.Name, Active: u.Status == models.StatusActive,
			Permissions: perms[u.RoleID], AllBranches: u.AllBranches, BranchIDs: hexIDs(u.BranchIDs), PINHash: u.PINHash}
	}
	return out, nil
}

func (r reader) Users(ctx context.Context, ids []string) ([]contract.User, error) {
	oids, err := database.IDs(ids)
	if err != nil {
		return nil, apperror.Field("user_id", "Unknown user.")
	}
	us, err := r.s.repo.Users.All(ctx, bson.M{"_id": bson.M{"$in": oids}}, nil)
	if err != nil {
		return nil, err
	}
	return r.toContract(ctx, us)
}

func (r reader) BranchUsers(ctx context.Context, branchID string) ([]contract.User, error) {
	b, err := bson.ObjectIDFromHex(branchID)
	if err != nil {
		return nil, apperror.Field("branch_id", "Unknown branch.")
	}
	us, err := r.s.repo.Users.All(ctx, bson.M{"$or": bson.A{bson.M{"all_branches": true}, bson.M{"branch_ids": b}}}, bson.D{{Key: "name", Value: 1}})
	if err != nil {
		return nil, err
	}
	return r.toContract(ctx, us)
}
