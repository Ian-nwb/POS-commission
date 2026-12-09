package services

import (
	"context"

	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"

	"pos/api/internal/database"
	"pos/api/modules/sales/contract"
	"pos/api/modules/sales/internal/models"
)

func (s *Service) Facts() contract.Facts { return facts{s} }

type facts struct{ *Service }

func find[T any](ctx context.Context, c *mongo.Collection, f bson.M, opts ...options.Lister[options.FindOptions]) ([]T, error) {
	cur, err := c.Find(ctx, f, opts...)
	if err != nil {
		return nil, err
	}
	out := []T{}
	return out, cur.All(ctx, &out)
}

func (f facts) Sales(ctx context.Context, ids []string) ([]contract.SaleFact, error) {
	return find[contract.SaleFact](ctx, f.repo.Sales.C, bson.M{"_id": bson.M{"$in": ids}})
}

func (f facts) Returns(ctx context.Context, ids []string) ([]contract.ReturnFact, error) {
	return find[contract.ReturnFact](ctx, f.repo.Returns.C, bson.M{"_id": bson.M{"$in": ids}})
}

func page(afterID string, limit int) (bson.M, options.Lister[options.FindOptions]) {
	return bson.M{"_id": bson.M{"$gt": afterID}}, options.Find().SetSort(bson.D{{Key: "_id", Value: 1}}).SetLimit(int64(limit))
}

func (f facts) SalesAfter(ctx context.Context, afterID string, limit int) ([]contract.SaleFact, error) {
	filter, opts := page(afterID, limit)
	return find[contract.SaleFact](ctx, f.repo.Sales.C, filter, opts)
}

func (f facts) ReturnsAfter(ctx context.Context, afterID string, limit int) ([]contract.ReturnFact, error) {
	filter, opts := page(afterID, limit)
	return find[contract.ReturnFact](ctx, f.repo.Returns.C, filter, opts)
}

func (f facts) OpenShiftsIn(ctx context.Context, branchIDs []string) ([]contract.OpenShift, error) {
	filter := bson.M{"status": models.StatusOpen}
	if branchIDs != nil {
		ids, err := database.IDs(branchIDs)
		if err != nil {
			return nil, err
		}
		filter["branch_id"] = bson.M{"$in": ids}
	}
	shifts, err := f.repo.Shifts.All(ctx, filter, newest("opened_at"))
	out := make([]contract.OpenShift, len(shifts))
	for i, sh := range shifts {
		out[i] = contract.OpenShift{ID: sh.ID, BranchID: sh.BranchID.Hex(), RegisterID: sh.RegisterID.Hex(), CashierName: sh.Cashier.Name, OpenedAt: sh.OpenedAt}
	}
	return out, err
}
