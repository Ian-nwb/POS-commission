// Package models holds the sales module's stored documents. Records created on a register
// (sales, returns, shifts, cash movements) use the register's UUID as _id.
package models

import (
	"time"

	"go.mongodb.org/mongo-driver/v2/bson"
)

const (
	SaleCollection         = "sal_sales"
	ReturnCollection       = "sal_returns"
	ShiftCollection        = "sal_shifts"
	CashMovementCollection = "sal_cash_movements"
	ExceptionCollection    = "sal_exceptions"
	ApprovalCollection     = "sal_approvals"
	SettingsCollection     = "sal_settings"
	SettingsID             = "settings"
)

const (
	StatusCompleted = "completed"
	StatusVoided    = "voided"
	StatusOpen      = "open"
	StatusClosed    = "closed"
	StatusResolved  = "resolved"
)

const (
	CashIn   = "cash_in"
	CashOut  = "cash_out"
	CashDrop = "drop"
)

// Approval actions (manager PIN uses on the register).
const (
	ApprovePriceOverride = "price_override"
	ApproveDiscount      = "discount"
	ApproveVoid          = "void"
	ApproveReturn        = "return"
	ApproveOverShort     = "over_short"
)

type Person struct {
	ID   string `bson:"id" json:"id"`
	Name string `bson:"name" json:"name"`
}

type AppliedDiscount struct {
	TypeID     string  `bson:"type_id" json:"type_id"`
	Name       string  `bson:"name" json:"name"`
	Method     string  `bson:"method" json:"method"`
	Value      int64   `bson:"value" json:"value"`
	TaxExempt  bool    `bson:"tax_exempt" json:"tax_exempt"`
	Reference  string  `bson:"reference" json:"reference"`
	ApprovedBy *Person `bson:"approved_by,omitempty" json:"approved_by,omitempty"`
}

// SaleLine keeps what the register charged; the figures are posengine's line result.
type SaleLine struct {
	ProductID      string            `bson:"product_id" json:"product_id"`
	SKU            string            `bson:"sku" json:"sku"`
	Name           string            `bson:"name" json:"name"`
	Unit           string            `bson:"unit" json:"unit"`
	CategoryID     string            `bson:"category_id" json:"category_id"`
	Qty            int64             `bson:"qty" json:"qty"`
	Price          int64             `bson:"price" json:"price"` // list price the register used
	Override       *int64            `bson:"override" json:"override"`
	OverrideReason string            `bson:"override_reason,omitempty" json:"override_reason,omitempty"`
	OverrideBy     *Person           `bson:"override_by,omitempty" json:"override_by,omitempty"`
	TaxRateBP      int64             `bson:"tax_rate_bp" json:"tax_rate_bp"`
	Discounts      []AppliedDiscount `bson:"discounts" json:"discounts"`
	UnitPrice      int64             `bson:"unit_price" json:"unit_price"`
	PromoID        string            `bson:"promo_id,omitempty" json:"promo_id,omitempty"`
	Gross          int64             `bson:"gross" json:"gross"`
	Exempted       int64             `bson:"exempted" json:"exempted"`
	LineDiscount   int64             `bson:"line_discount" json:"line_discount"`
	OrderDiscount  int64             `bson:"order_discount" json:"order_discount"`
	TaxExempt      bool              `bson:"tax_exempt" json:"tax_exempt"`
	Tax            int64             `bson:"tax" json:"tax"`
	Net            int64             `bson:"net" json:"net"`
	Total          int64             `bson:"total" json:"total"`
	ReturnedQty    int64             `bson:"returned_qty" json:"returned_qty"`
}

type Payment struct {
	MethodID  string `bson:"method_id" json:"method_id"`
	Name      string `bson:"name" json:"name"`
	Kind      string `bson:"kind" json:"kind"`
	Amount    int64  `bson:"amount" json:"amount"`
	Reference string `bson:"reference" json:"reference"`
}

type Customer struct {
	ID      string `bson:"id,omitempty" json:"id,omitempty"` // the customer account charged, if any
	Name    string `bson:"name" json:"name"`
	TaxID   string `bson:"tax_id" json:"tax_id"`
	Address string `bson:"address" json:"address"`
}

type Void struct {
	ID         string    `bson:"id" json:"id"` // the void record's UUID
	At         time.Time `bson:"at" json:"at"`
	By         Person    `bson:"by" json:"by"`
	ApprovedBy Person    `bson:"approved_by" json:"approved_by"`
	Reason     string    `bson:"reason" json:"reason"`
	ReceivedAt time.Time `bson:"received_at" json:"received_at"`
}

type Sale struct {
	ID            string            `bson:"_id" json:"id"`
	Number        string            `bson:"number" json:"number"`
	BranchID      bson.ObjectID     `bson:"branch_id" json:"branch_id"`
	RegisterID    bson.ObjectID     `bson:"register_id" json:"register_id"`
	DeviceID      string            `bson:"device_id" json:"device_id"`
	ShiftID       string            `bson:"shift_id" json:"shift_id"`
	Cashier       Person            `bson:"cashier" json:"cashier"`
	At            time.Time         `bson:"at" json:"at"` // register clock
	ReceivedAt    time.Time         `bson:"received_at" json:"received_at"`
	Lines         []SaleLine        `bson:"lines" json:"lines"`
	Discounts     []AppliedDiscount `bson:"discounts" json:"discounts"` // order discounts
	RoundingStep  int64             `bson:"rounding_step" json:"rounding_step"`
	Subtotal      int64             `bson:"subtotal" json:"subtotal"`
	Exempted      int64             `bson:"exempted" json:"exempted"`
	Discount      int64             `bson:"discount" json:"discount"`
	Tax           int64             `bson:"tax" json:"tax"`
	Rounding      int64             `bson:"rounding" json:"rounding"`
	Total         int64             `bson:"total" json:"total"`
	Payments      []Payment         `bson:"payments" json:"payments"`
	Change        int64             `bson:"change" json:"change"`
	Customer      *Customer         `bson:"customer,omitempty" json:"customer,omitempty"`
	Status        string            `bson:"status" json:"status"`
	Void          *Void             `bson:"void,omitempty" json:"void,omitempty"`
	ExceptionCode []string          `bson:"exception_codes" json:"exception_codes"`
	UpdatedAt     time.Time         `bson:"updated_at" json:"updated_at"`
}

type ReturnLine struct {
	Line      int    `bson:"line" json:"line"` // index into the sale's lines
	ProductID string `bson:"product_id" json:"product_id"`
	SKU       string `bson:"sku" json:"sku"`
	Name      string `bson:"name" json:"name"`
	Unit      string `bson:"unit" json:"unit"`
	Qty       int64  `bson:"qty" json:"qty"`
	Refund    int64  `bson:"refund" json:"refund"`
	Restock   bool   `bson:"restock" json:"restock"`
}

type Return struct {
	ID             string        `bson:"_id" json:"id"`
	Number         string        `bson:"number" json:"number"`
	BranchID       bson.ObjectID `bson:"branch_id" json:"branch_id"`
	RegisterID     bson.ObjectID `bson:"register_id" json:"register_id"`
	DeviceID       string        `bson:"device_id" json:"device_id"`
	ShiftID        string        `bson:"shift_id" json:"shift_id"`
	SaleID         string        `bson:"sale_id" json:"sale_id"`
	SaleNumber     string        `bson:"sale_number" json:"sale_number"`
	ExchangeSaleID string        `bson:"exchange_sale_id,omitempty" json:"exchange_sale_id,omitempty"`
	Cashier        Person        `bson:"cashier" json:"cashier"`
	ApprovedBy     Person        `bson:"approved_by" json:"approved_by"`
	Reason         string        `bson:"reason" json:"reason"`
	Lines          []ReturnLine  `bson:"lines" json:"lines"`
	RefundTotal    int64         `bson:"refund_total" json:"refund_total"`
	Refunds        []Payment     `bson:"refunds" json:"refunds"`
	At             time.Time     `bson:"at" json:"at"`
	ReceivedAt     time.Time     `bson:"received_at" json:"received_at"`
	ExceptionCode  []string      `bson:"exception_codes" json:"exception_codes"`
}

type Denomination struct {
	Value int64 `bson:"value" json:"value"` // minor units
	Count int64 `bson:"count" json:"count"`
}

type ShiftClose struct {
	ID            string         `bson:"id" json:"id"` // the close record's UUID
	At            time.Time      `bson:"at" json:"at"`
	By            Person         `bson:"by" json:"by"`
	CountedCash   int64          `bson:"counted_cash" json:"counted_cash"`
	Denominations []Denomination `bson:"denominations" json:"denominations"`
	ApprovedBy    *Person        `bson:"approved_by,omitempty" json:"approved_by,omitempty"`
	Note          string         `bson:"note" json:"note"`
	ReceivedAt    time.Time      `bson:"received_at" json:"received_at"`
}

type Shift struct {
	ID           string        `bson:"_id" json:"id"`
	BranchID     bson.ObjectID `bson:"branch_id" json:"branch_id"`
	RegisterID   bson.ObjectID `bson:"register_id" json:"register_id"`
	DeviceID     string        `bson:"device_id" json:"device_id"`
	Cashier      Person        `bson:"cashier" json:"cashier"`
	OpenedAt     time.Time     `bson:"opened_at" json:"opened_at"`
	OpeningFloat int64         `bson:"opening_float" json:"opening_float"`
	Status       string        `bson:"status" json:"status"`
	Close        *ShiftClose   `bson:"close,omitempty" json:"close,omitempty"`
	ReceivedAt   time.Time     `bson:"received_at" json:"received_at"`
}

type CashMovement struct {
	ID         string        `bson:"_id" json:"id"`
	BranchID   bson.ObjectID `bson:"branch_id" json:"branch_id"`
	RegisterID bson.ObjectID `bson:"register_id" json:"register_id"`
	ShiftID    string        `bson:"shift_id" json:"shift_id"`
	Type       string        `bson:"type" json:"type"`
	Amount     int64         `bson:"amount" json:"amount"`
	Reason     string        `bson:"reason" json:"reason"`
	By         Person        `bson:"by" json:"by"`
	At         time.Time     `bson:"at" json:"at"`
	ReceivedAt time.Time     `bson:"received_at" json:"received_at"`
}

// Exception is a synced record that was stored but didn't check out, for a manager to review.
type Exception struct {
	ID         bson.ObjectID `bson:"_id" json:"id"`
	BranchID   bson.ObjectID `bson:"branch_id" json:"branch_id"`
	RegisterID bson.ObjectID `bson:"register_id" json:"register_id"`
	DeviceID   string        `bson:"device_id" json:"device_id"`
	RecordType string        `bson:"record_type" json:"record_type"`
	RecordID   string        `bson:"record_id" json:"record_id"`
	RecordNo   string        `bson:"record_no" json:"record_no"`
	Code       string        `bson:"code" json:"code"`
	Message    string        `bson:"message" json:"message"`
	Details    []string      `bson:"details" json:"details"`
	RawPayload string        `bson:"raw_payload,omitempty" json:"raw_payload,omitempty"` // only when the record couldn't be read
	Status     string        `bson:"status" json:"status"`
	ResolvedBy *Person       `bson:"resolved_by,omitempty" json:"resolved_by,omitempty"`
	ResolvedAt *time.Time    `bson:"resolved_at,omitempty" json:"resolved_at,omitempty"`
	Note       string        `bson:"note" json:"note"`
	CreatedAt  time.Time     `bson:"created_at" json:"created_at"`
}

// Approval is one manager approval given on a register.
type Approval struct {
	ID         bson.ObjectID `bson:"_id" json:"id"`
	BranchID   bson.ObjectID `bson:"branch_id" json:"branch_id"`
	RegisterID bson.ObjectID `bson:"register_id" json:"register_id"`
	Action     string        `bson:"action" json:"action"`
	Approver   Person        `bson:"approver" json:"approver"`
	Cashier    Person        `bson:"cashier" json:"cashier"`
	RecordType string        `bson:"record_type" json:"record_type"`
	RecordID   string        `bson:"record_id" json:"record_id"`
	RecordNo   string        `bson:"record_no" json:"record_no"`
	Amount     int64         `bson:"amount" json:"amount"`
	Detail     string        `bson:"detail" json:"detail"`
	At         time.Time     `bson:"at" json:"at"`
}

type Settings struct {
	ID                 string    `bson:"_id" json:"-"`
	OverShortThreshold int64     `bson:"over_short_threshold" json:"over_short_threshold"`
	UpdatedAt          time.Time `bson:"updated_at" json:"updated_at"`
}
