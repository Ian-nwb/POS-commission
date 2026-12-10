package models

import (
	"time"

	"go.mongodb.org/mongo-driver/v2/bson"
)

const (
	StockCollection          = "inv_stock"
	LedgerCollection         = "inv_ledger"
	SupplierCollection       = "inv_suppliers"
	StockInCollection        = "inv_stock_ins"
	AdjustmentCollection     = "inv_adjustments"
	CountCollection          = "inv_counts"
	TransferCollection       = "inv_transfers"
	PurchaseOrderCollection  = "inv_purchase_orders"
	SupplierReturnCollection = "inv_supplier_returns"
	SettingsCollection       = "inv_settings"
	CounterCollection        = "inv_counters"
	SettingsID               = "settings"
)

// Movement types in the ledger.
const (
	MoveSale           = "sale"
	MoveVoid           = "void"
	MoveReturn         = "return"
	MoveOpening        = "opening"
	MoveStockIn        = "stock_in"
	MoveAdjustment     = "adjustment"
	MoveCount          = "count"
	MoveTransferOut    = "transfer_out"
	MoveTransferIn     = "transfer_in"
	MoveSupplierReturn = "supplier_return"
)

const (
	StatusPending   = "pending"
	StatusPosted    = "posted"
	StatusRejected  = "rejected"
	StatusOpen      = "open"
	StatusCancelled = "cancelled"
	// Transfers: draft -> dispatched (in transit) -> received, or draft -> cancelled.
	StatusDraft      = "draft"
	StatusDispatched = "dispatched"
	StatusReceived   = "received"
	// Purchase orders: draft -> ordered -> partly received -> received, or draft/ordered -> cancelled.
	StatusOrdered = "ordered"
	StatusPartial = "partial"
)

var AdjustmentReasons = []string{"damaged", "expired", "lost", "found", "correction", "internal_use"}

// Stock is the current level of one product in one branch. The ledger is the source of truth.
type Stock struct {
	ID           bson.ObjectID `bson:"_id" json:"-"`
	BranchID     bson.ObjectID `bson:"branch_id" json:"branch_id"`
	ProductID    bson.ObjectID `bson:"product_id" json:"product_id"`
	Qty          int64         `bson:"qty" json:"qty"`           // milli-units
	AvgCost      int64         `bson:"avg_cost" json:"avg_cost"` // minor units per unit
	ReorderPoint int64         `bson:"reorder_point" json:"reorder_point"`
	ReorderQty   int64         `bson:"reorder_qty" json:"reorder_qty"`
	Location     string        `bson:"location" json:"location"`
	LastSoldAt   *time.Time    `bson:"last_sold_at" json:"last_sold_at"` // nil = never sold here
	UpdatedAt    time.Time     `bson:"updated_at" json:"updated_at"`
}

type Movement struct {
	ID        bson.ObjectID `bson:"_id" json:"id"`
	BranchID  bson.ObjectID `bson:"branch_id" json:"branch_id"`
	ProductID bson.ObjectID `bson:"product_id" json:"product_id"`
	Type      string        `bson:"type" json:"type"`
	Qty       int64         `bson:"qty" json:"qty"` // signed change
	QtyAfter  int64         `bson:"qty_after" json:"qty_after"`
	UnitCost  int64         `bson:"unit_cost" json:"unit_cost"`
	AvgAfter  int64         `bson:"avg_after" json:"avg_after"`
	RefID     string        `bson:"ref_id" json:"ref_id"`
	RefNo     string        `bson:"ref_no" json:"ref_no"`
	Note      string        `bson:"note" json:"note"`
	UserID    string        `bson:"user_id" json:"user_id"`
	UserName  string        `bson:"user_name" json:"user_name"`
	At        time.Time     `bson:"at" json:"at"`
}

type Supplier struct {
	ID            bson.ObjectID `bson:"_id" json:"id"`
	Name          string        `bson:"name" json:"name"`
	ContactPerson string        `bson:"contact_person" json:"contact_person"`
	Phone         string        `bson:"phone" json:"phone"`
	Email         string        `bson:"email" json:"email"`
	Address       string        `bson:"address" json:"address"`
	TaxID         string        `bson:"tax_id" json:"tax_id"`
	Active        bool          `bson:"active" json:"active"`
	CreatedAt     time.Time     `bson:"created_at" json:"created_at"`
	UpdatedAt     time.Time     `bson:"updated_at" json:"updated_at"`
}

// Line is a product line on a stock document. Product details are snapshots for the record.
type Line struct {
	ProductID bson.ObjectID `bson:"product_id" json:"product_id"`
	SKU       string        `bson:"sku" json:"sku"`
	Name      string        `bson:"name" json:"name"`
	Unit      string        `bson:"unit" json:"unit"`
	Qty       int64         `bson:"qty" json:"qty"`
	UnitCost  int64         `bson:"unit_cost" json:"unit_cost"`
}

type StockIn struct {
	ID              bson.ObjectID  `bson:"_id" json:"id"`
	BranchID        bson.ObjectID  `bson:"branch_id" json:"branch_id"`
	Number          string         `bson:"number" json:"number"`
	SupplierID      *bson.ObjectID `bson:"supplier_id" json:"supplier_id"`
	SupplierName    string         `bson:"supplier_name" json:"supplier_name"`
	Reference       string         `bson:"reference" json:"reference"` // supplier invoice / delivery receipt no.
	PurchaseOrderID *bson.ObjectID `bson:"purchase_order_id,omitempty" json:"purchase_order_id,omitempty"`
	PurchaseOrderNo string         `bson:"purchase_order_no,omitempty" json:"purchase_order_no,omitempty"`
	Note            string         `bson:"note" json:"note"`
	Lines           []Line         `bson:"lines" json:"lines"`
	Total           int64          `bson:"total" json:"total"`
	CreatedByID     string         `bson:"created_by_id" json:"created_by_id"`
	CreatedBy       string         `bson:"created_by" json:"created_by"`
	CreatedAt       time.Time      `bson:"created_at" json:"created_at"`
}

type Adjustment struct {
	ID           bson.ObjectID `bson:"_id" json:"id"`
	BranchID     bson.ObjectID `bson:"branch_id" json:"branch_id"`
	Number       string        `bson:"number" json:"number"`
	Reason       string        `bson:"reason" json:"reason"`
	Note         string        `bson:"note" json:"note"`
	Lines        []Line        `bson:"lines" json:"lines"` // Qty is signed; UnitCost is final once posted
	Value        int64         `bson:"value" json:"value"` // sum of |qty x cost|
	Status       string        `bson:"status" json:"status"`
	CreatedByID  string        `bson:"created_by_id" json:"created_by_id"`
	CreatedBy    string        `bson:"created_by" json:"created_by"`
	CreatedAt    time.Time     `bson:"created_at" json:"created_at"`
	DecidedByID  string        `bson:"decided_by_id,omitempty" json:"decided_by_id,omitempty"`
	DecidedBy    string        `bson:"decided_by,omitempty" json:"decided_by,omitempty"`
	DecidedAt    *time.Time    `bson:"decided_at,omitempty" json:"decided_at,omitempty"`
	RejectReason string        `bson:"reject_reason,omitempty" json:"reject_reason,omitempty"`
}

type Count struct {
	ID          bson.ObjectID  `bson:"_id" json:"id"`
	BranchID    bson.ObjectID  `bson:"branch_id" json:"branch_id"`
	Number      string         `bson:"number" json:"number"`
	Scope       string         `bson:"scope" json:"scope"` // all | category | location
	CategoryID  *bson.ObjectID `bson:"category_id" json:"category_id"`
	Location    string         `bson:"location" json:"location"`
	Note        string         `bson:"note" json:"note"`
	Status      string         `bson:"status" json:"status"`
	Lines       []CountLine    `bson:"lines" json:"lines"`
	CreatedByID string         `bson:"created_by_id" json:"created_by_id"`
	CreatedBy   string         `bson:"created_by" json:"created_by"`
	CreatedAt   time.Time      `bson:"created_at" json:"created_at"`
	PostedByID  string         `bson:"posted_by_id,omitempty" json:"posted_by_id,omitempty"`
	PostedBy    string         `bson:"posted_by,omitempty" json:"posted_by,omitempty"`
	PostedAt    *time.Time     `bson:"posted_at,omitempty" json:"posted_at,omitempty"`
}

type CountLine struct {
	ProductID bson.ObjectID `bson:"product_id" json:"product_id"`
	SKU       string        `bson:"sku" json:"sku"`
	Name      string        `bson:"name" json:"name"`
	Unit      string        `bson:"unit" json:"unit"`
	Location  string        `bson:"location" json:"location"`
	Expected  int64         `bson:"expected" json:"expected"` // on hand when the count started
	Counted   *int64        `bson:"counted" json:"counted"`   // nil = not counted yet
	UnitCost  int64         `bson:"unit_cost" json:"unit_cost"`
}

// Transfer moves stock from one branch to another. Stock leaves the source when it is dispatched
// and arrives at the destination, at the cost it left with, when it is received.
type Transfer struct {
	ID           bson.ObjectID  `bson:"_id" json:"id"`
	Number       string         `bson:"number" json:"number"` // numbered by the source branch
	FromBranchID bson.ObjectID  `bson:"from_branch_id" json:"from_branch_id"`
	ToBranchID   bson.ObjectID  `bson:"to_branch_id" json:"to_branch_id"`
	Status       string         `bson:"status" json:"status"`
	Note         string         `bson:"note" json:"note"`
	Lines        []TransferLine `bson:"lines" json:"lines"`
	// Value is what left the source (qty x cost at dispatch); Shortage is the value sent but not
	// received, negative when more arrived than was sent.
	Value         int64      `bson:"value" json:"value"`
	Shortage      int64      `bson:"shortage" json:"shortage"`
	Discrepancies int        `bson:"discrepancies" json:"discrepancies"` // lines received short or over
	CreatedByID   string     `bson:"created_by_id" json:"created_by_id"`
	CreatedBy     string     `bson:"created_by" json:"created_by"`
	CreatedAt     time.Time  `bson:"created_at" json:"created_at"`
	UpdatedAt     time.Time  `bson:"updated_at" json:"updated_at"`
	DispatchedBy  string     `bson:"dispatched_by,omitempty" json:"dispatched_by,omitempty"`
	DispatchedAt  *time.Time `bson:"dispatched_at,omitempty" json:"dispatched_at,omitempty"`
	ReceivedBy    string     `bson:"received_by,omitempty" json:"received_by,omitempty"`
	ReceivedAt    *time.Time `bson:"received_at,omitempty" json:"received_at,omitempty"`
	ReceiveNote   string     `bson:"receive_note,omitempty" json:"receive_note,omitempty"`
	CancelledBy   string     `bson:"cancelled_by,omitempty" json:"cancelled_by,omitempty"`
	CancelledAt   *time.Time `bson:"cancelled_at,omitempty" json:"cancelled_at,omitempty"`
}

// TransferLine: Qty is what was sent; UnitCost is fixed at dispatch; Received is set on receipt.
type TransferLine struct {
	Line     `bson:",inline"`
	Received *int64 `bson:"received" json:"received"`
}

type Settings struct {
	ID string `bson:"_id" json:"-"`
	// Adjustments worth more than this (minor units) need approval; 0 means every adjustment does.
	AdjustmentApprovalThreshold int64     `bson:"adjustment_approval_threshold" json:"adjustment_approval_threshold"`
	UpdatedAt                   time.Time `bson:"updated_at" json:"updated_at"`
}

// PurchaseOrder is what a branch ordered from a supplier. It moves no stock: deliveries are
// stock ins made against it, which add up each line's Received quantity.
type PurchaseOrder struct {
	ID           bson.ObjectID `bson:"_id" json:"id"`
	BranchID     bson.ObjectID `bson:"branch_id" json:"branch_id"`
	Number       string        `bson:"number" json:"number"`
	SupplierID   bson.ObjectID `bson:"supplier_id" json:"supplier_id"`
	SupplierName string        `bson:"supplier_name" json:"supplier_name"`
	Note         string        `bson:"note" json:"note"`
	Lines        []OrderLine   `bson:"lines" json:"lines"`
	Total        int64         `bson:"total" json:"total"`
	Status       string        `bson:"status" json:"status"`
	CreatedByID  string        `bson:"created_by_id" json:"created_by_id"`
	CreatedBy    string        `bson:"created_by" json:"created_by"`
	CreatedAt    time.Time     `bson:"created_at" json:"created_at"`
	OrderedAt    *time.Time    `bson:"ordered_at,omitempty" json:"ordered_at,omitempty"`
	UpdatedAt    time.Time     `bson:"updated_at" json:"updated_at"`
}

type OrderLine struct {
	Line     `bson:",inline"`
	Received int64 `bson:"received" json:"received"` // milli-units delivered so far
}

// SupplierReturn sends stock back to a supplier; it leaves at the branch's average cost.
type SupplierReturn struct {
	ID           bson.ObjectID `bson:"_id" json:"id"`
	BranchID     bson.ObjectID `bson:"branch_id" json:"branch_id"`
	Number       string        `bson:"number" json:"number"`
	SupplierID   bson.ObjectID `bson:"supplier_id" json:"supplier_id"`
	SupplierName string        `bson:"supplier_name" json:"supplier_name"`
	Reference    string        `bson:"reference" json:"reference"` // the supplier's return or credit memo no.
	Note         string        `bson:"note" json:"note"`
	Lines        []Line        `bson:"lines" json:"lines"` // Qty is positive: the amount sent back
	Total        int64         `bson:"total" json:"total"`
	CreatedByID  string        `bson:"created_by_id" json:"created_by_id"`
	CreatedBy    string        `bson:"created_by" json:"created_by"`
	CreatedAt    time.Time     `bson:"created_at" json:"created_at"`
}
