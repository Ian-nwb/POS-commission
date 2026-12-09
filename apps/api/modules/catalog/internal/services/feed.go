package services

import (
	"context"
	"slices"
	"time"

	"go.mongodb.org/mongo-driver/v2/bson"

	"pos/api/internal/database"
	"pos/api/internal/utils/apperror"
	"pos/api/modules/catalog/contract"
	"pos/api/modules/catalog/internal/models"
)

func hexes(ids []bson.ObjectID) []string {
	out := make([]string, len(ids))
	for i, id := range ids {
		out[i] = id.Hex()
	}
	return out
}

func promoContract(p models.Promo) contract.Promo {
	return contract.Promo{ID: p.ID.Hex(), Name: p.Name, Method: p.Method, Value: p.Value, ProductIDs: hexes(p.ProductIDs),
		CategoryIDs: hexes(p.CategoryIDs), BranchIDs: hexes(p.BranchIDs), StartsAt: p.StartsAt, EndsAt: p.EndsAt,
		Active: p.Active, UpdatedAt: p.UpdatedAt}
}

func (r reader) PricesAt(ctx context.Context, branchID string, productIDs []string, at time.Time) (map[string]int64, error) {
	oids, err := database.IDs(productIDs)
	if err != nil {
		return nil, apperror.Field("product_id", "Unknown product.")
	}
	branch, _ := bson.ObjectIDFromHex(branchID)
	ps, err := r.s.repo.ByIDs(ctx, oids)
	if err != nil {
		return nil, err
	}
	// The first change after `at` holds the value that applied at `at` in its Old field.
	changes, err := r.s.repo.PriceHistory.All(ctx, bson.M{
		"product_id": bson.M{"$in": oids}, "at": bson.M{"$gt": at},
		"$or": bson.A{bson.M{"branch_id": nil}, bson.M{"branch_id": branch}},
	}, bson.D{{Key: "at", Value: 1}, {Key: "_id", Value: 1}})
	if err != nil {
		return nil, err
	}
	type firstChange struct {
		seen bool
		old  *int64
	}
	company, branchOverride := map[bson.ObjectID]firstChange{}, map[bson.ObjectID]firstChange{}
	for _, c := range changes {
		m := company
		if c.BranchID != nil {
			m = branchOverride
		}
		if !m[c.ProductID].seen {
			m[c.ProductID] = firstChange{true, c.Old}
		}
	}
	out := make(map[string]int64, len(ps))
	for _, p := range ps {
		price := p.Price
		if c := company[p.ID]; c.seen && c.old != nil {
			price = *c.old
		}
		override := (*int64)(nil)
		if i := slices.IndexFunc(p.BranchPrices, func(bp models.BranchPrice) bool { return bp.BranchID == branch }); i >= 0 {
			override = &p.BranchPrices[i].Price
		}
		if c := branchOverride[p.ID]; c.seen {
			override = c.old
		}
		if override != nil {
			price = *override
		}
		out[p.ID.Hex()] = price
	}
	return out, nil
}

func (r reader) PromosAt(ctx context.Context, branchID string, at time.Time) ([]contract.Promo, error) {
	branch, _ := bson.ObjectIDFromHex(branchID)
	ps, err := r.s.repo.Promos.All(ctx, bson.M{
		"active": true, "starts_at": bson.M{"$lte": at}, "ends_at": bson.M{"$gt": at},
		"$or": bson.A{bson.M{"branch_ids": bson.M{"$size": 0}}, bson.M{"branch_ids": branch}},
	}, nil)
	out := make([]contract.Promo, len(ps))
	for i, p := range ps {
		out[i] = promoContract(p)
	}
	return out, err
}

func (r reader) ProductsSince(ctx context.Context, after database.Key, limit int) ([]contract.Product, error) {
	ps, err := database.Since[models.Product](ctx, r.s.repo.Products.C, bson.M{}, after, limit)
	return toContracts(ps), err
}

func (r reader) CategoriesSince(ctx context.Context, after database.Key, limit int) ([]contract.Category, error) {
	cs, err := database.Since[models.Category](ctx, r.s.repo.Categories.C, bson.M{}, after, limit)
	out := make([]contract.Category, len(cs))
	for i, c := range cs {
		out[i] = contract.Category{ID: c.ID.Hex(), Name: c.Name, Active: c.Active, UpdatedAt: c.UpdatedAt}
	}
	return out, err
}

func (r reader) PromosSince(ctx context.Context, after database.Key, limit int) ([]contract.Promo, error) {
	ps, err := database.Since[models.Promo](ctx, r.s.repo.Promos.C, bson.M{}, after, limit)
	out := make([]contract.Promo, len(ps))
	for i, p := range ps {
		out[i] = promoContract(p)
	}
	return out, err
}
