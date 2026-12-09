package models

import (
	"slices"
	"time"

	"go.mongodb.org/mongo-driver/v2/bson"
)

const (
	CategoryCollection     = "cat_categories"
	ProductCollection      = "cat_products"
	PriceHistoryCollection = "cat_price_history"
	PromoCollection        = "cat_promos"

	StatusActive   = "active"
	StatusArchived = "archived"
)

// Units are the selling units. Weighed and measured units allow fractional quantities.
var Units = []string{"pc", "box", "pack", "kg", "g", "l", "ml", "m"}

func Fractional(unit string) bool { return slices.Contains([]string{"kg", "g", "l", "ml", "m"}, unit) }

type Category struct {
	ID        bson.ObjectID `bson:"_id" json:"id"`
	Name      string        `bson:"name" json:"name"`
	Active    bool          `bson:"active" json:"active"`
	CreatedAt time.Time     `bson:"created_at" json:"created_at"`
	UpdatedAt time.Time     `bson:"updated_at" json:"updated_at"`
}

type Product struct {
	ID         bson.ObjectID  `bson:"_id" json:"id"`
	SKU        string         `bson:"sku" json:"sku"`
	Name       string         `bson:"name" json:"name"`
	CategoryID *bson.ObjectID `bson:"category_id" json:"category_id"`
	Unit       string         `bson:"unit" json:"unit"`
	// Omitted when empty so the unique partial index only covers real barcodes.
	Barcodes     []string       `bson:"barcodes,omitempty" json:"barcodes"`
	Price        int64          `bson:"price" json:"price"` // minor units, company-wide
	BranchPrices []BranchPrice  `bson:"branch_prices" json:"branch_prices"`
	TaxRateID    *bson.ObjectID `bson:"tax_rate_id" json:"tax_rate_id"` // nil = not taxed
	TrackStock   bool           `bson:"track_stock" json:"track_stock"`
	Status       string         `bson:"status" json:"status"`
	CreatedAt    time.Time      `bson:"created_at" json:"created_at"`
	UpdatedAt    time.Time      `bson:"updated_at" json:"updated_at"`
}

type BranchPrice struct {
	BranchID bson.ObjectID `bson:"branch_id" json:"branch_id"`
	Price    int64         `bson:"price" json:"price"`
}

// PriceAt returns the branch override if there is one, else the company price.
func (p Product) PriceAt(branchID bson.ObjectID) int64 {
	for _, bp := range p.BranchPrices {
		if bp.BranchID == branchID {
			return bp.Price
		}
	}
	return p.Price
}

type PriceChange struct {
	ID          bson.ObjectID  `bson:"_id" json:"id"`
	ProductID   bson.ObjectID  `bson:"product_id" json:"product_id"`
	BranchID    *bson.ObjectID `bson:"branch_id" json:"branch_id"` // nil = company price
	Old         *int64         `bson:"old" json:"old"`             // nil = newly set
	New         *int64         `bson:"new" json:"new"`             // nil = branch override removed
	ChangedByID string         `bson:"changed_by_id" json:"changed_by_id"`
	ChangedBy   string         `bson:"changed_by" json:"changed_by"`
	At          time.Time      `bson:"at" json:"at"`
}

type Promo struct {
	ID          bson.ObjectID   `bson:"_id" json:"id"`
	Name        string          `bson:"name" json:"name"`
	Method      string          `bson:"method" json:"method"` // percent (basis points off) | price (fixed promo price)
	Value       int64           `bson:"value" json:"value"`
	ProductIDs  []bson.ObjectID `bson:"product_ids" json:"product_ids"`
	CategoryIDs []bson.ObjectID `bson:"category_ids" json:"category_ids"`
	BranchIDs   []bson.ObjectID `bson:"branch_ids" json:"branch_ids"` // empty = all branches
	StartsAt    time.Time       `bson:"starts_at" json:"starts_at"`
	EndsAt      time.Time       `bson:"ends_at" json:"ends_at"`
	Active      bool            `bson:"active" json:"active"`
	CreatedAt   time.Time       `bson:"created_at" json:"created_at"`
	UpdatedAt   time.Time       `bson:"updated_at" json:"updated_at"`
}
