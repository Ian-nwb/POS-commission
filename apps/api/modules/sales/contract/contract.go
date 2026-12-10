// Package contract is the only part of the sales module other modules may import.
package contract

import (
	"context"
	"encoding/json"
	"time"

	"go.mongodb.org/mongo-driver/v2/bson"
)

// Record types a register pushes. Each record has a client-generated UUID.
const (
	RecordShiftOpen    = "shift_open"
	RecordShiftClose   = "shift_close"
	RecordCashMovement = "cash_movement"
	RecordSale         = "sale"
	RecordVoid         = "void"
	RecordReturn       = "return"
)

type Record struct {
	ID      string          `json:"id"`
	Type    string          `json:"type"`
	Payload json.RawMessage `json:"payload"`
}

// Source says where a record came from. Branch and register come from the device, never the payload.
type Source struct {
	DeviceID   string
	BranchID   string
	RegisterID string
	ReceivedAt time.Time
	Via        string // push | import
}

// Ingest outcomes.
const (
	Accepted  = "accepted"  // stored now
	Duplicate = "duplicate" // stored before; nothing changed
	Retry     = "retry"     // depends on a record the server hasn't received yet (e.g. a void before its sale)
)

type Result struct {
	ID      string `json:"id"`
	Status  string `json:"status"`
	Message string `json:"message,omitempty"`
}

type OpenShift struct {
	ID          string    `json:"id"`
	BranchID    string    `json:"branch_id"`
	RegisterID  string    `json:"register_id"`
	CashierName string    `json:"cashier_name"`
	OpenedAt    time.Time `json:"opened_at"`
}

type Settings struct {
	OverShortThreshold int64 // minor units; a cash difference above this needs a manager's sign-off at close
}

type Ingester interface {
	// Ingest stores one record idempotently. Money already taken is never refused: a record
	// that doesn't check out is stored and flagged as a sync exception.
	Ingest(ctx context.Context, src Source, rec Record) (Result, error)
	// OpenShifts returns the open shift of each register that has one.
	OpenShifts(ctx context.Context, registerIDs []string) ([]OpenShift, error)
	Settings(ctx context.Context) (Settings, error)
	// LastNumbers returns the highest sale and return sequence a register has used, so a
	// replacement PC carries on numbering. Numbers are <prefix><digits>.
	LastNumbers(ctx context.Context, registerID, salePrefix, returnPrefix string) (sale, ret int64, err error)
}

// Events. Payloads are stored as BSON in the outbox.
const (
	EventSaleCompleted   = "sales.sale_completed"
	EventSaleVoided      = "sales.sale_voided"
	EventReturnProcessed = "sales.return_processed"
	EventShiftClosed     = "sales.shift_closed"
	EventSyncException   = "sales.sync_exception_raised"
)

// StockLine is a quantity of a product leaving (sale) or coming back (void, return).
type StockLine struct {
	ProductID string `bson:"product_id"`
	Qty       int64  `bson:"qty"` // milli-units, positive
}

// Account is the part of a sale, void or return that goes on a customer account.
type Account struct {
	CustomerID string    `bson:"customer_id,omitempty"`
	Amount     int64     `bson:"amount,omitempty"` // charged (sale) or credited back (void, return); 0 = none
	At         time.Time `bson:"at"`               // when it happened at the register
}

type SaleCompleted struct {
	SaleID   string      `bson:"sale_id"`
	Number   string      `bson:"number"`
	BranchID string      `bson:"branch_id"`
	Lines    []StockLine `bson:"lines"`
	Account  Account     `bson:"account"`
}

type SaleVoided struct {
	SaleID   string      `bson:"sale_id"`
	Number   string      `bson:"number"`
	BranchID string      `bson:"branch_id"`
	Lines    []StockLine `bson:"lines"`
	Account  Account     `bson:"account"`
}

type ReturnProcessed struct {
	ReturnID string      `bson:"return_id"`
	Number   string      `bson:"number"`
	SaleID   string      `bson:"sale_id"`
	BranchID string      `bson:"branch_id"` // where the goods came back
	Lines    []StockLine `bson:"lines"`     // restockable lines only
	Account  Account     `bson:"account"`
}

type ShiftClosed struct {
	ShiftID    string `bson:"shift_id"`
	BranchID   string `bson:"branch_id"`
	RegisterID string `bson:"register_id"`
}

type SyncException struct {
	ExceptionID string `bson:"exception_id"`
	BranchID    string `bson:"branch_id"`
	Code        string `bson:"code"`
	Message     string `bson:"message"`
}

// ---- Facts for reporting ----
// The fact types decode straight from the stored records, so their bson tags follow the sales models.

type Person struct {
	ID   string `bson:"id"`
	Name string `bson:"name"`
}

type FactDiscount struct {
	Name string `bson:"name"`
}

type FactLine struct {
	ProductID      string         `bson:"product_id"`
	SKU            string         `bson:"sku"`
	Name           string         `bson:"name"`
	Unit           string         `bson:"unit"`
	CategoryID     string         `bson:"category_id"`
	Qty            int64          `bson:"qty"`
	Price          int64          `bson:"price"` // list price
	Override       *int64         `bson:"override"`
	OverrideReason string         `bson:"override_reason"`
	OverrideBy     *Person        `bson:"override_by"`
	Discounts      []FactDiscount `bson:"discounts"`
	UnitPrice      int64          `bson:"unit_price"`
	PromoID        string         `bson:"promo_id"`
	Gross          int64          `bson:"gross"`
	Exempted       int64          `bson:"exempted"`
	LineDiscount   int64          `bson:"line_discount"`
	OrderDiscount  int64          `bson:"order_discount"`
	Tax            int64          `bson:"tax"`
	Net            int64          `bson:"net"` // excluding tax
	Total          int64          `bson:"total"`
}

type FactPayment struct {
	MethodID string `bson:"method_id"`
	Name     string `bson:"name"`
	Kind     string `bson:"kind"`
	Amount   int64  `bson:"amount"`
}

type FactVoid struct {
	At         time.Time `bson:"at"`
	By         Person    `bson:"by"`
	ApprovedBy Person    `bson:"approved_by"`
	Reason     string    `bson:"reason"`
}

type SaleFact struct {
	ID         string         `bson:"_id"`
	Number     string         `bson:"number"`
	BranchID   bson.ObjectID  `bson:"branch_id"`
	RegisterID bson.ObjectID  `bson:"register_id"`
	Cashier    Person         `bson:"cashier"`
	At         time.Time      `bson:"at"` // register clock: when the sale happened
	Lines      []FactLine     `bson:"lines"`
	Discounts  []FactDiscount `bson:"discounts"` // order discounts
	Subtotal   int64          `bson:"subtotal"`
	Exempted   int64          `bson:"exempted"`
	Discount   int64          `bson:"discount"`
	Tax        int64          `bson:"tax"`
	Rounding   int64          `bson:"rounding"`
	Total      int64          `bson:"total"`
	Payments   []FactPayment  `bson:"payments"`
	Change     int64          `bson:"change"`
	Status     string         `bson:"status"` // completed | voided
	Void       *FactVoid      `bson:"void"`
}

type FactReturnLine struct {
	Line      int    `bson:"line"` // index into the sale's lines
	ProductID string `bson:"product_id"`
	Qty       int64  `bson:"qty"`
	Refund    int64  `bson:"refund"`
	Restock   bool   `bson:"restock"`
}

type ReturnFact struct {
	ID          string           `bson:"_id"`
	Number      string           `bson:"number"`
	BranchID    bson.ObjectID    `bson:"branch_id"`
	RegisterID  bson.ObjectID    `bson:"register_id"`
	SaleID      string           `bson:"sale_id"`
	SaleNumber  string           `bson:"sale_number"`
	Cashier     Person           `bson:"cashier"`
	ApprovedBy  Person           `bson:"approved_by"`
	Reason      string           `bson:"reason"`
	Lines       []FactReturnLine `bson:"lines"`
	RefundTotal int64            `bson:"refund_total"`
	Refunds     []FactPayment    `bson:"refunds"`
	At          time.Time        `bson:"at"`
}

// Facts reads completed records for the reporting module.
type Facts interface {
	Sales(ctx context.Context, ids []string) ([]SaleFact, error)
	Returns(ctx context.Context, ids []string) ([]ReturnFact, error)
	// SalesAfter and ReturnsAfter page through every record in id order, for rebuilding reports.
	SalesAfter(ctx context.Context, afterID string, limit int) ([]SaleFact, error)
	ReturnsAfter(ctx context.Context, afterID string, limit int) ([]ReturnFact, error)
	// OpenShiftsIn returns the open shifts of the given branches (all branches when nil).
	OpenShiftsIn(ctx context.Context, branchIDs []string) ([]OpenShift, error)
}
