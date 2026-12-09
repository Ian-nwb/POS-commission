package services

import (
	"context"
	"slices"
	"strings"
	"time"

	"go.mongodb.org/mongo-driver/v2/bson"

	"pos/api/internal/core/audit"
	"pos/api/internal/core/auth"
	"pos/api/internal/core/events"
	"pos/api/internal/database"
	"pos/api/internal/utils/apperror"
	"pos/api/internal/utils/pagination"
	"pos/api/modules/catalog/internal/dto"
	"pos/api/modules/catalog/internal/models"
	"pos/api/modules/catalog/internal/repositories"
	orgc "pos/api/modules/org/contract"
)

// Events published by catalog. Registers pick these up through the sync feed (Phase 2).
const (
	EventPriceChanged    = "catalog.price_changed"
	EventPromoChanged    = "catalog.promo_changed"
	EventProductArchived = "catalog.product_archived"
)

type Service struct {
	db    *database.DB
	repo  *repositories.Repositories
	audit *audit.Recorder
	bus   *events.Bus
	org   orgc.Reader
}

func New(db *database.DB, repo *repositories.Repositories, a *audit.Recorder, bus *events.Bus, org orgc.Reader) *Service {
	return &Service{db: db, repo: repo, audit: a, bus: bus, org: org}
}

func now() time.Time { return time.Now().UTC() }

// ---- Categories ----

func (s *Service) Categories(ctx context.Context) ([]models.Category, error) {
	return s.repo.Categories.All(ctx, bson.M{}, bson.D{{Key: "name", Value: 1}})
}

func (s *Service) SaveCategory(ctx context.Context, id *bson.ObjectID, in dto.Category) (models.Category, error) {
	t := now()
	c := models.Category{ID: bson.NewObjectID(), CreatedAt: t}
	var before *models.Category
	if id != nil {
		cur, err := s.repo.Categories.ByID(ctx, *id)
		if database.IsNotFound(err) {
			return c, apperror.NotFound("Category")
		}
		if err != nil {
			return c, err
		}
		before, c = &cur, cur
	}
	c.Name, c.Active, c.UpdatedAt = strings.TrimSpace(in.Name), in.Active, t
	err := s.db.Tx(ctx, func(ctx context.Context) error {
		if id == nil {
			if err := s.repo.Categories.Insert(ctx, c); err != nil {
				return err
			}
		} else if err := s.repo.Categories.Replace(ctx, c.ID, c); err != nil {
			return err
		}
		return s.audit.Record(ctx, action("category", id), "category", c.ID.Hex(), before, c)
	})
	if database.IsDuplicate(err) {
		return c, apperror.Field("name", "This name is already used.")
	}
	return c, err
}

func action(entity string, id *bson.ObjectID) string {
	if id == nil {
		return "catalog." + entity + ".create"
	}
	return "catalog." + entity + ".update"
}

// ---- Products ----

var productSorts = map[string]string{"name": "name", "sku": "sku", "price": "price", "updated_at": "updated_at"}

func productFilter(q string, categoryID, status string) (bson.M, error) {
	f := bson.M{}
	if q != "" {
		f = database.Search(q, "name", "sku")
		f["$or"] = append(f["$or"].(bson.A), bson.M{"barcodes": q})
	}
	if categoryID != "" {
		id, err := bson.ObjectIDFromHex(categoryID)
		if err != nil {
			return nil, apperror.Field("category_id", "Unknown category.")
		}
		f["category_id"] = id
	}
	if status != "" {
		f["status"] = status
	}
	return f, nil
}

func (s *Service) Products(ctx context.Context, p pagination.Params, q dto.ProductQuery) (pagination.List[models.Product], error) {
	f, err := productFilter(p.Q, q.CategoryID, q.Status)
	if err != nil {
		return pagination.List[models.Product]{}, err
	}
	if q.TrackStock {
		f["track_stock"] = true
	}
	if len(q.IDs) > 0 {
		ids, err := database.IDs(q.IDs)
		if err != nil {
			return pagination.List[models.Product]{}, apperror.Field("ids", "Unknown product.")
		}
		f["_id"] = bson.M{"$in": ids}
	}
	items, total, err := s.repo.Products.Page(ctx, f, p, productSorts, bson.D{{Key: "name", Value: 1}, {Key: "_id", Value: 1}})
	return pagination.NewList(items, p, total), err
}

func (s *Service) Product(ctx context.Context, id bson.ObjectID) (models.Product, error) {
	p, err := s.repo.Products.ByID(ctx, id)
	if database.IsNotFound(err) {
		return p, apperror.NotFound("Product")
	}
	return p, err
}

func normalizeSKU(s string) string { return strings.ToUpper(strings.TrimSpace(s)) }

func normalizeBarcodes(in []string) []string {
	out := []string{}
	for _, b := range in {
		if b = strings.TrimSpace(b); b != "" && !slices.Contains(out, b) {
			out = append(out, b)
		}
	}
	return out
}

// SaveProduct creates or updates a product, recording price history and events in the same transaction.
func (s *Service) SaveProduct(ctx context.Context, id *bson.ObjectID, in dto.Product) (models.Product, error) {
	t := now()
	p := models.Product{ID: bson.NewObjectID(), Status: models.StatusActive, CreatedAt: t}
	var before *models.Product
	if id != nil {
		cur, err := s.Product(ctx, *id)
		if err != nil {
			return p, err
		}
		before, p = &cur, cur
	}
	if err := s.applyProduct(ctx, &p, in); err != nil {
		return p, err
	}
	p.UpdatedAt = t
	err := s.db.Tx(ctx, func(ctx context.Context) error {
		if id == nil {
			if err := s.repo.Products.Insert(ctx, p); err != nil {
				return err
			}
		} else if err := s.repo.Products.Replace(ctx, p.ID, p); err != nil {
			return err
		}
		if err := s.recordPriceChanges(ctx, before, p, t); err != nil {
			return err
		}
		if before != nil && before.Status != models.StatusArchived && p.Status == models.StatusArchived {
			if err := s.bus.Publish(ctx, EventProductArchived, bson.M{"product_id": p.ID.Hex()}); err != nil {
				return err
			}
		}
		return s.audit.Record(ctx, action("product", id), "product", p.ID.Hex(), before, p)
	})
	return p, productWriteError(err)
}

func productWriteError(err error) error {
	if !database.IsDuplicate(err) {
		return err
	}
	if strings.Contains(err.Error(), "barcodes") {
		return apperror.Field("barcodes", "One of these barcodes is already used by another product.")
	}
	return apperror.Field("sku", "This SKU is already used by another product.")
}

// applyProduct validates references and copies the request onto p.
func (s *Service) applyProduct(ctx context.Context, p *models.Product, in dto.Product) error {
	p.SKU, p.Name, p.Unit = normalizeSKU(in.SKU), strings.TrimSpace(in.Name), in.Unit
	p.Barcodes, p.Price, p.TrackStock = normalizeBarcodes(in.Barcodes), in.Price, in.TrackStock
	if in.Status != "" {
		p.Status = in.Status
	}
	p.CategoryID, p.TaxRateID = nil, nil
	if in.CategoryID != "" {
		cid, _ := bson.ObjectIDFromHex(in.CategoryID)
		if _, err := s.repo.Categories.ByID(ctx, cid); err != nil {
			if database.IsNotFound(err) {
				return apperror.Field("category_id", "Unknown category.")
			}
			return err
		}
		p.CategoryID = &cid
	}
	if in.TaxRateID != "" {
		rates, err := s.org.TaxRates(ctx)
		if err != nil {
			return err
		}
		if !slices.ContainsFunc(rates, func(r orgc.TaxRate) bool { return r.ID == in.TaxRateID }) {
			return apperror.Field("tax_rate_id", "Unknown tax rate.")
		}
		tid, _ := bson.ObjectIDFromHex(in.TaxRateID)
		p.TaxRateID = &tid
	}
	p.BranchPrices = []models.BranchPrice{}
	ids := make([]string, 0, len(in.BranchPrices))
	for _, bp := range in.BranchPrices {
		if slices.Contains(ids, bp.BranchID) {
			return apperror.Field("branch_prices", "Each branch can have only one price.")
		}
		ids = append(ids, bp.BranchID)
		bid, _ := bson.ObjectIDFromHex(bp.BranchID)
		p.BranchPrices = append(p.BranchPrices, models.BranchPrice{BranchID: bid, Price: bp.Price})
	}
	if len(ids) > 0 {
		found, err := s.org.Branches(ctx, ids)
		if err != nil {
			return err
		}
		if len(found) != len(ids) {
			return apperror.Field("branch_prices", "Unknown branch.")
		}
	}
	return nil
}

// recordPriceChanges writes history rows and events for company and branch price differences.
func (s *Service) recordPriceChanges(ctx context.Context, before *models.Product, after models.Product, t time.Time) error {
	type key struct{ branch bson.ObjectID }
	old, cur := map[key]int64{}, map[key]int64{}
	if before != nil {
		old[key{}] = before.Price
		for _, bp := range before.BranchPrices {
			old[key{bp.BranchID}] = bp.Price
		}
	}
	cur[key{}] = after.Price
	for _, bp := range after.BranchPrices {
		cur[key{bp.BranchID}] = bp.Price
	}
	pr, _ := auth.FromContext(ctx)
	changes := []any{}
	add := func(k key, o, n *int64) {
		c := models.PriceChange{ID: bson.NewObjectID(), ProductID: after.ID, Old: o, New: n, ChangedByID: pr.UserID, ChangedBy: pr.Name, At: t}
		if !k.branch.IsZero() {
			b := k.branch
			c.BranchID = &b
		}
		changes = append(changes, c)
	}
	for k, n := range cur {
		if o, ok := old[k]; !ok {
			add(k, nil, &n)
		} else if o != n {
			add(k, &o, &n)
		}
	}
	for k, o := range old {
		if _, ok := cur[k]; !ok {
			add(k, &o, nil)
		}
	}
	if len(changes) == 0 {
		return nil
	}
	if _, err := s.repo.PriceHistory.C.InsertMany(ctx, changes); err != nil {
		return err
	}
	if before == nil {
		return nil // a new product isn't a price change for registers
	}
	return s.bus.Publish(ctx, EventPriceChanged, bson.M{"product_id": after.ID.Hex()})
}

func (s *Service) PriceHistory(ctx context.Context, productID bson.ObjectID) ([]models.PriceChange, error) {
	if _, err := s.Product(ctx, productID); err != nil {
		return nil, err
	}
	return s.repo.PriceHistory.All(ctx, bson.M{"product_id": productID}, bson.D{{Key: "at", Value: -1}, {Key: "_id", Value: -1}})
}
