// Package contract is the only part of the catalog module other modules may import.
package contract

import (
	"context"
	"time"

	"pos/api/internal/database"
)

type Product struct {
	ID           string
	SKU          string
	Name         string
	CategoryID   string // empty if uncategorised
	Unit         string
	Fractional   bool // weighed/measured: quantities may have decimals
	Barcodes     []string
	Price        int64            // company price, minor units
	BranchPrices map[string]int64 // branch id -> override
	TaxRateID    string           // empty = not taxed
	TrackStock   bool
	Active       bool
	UpdatedAt    time.Time
}

// PriceFor is the product's price in a branch: the branch override, else the company price.
func (p Product) PriceFor(branchID string) int64 {
	if v, ok := p.BranchPrices[branchID]; ok {
		return v
	}
	return p.Price
}

type Category struct {
	ID        string
	Name      string
	Active    bool
	UpdatedAt time.Time
}

type Promo struct {
	ID          string
	Name        string
	Method      string // percent (basis points off) | price (promo unit price)
	Value       int64
	ProductIDs  []string
	CategoryIDs []string
	BranchIDs   []string // empty = all branches
	StartsAt    time.Time
	EndsAt      time.Time
	Active      bool
	UpdatedAt   time.Time
}

type Query struct {
	Q           string // matches name, SKU or barcode
	CategoryID  string
	IDs         []string // restrict to these products
	TrackedOnly bool     // only products that track stock
	ActiveOnly  bool
}

type Reader interface {
	// Products returns the products with the given ids; unknown ids are absent.
	Products(ctx context.Context, ids []string) ([]Product, error)
	// ProductsBySKU returns the products with the given SKUs (case-insensitive match on the stored upper-case SKU).
	ProductsBySKU(ctx context.Context, skus []string) ([]Product, error)
	// Find returns every product matching the query, sorted by name. limit 0 means no limit.
	Find(ctx context.Context, q Query, limit int) ([]Product, error)
	// Page returns one page of matching products sorted by name, plus the total.
	Page(ctx context.Context, q Query, page, limit int) ([]Product, int64, error)
	// CategoryNames maps category id to name, for every category.
	CategoryNames(ctx context.Context) (map[string]string, error)
	// PromoNames maps promo ids to names; unknown ids are left out.
	PromoNames(ctx context.Context, ids []string) (map[string]string, error)

	// PricesAt returns each product's branch price as it was at time at, from the price history.
	// Products created after at get their current price.
	PricesAt(ctx context.Context, branchID string, productIDs []string, at time.Time) (map[string]int64, error)
	// PromosAt returns the active promos running in the branch at time at.
	PromosAt(ctx context.Context, branchID string, at time.Time) ([]Promo, error)

	// Change feeds, in (updated_at, id) order after the key. Archived and inactive records are included.
	ProductsSince(ctx context.Context, after database.Key, limit int) ([]Product, error)
	CategoriesSince(ctx context.Context, after database.Key, limit int) ([]Category, error)
	PromosSince(ctx context.Context, after database.Key, limit int) ([]Promo, error)
}
