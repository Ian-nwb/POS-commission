package dto

import "time"

type Supplier struct {
	Name          string `json:"name" validate:"required,max=160"`
	ContactPerson string `json:"contact_person" validate:"max=120"`
	Phone         string `json:"phone" validate:"max=50"`
	Email         string `json:"email" validate:"omitempty,email,max=120"`
	Address       string `json:"address" validate:"max=300"`
	TaxID         string `json:"tax_id" validate:"max=50"`
	Active        bool   `json:"active"`
}

type StockIn struct {
	SupplierID string        `json:"supplier_id" validate:"omitempty,mongodb"`
	Reference  string        `json:"reference" validate:"max=80"`
	Note       string        `json:"note" validate:"max=500"`
	Lines      []StockInLine `json:"lines" validate:"required,min=1,max=500,dive"`
	// Receiving against a purchase order: the supplier comes from the order.
	PurchaseOrderID string `json:"purchase_order_id" validate:"omitempty,mongodb"`
}

type PurchaseOrder struct {
	SupplierID string        `json:"supplier_id" validate:"required,mongodb"`
	Note       string        `json:"note" validate:"max=500"`
	Lines      []StockInLine `json:"lines" validate:"required,min=1,max=500,dive"`
}

type SupplierReturn struct {
	SupplierID string               `json:"supplier_id" validate:"required,mongodb"`
	Reference  string               `json:"reference" validate:"max=80"`
	Note       string               `json:"note" validate:"max=500"`
	Lines      []SupplierReturnLine `json:"lines" validate:"required,min=1,max=500,dive"`
}

type SupplierReturnLine struct {
	ProductID string `json:"product_id" validate:"required,mongodb"`
	Qty       int64  `json:"qty" validate:"min=1,max=1000000000000"`
}

type StockInLine struct {
	ProductID string `json:"product_id" validate:"required,mongodb"`
	Qty       int64  `json:"qty" validate:"min=1,max=1000000000000"`
	UnitCost  int64  `json:"unit_cost" validate:"min=0,max=100000000000"`
}

type Adjustment struct {
	Reason string           `json:"reason" validate:"required,oneof=damaged expired lost found correction internal_use"`
	Note   string           `json:"note" validate:"max=500"`
	Lines  []AdjustmentLine `json:"lines" validate:"required,min=1,max=500,dive"`
}

type AdjustmentLine struct {
	ProductID string `json:"product_id" validate:"required,mongodb"`
	Qty       int64  `json:"qty" validate:"ne=0,min=-1000000000000,max=1000000000000"`
}

type Reject struct {
	Reason string `json:"reason" validate:"required,max=300"`
}

type CountCreate struct {
	Scope      string `json:"scope" validate:"required,oneof=all category location"`
	CategoryID string `json:"category_id" validate:"required_if=Scope category,omitempty,mongodb"`
	Location   string `json:"location" validate:"required_if=Scope location,max=40"`
	Note       string `json:"note" validate:"max=500"`
}

type CountEntries struct {
	Lines []CountEntry `json:"lines" validate:"required,min=1,max=5000,dive"`
}

type CountEntry struct {
	ProductID string `json:"product_id" validate:"required,mongodb"`
	Counted   *int64 `json:"counted" validate:"omitnil,min=0,max=1000000000000"`
}

type StockSettings struct {
	ReorderPoint int64  `json:"reorder_point" validate:"min=0,max=1000000000000"`
	ReorderQty   int64  `json:"reorder_qty" validate:"min=0,max=1000000000000"`
	Location     string `json:"location" validate:"max=40"`
}

type Settings struct {
	AdjustmentApprovalThreshold int64 `json:"adjustment_approval_threshold" validate:"min=0,max=100000000000"`
}

// StockRow is one product's stock in the current branch, joined with catalog details.
type StockRow struct {
	ProductID    string `json:"product_id"`
	SKU          string `json:"sku"`
	Name         string `json:"name"`
	Unit         string `json:"unit"`
	CategoryID   string `json:"category_id"`
	Qty          int64  `json:"qty"`
	AvgCost      int64  `json:"avg_cost"`
	Value        int64  `json:"value"`
	ReorderPoint int64  `json:"reorder_point"`
	ReorderQty   int64  `json:"reorder_qty"`
	Location     string `json:"location"`
	Low          bool   `json:"low"`
}

type ReorderRow struct {
	StockRow
	Suggested    int64      `json:"suggested"`
	LastCost     *int64     `json:"last_cost"`
	LastSupplier string     `json:"last_supplier"`
	LastReceived *time.Time `json:"last_received"`
}

type CostRow struct {
	Number       string    `json:"number" bson:"number"`
	SupplierName string    `json:"supplier_name" bson:"supplier_name"`
	Qty          int64     `json:"qty" bson:"qty"`
	UnitCost     int64     `json:"unit_cost" bson:"unit_cost"`
	At           time.Time `json:"at" bson:"at"`
}

type ImportResult struct {
	Posted int        `json:"posted"`
	Errors []RowError `json:"errors"`
}

type RowError struct {
	Line    int    `json:"line"`
	Message string `json:"message"`
}

type Transfer struct {
	ToBranchID string         `json:"to_branch_id" validate:"required,mongodb"`
	Note       string         `json:"note" validate:"max=500"`
	Lines      []TransferLine `json:"lines" validate:"required,min=1,max=500,dive"`
}

type TransferLine struct {
	ProductID string `json:"product_id" validate:"required,mongodb"`
	Qty       int64  `json:"qty" validate:"min=1,max=1000000000000"`
}

// Receive gives the quantity that arrived for each line of the transfer, in order.
type Receive struct {
	Lines []ReceiveLine `json:"lines" validate:"required,max=500,dive"`
	Note  string        `json:"note" validate:"max=500"`
}

type ReceiveLine struct {
	Received int64 `json:"received" validate:"min=0,max=1000000000000"`
}

// BranchStock is one product's stock in one branch, for the company-wide view.
type BranchStock struct {
	BranchID     string `json:"branch_id"`
	BranchCode   string `json:"branch_code"`
	BranchName   string `json:"branch_name"`
	Qty          int64  `json:"qty"`
	AvgCost      int64  `json:"avg_cost"`
	Value        int64  `json:"value"`
	ReorderPoint int64  `json:"reorder_point"`
	InTransit    int64  `json:"in_transit"` // dispatched to this branch, not yet received
}

// Valuation is the stock value of one branch.
type Valuation struct {
	BranchID       string `json:"branch_id"`
	BranchCode     string `json:"branch_code"`
	BranchName     string `json:"branch_name"`
	Products       int    `json:"products"` // products with stock on hand
	Value          int64  `json:"value"`    // positive stock at average cost
	Negative       int    `json:"negative"` // products below zero, not counted in Value
	InTransitValue int64  `json:"in_transit_value"`
}
