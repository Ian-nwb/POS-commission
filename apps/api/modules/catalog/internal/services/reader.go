package services

import (
	"context"

	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo/options"

	"pos/api/internal/database"
	"pos/api/internal/utils/apperror"
	"pos/api/modules/catalog/contract"
	"pos/api/modules/catalog/internal/models"
)

func (s *Service) Reader() contract.Reader { return reader{s} }

type reader struct{ s *Service }

func toContract(p models.Product) contract.Product {
	c := contract.Product{ID: p.ID.Hex(), SKU: p.SKU, Name: p.Name, Unit: p.Unit, Fractional: models.Fractional(p.Unit),
		Barcodes: p.Barcodes, Price: p.Price, BranchPrices: map[string]int64{}, TrackStock: p.TrackStock,
		Active: p.Status == models.StatusActive, UpdatedAt: p.UpdatedAt}
	if p.TaxRateID != nil {
		c.TaxRateID = p.TaxRateID.Hex()
	}
	if p.CategoryID != nil {
		c.CategoryID = p.CategoryID.Hex()
	}
	for _, bp := range p.BranchPrices {
		c.BranchPrices[bp.BranchID.Hex()] = bp.Price
	}
	return c
}

func toContracts(ps []models.Product) []contract.Product {
	out := make([]contract.Product, len(ps))
	for i, p := range ps {
		out[i] = toContract(p)
	}
	return out
}

func (r reader) Products(ctx context.Context, ids []string) ([]contract.Product, error) {
	oids, err := database.IDs(ids)
	if err != nil {
		return nil, apperror.Field("product_id", "Unknown product.")
	}
	ps, err := r.s.repo.ByIDs(ctx, oids)
	return toContracts(ps), err
}

func (r reader) CategoryNames(ctx context.Context) (map[string]string, error) {
	cs, err := r.s.Categories(ctx)
	out := make(map[string]string, len(cs))
	for _, c := range cs {
		out[c.ID.Hex()] = c.Name
	}
	return out, err
}

func (r reader) PromoNames(ctx context.Context, ids []string) (map[string]string, error) {
	oids, err := database.IDs(ids)
	if err != nil {
		return nil, err
	}
	ps, err := r.s.repo.Promos.All(ctx, bson.M{"_id": bson.M{"$in": oids}}, nil)
	out := make(map[string]string, len(ps))
	for _, p := range ps {
		out[p.ID.Hex()] = p.Name
	}
	return out, err
}

func (r reader) ProductsBySKU(ctx context.Context, skus []string) ([]contract.Product, error) {
	norm := make([]string, len(skus))
	for i, s := range skus {
		norm[i] = normalizeSKU(s)
	}
	ps, err := r.s.repo.Products.All(ctx, bson.M{"sku": bson.M{"$in": norm}}, nil)
	return toContracts(ps), err
}

func (r reader) filter(q contract.Query) (bson.M, error) {
	status := ""
	if q.ActiveOnly {
		status = models.StatusActive
	}
	f, err := productFilter(q.Q, q.CategoryID, status)
	if err != nil {
		return nil, err
	}
	if q.TrackedOnly {
		f["track_stock"] = true
	}
	if q.IDs != nil {
		oids, err := database.IDs(q.IDs)
		if err != nil {
			return nil, apperror.Field("product_id", "Unknown product.")
		}
		f["_id"] = bson.M{"$in": oids}
	}
	return f, nil
}

var byName = bson.D{{Key: "name", Value: 1}, {Key: "_id", Value: 1}}

func (r reader) Find(ctx context.Context, q contract.Query, limit int) ([]contract.Product, error) {
	f, err := r.filter(q)
	if err != nil {
		return nil, err
	}
	opts := options.Find().SetSort(byName)
	if limit > 0 {
		opts.SetLimit(int64(limit))
	}
	cur, err := r.s.repo.Products.C.Find(ctx, f, opts)
	if err != nil {
		return nil, err
	}
	var ps []models.Product
	if err := cur.All(ctx, &ps); err != nil {
		return nil, err
	}
	return toContracts(ps), nil
}

func (r reader) Page(ctx context.Context, q contract.Query, page, limit int) ([]contract.Product, int64, error) {
	f, err := r.filter(q)
	if err != nil {
		return nil, 0, err
	}
	total, err := r.s.repo.Products.C.CountDocuments(ctx, f)
	if err != nil {
		return nil, 0, err
	}
	cur, err := r.s.repo.Products.C.Find(ctx, f, options.Find().SetSort(byName).SetSkip(int64((page-1)*limit)).SetLimit(int64(limit)))
	if err != nil {
		return nil, 0, err
	}
	var ps []models.Product
	if err := cur.All(ctx, &ps); err != nil {
		return nil, 0, err
	}
	return toContracts(ps), total, nil
}
