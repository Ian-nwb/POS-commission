package services

import (
	"context"
	"sort"

	"go.mongodb.org/mongo-driver/v2/bson"

	"pos/api/internal/core/auth"
	"pos/api/internal/utils/apperror"
	"pos/api/internal/utils/units"
	"pos/api/modules/inventory/internal/dto"
	"pos/api/modules/inventory/internal/models"
	orgc "pos/api/modules/org/contract"
)

// visibleBranches loads the given branches, keeping those the caller may see.
func (s *Service) visibleBranches(ctx context.Context, ids []bson.ObjectID) (map[bson.ObjectID]orgc.Branch, error) {
	p, _ := auth.FromContext(ctx)
	hex := make([]string, 0, len(ids))
	for _, id := range ids {
		if p.CanAccessBranch(id.Hex()) {
			hex = append(hex, id.Hex())
		}
	}
	bs, err := s.org.Branches(ctx, hex)
	out := make(map[bson.ObjectID]orgc.Branch, len(bs))
	for _, b := range bs {
		id, _ := bson.ObjectIDFromHex(b.ID)
		out[id] = b
	}
	return out, err
}

// inTransit sums the dispatched, not yet received quantity of a product per destination branch.
func (s *Service) inTransit(ctx context.Context, product bson.ObjectID) (map[[2]bson.ObjectID]int64, error) {
	ts, err := s.repo.Transfers.All(ctx, bson.M{"status": models.StatusDispatched, "lines.product_id": product}, nil)
	out := map[[2]bson.ObjectID]int64{}
	for _, t := range ts {
		for _, l := range t.Lines {
			if l.ProductID == product {
				out[[2]bson.ObjectID{t.ToBranchID, l.ProductID}] += l.Qty
			}
		}
	}
	return out, err
}

// StockAcross is one product's stock in every branch the caller can see.
func (s *Service) StockAcross(ctx context.Context, productID string) ([]dto.BranchStock, error) {
	pid, err := bson.ObjectIDFromHex(productID)
	if err != nil {
		return nil, apperror.NotFound("Product")
	}
	rows, err := s.repo.Stock.All(ctx, bson.M{"product_id": pid}, nil)
	if err != nil {
		return nil, err
	}
	transit, err := s.inTransit(ctx, pid)
	if err != nil {
		return nil, err
	}
	byBranch := map[bson.ObjectID]models.Stock{}
	ids := []bson.ObjectID{}
	for _, r := range rows {
		byBranch[r.BranchID] = r
		ids = append(ids, r.BranchID)
	}
	for k := range transit {
		if _, ok := byBranch[k[0]]; !ok {
			byBranch[k[0]] = models.Stock{BranchID: k[0]}
			ids = append(ids, k[0])
		}
	}
	branches, err := s.visibleBranches(ctx, ids)
	if err != nil {
		return nil, err
	}
	out := []dto.BranchStock{}
	for id, b := range branches {
		r := byBranch[id]
		out = append(out, dto.BranchStock{BranchID: b.ID, BranchCode: b.Code, BranchName: b.Name, Qty: r.Qty, AvgCost: r.AvgCost,
			Value: units.Value(max(r.Qty, 0), r.AvgCost), ReorderPoint: r.ReorderPoint, InTransit: transit[[2]bson.ObjectID{id, pid}]})
	}
	sort.Slice(out, func(i, j int) bool { return out[i].BranchCode < out[j].BranchCode })
	return out, nil
}

// Valuation is the value of stock on hand per branch, at average cost, for the branches the caller can see.
func (s *Service) Valuation(ctx context.Context) ([]dto.Valuation, error) {
	rows, err := s.repo.Stock.All(ctx, bson.M{"qty": bson.M{"$ne": 0}}, nil)
	if err != nil {
		return nil, err
	}
	// In-transit stock is valued at the cost it left with.
	ts, err := s.repo.Transfers.All(ctx, bson.M{"status": models.StatusDispatched}, nil)
	if err != nil {
		return nil, err
	}
	acc := map[bson.ObjectID]*dto.Valuation{}
	get := func(id bson.ObjectID) *dto.Valuation {
		if acc[id] == nil {
			acc[id] = &dto.Valuation{}
		}
		return acc[id]
	}
	for _, r := range rows {
		v := get(r.BranchID)
		if r.Qty < 0 {
			v.Negative++
			continue
		}
		v.Products++
		v.Value += units.Value(r.Qty, r.AvgCost)
	}
	for _, t := range ts {
		get(t.ToBranchID).InTransitValue += t.Value
	}
	ids := make([]bson.ObjectID, 0, len(acc))
	for id := range acc {
		ids = append(ids, id)
	}
	branches, err := s.visibleBranches(ctx, ids)
	if err != nil {
		return nil, err
	}
	out := []dto.Valuation{}
	for id, b := range branches {
		v := *acc[id]
		v.BranchID, v.BranchCode, v.BranchName = b.ID, b.Code, b.Name
		out = append(out, v)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].BranchCode < out[j].BranchCode })
	return out, nil
}
