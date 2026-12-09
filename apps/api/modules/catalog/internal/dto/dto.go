package dto

import "time"

type Category struct {
	Name   string `json:"name" validate:"required,max=80"`
	Active bool   `json:"active"`
}

type Product struct {
	SKU          string        `json:"sku" validate:"required,max=40,printascii"`
	Name         string        `json:"name" validate:"required,max=160"`
	CategoryID   string        `json:"category_id" validate:"omitempty,mongodb"`
	Unit         string        `json:"unit" validate:"required,oneof=pc box pack kg g l ml m"`
	Barcodes     []string      `json:"barcodes" validate:"max=10,dive,required,max=40,alphanum"`
	Price        int64         `json:"price" validate:"min=0,max=100000000000"`
	BranchPrices []BranchPrice `json:"branch_prices" validate:"max=200,dive"`
	TaxRateID    string        `json:"tax_rate_id" validate:"omitempty,mongodb"`
	TrackStock   bool          `json:"track_stock"`
	Status       string        `json:"status" validate:"omitempty,oneof=active archived"`
}

type BranchPrice struct {
	BranchID string `json:"branch_id" validate:"required,mongodb"`
	Price    int64  `json:"price" validate:"min=0,max=100000000000"`
}

type ProductQuery struct {
	CategoryID string
	Status     string
	TrackStock bool     // only products that track stock
	IDs        []string // only these products
}

type Promo struct {
	Name        string    `json:"name" validate:"required,max=120"`
	Method      string    `json:"method" validate:"required,oneof=percent price"`
	Value       int64     `json:"value" validate:"min=0,max=100000000000"`
	ProductIDs  []string  `json:"product_ids" validate:"max=1000,dive,mongodb"`
	CategoryIDs []string  `json:"category_ids" validate:"max=100,dive,mongodb"`
	BranchIDs   []string  `json:"branch_ids" validate:"max=200,dive,mongodb"`
	StartsAt    time.Time `json:"starts_at" validate:"required"`
	EndsAt      time.Time `json:"ends_at" validate:"required,gtfield=StartsAt"`
	Active      bool      `json:"active"`
}

type LabelRequest struct {
	Items []LabelItem `json:"items" validate:"required,min=1,max=500,dive"`
}

type LabelItem struct {
	ProductID string `json:"product_id" validate:"required,mongodb"`
	Copies    int    `json:"copies" validate:"min=1,max=200"`
}

// ImportResult reports a CSV import; Errors lists row problems and nothing is saved when it's non-empty.
type ImportResult struct {
	Created int        `json:"created"`
	Updated int        `json:"updated"`
	Errors  []RowError `json:"errors"`
}

type RowError struct {
	Line    int    `json:"line"`
	Message string `json:"message"`
}
