// Package dto holds request bodies: the records registers push, and back-office requests.
package dto

import (
	"time"

	"pos/posengine"
)

// ---- Pushed by registers (payload of a sync record) ----

type ShiftOpen struct {
	CashierID    string    `json:"cashier_id" validate:"required,mongodb"`
	OpenedAt     time.Time `json:"opened_at" validate:"required"`
	OpeningFloat int64     `json:"opening_float" validate:"min=0,max=100000000000"`
}

type Denomination struct {
	Value int64 `json:"value" validate:"min=1"`
	Count int64 `json:"count" validate:"min=0,max=1000000"`
}

type ShiftClose struct {
	ShiftID       string         `json:"shift_id" validate:"required,uuid"`
	ClosedAt      time.Time      `json:"closed_at" validate:"required"`
	ClosedBy      string         `json:"closed_by" validate:"required,mongodb"`
	CountedCash   int64          `json:"counted_cash" validate:"min=0,max=100000000000"`
	Denominations []Denomination `json:"denominations" validate:"max=40,dive"`
	ApprovedBy    string         `json:"approved_by" validate:"omitempty,mongodb"`
	Note          string         `json:"note" validate:"max=500"`
	// Sales, voids, returns and cash movements the register recorded in the shift: the close
	// waits until the server has them all, so the over/short is worked out on the whole shift.
	Records int64 `json:"records" validate:"min=0"`
}

type CashMovement struct {
	ShiftID string    `json:"shift_id" validate:"required,uuid"`
	Type    string    `json:"type" validate:"required,oneof=cash_in cash_out drop"`
	Amount  int64     `json:"amount" validate:"min=1,max=100000000000"`
	Reason  string    `json:"reason" validate:"required,max=300"`
	By      string    `json:"by" validate:"required,mongodb"`
	At      time.Time `json:"at" validate:"required"`
}

type DiscountUse struct {
	TypeID     string `json:"type_id" validate:"required,mongodb"`
	Method     string `json:"method" validate:"required,oneof=percent fixed"`
	Value      int64  `json:"value" validate:"min=0"`
	TaxExempt  bool   `json:"tax_exempt"`
	Reference  string `json:"reference" validate:"max=80"`
	ApprovedBy string `json:"approved_by" validate:"omitempty,mongodb"`
}

type SaleLine struct {
	ProductID          string        `json:"product_id" validate:"required,max=64"`
	SKU                string        `json:"sku" validate:"max=64"`
	Name               string        `json:"name" validate:"max=200"`
	Unit               string        `json:"unit" validate:"max=10"`
	CategoryID         string        `json:"category_id" validate:"max=64"`
	Qty                int64         `json:"qty" validate:"min=1,max=1000000000000"`
	Price              int64         `json:"price" validate:"min=0"`
	Override           *int64        `json:"override" validate:"omitnil,min=0"`
	OverrideReason     string        `json:"override_reason" validate:"max=300"`
	OverrideApprovedBy string        `json:"override_approved_by" validate:"omitempty,mongodb"`
	TaxRateBP          int64         `json:"tax_rate_bp" validate:"min=0,max=10000"`
	Discounts          []DiscountUse `json:"discounts" validate:"max=5,dive"`
	// What the register's posengine computed for the line.
	Result posengine.LineResult `json:"result"`
}

type Totals struct {
	Subtotal int64 `json:"subtotal"`
	Exempted int64 `json:"exempted"`
	Discount int64 `json:"discount"`
	Tax      int64 `json:"tax"`
	Rounding int64 `json:"rounding"`
	Total    int64 `json:"total"`
}

type Payment struct {
	MethodID  string `json:"method_id" validate:"required,mongodb"`
	Amount    int64  `json:"amount" validate:"min=1,max=100000000000"`
	Reference string `json:"reference" validate:"max=80"`
}

type Customer struct {
	ID      string `json:"id" validate:"omitempty,mongodb"` // a customer account, when the sale is charged to one
	Name    string `json:"name" validate:"max=160"`
	TaxID   string `json:"tax_id" validate:"max=50"`
	Address string `json:"address" validate:"max=300"`
}

type Sale struct {
	Number       string        `json:"number" validate:"required,max=40"`
	ShiftID      string        `json:"shift_id" validate:"required,uuid"`
	CashierID    string        `json:"cashier_id" validate:"required,mongodb"`
	At           time.Time     `json:"at" validate:"required"`
	Lines        []SaleLine    `json:"lines" validate:"required,min=1,max=500,dive"`
	Discounts    []DiscountUse `json:"discounts" validate:"max=5,dive"`
	RoundingStep int64         `json:"rounding_step" validate:"min=0,max=100000"`
	Totals       Totals        `json:"totals"`
	Payments     []Payment     `json:"payments" validate:"required,min=1,max=10,dive"`
	Change       int64         `json:"change" validate:"min=0"`
	Customer     *Customer     `json:"customer" validate:"omitnil"`
}

type Void struct {
	SaleID     string    `json:"sale_id" validate:"required,uuid"`
	At         time.Time `json:"at" validate:"required"`
	By         string    `json:"by" validate:"required,mongodb"`
	ApprovedBy string    `json:"approved_by" validate:"required,mongodb"`
	Reason     string    `json:"reason" validate:"required,max=300"`
}

type ReturnLine struct {
	Line    int   `json:"line" validate:"min=0,max=499"`
	Qty     int64 `json:"qty" validate:"min=1,max=1000000000000"`
	Refund  int64 `json:"refund" validate:"min=0"`
	Restock bool  `json:"restock"`
}

type Return struct {
	Number         string       `json:"number" validate:"required,max=40"`
	ShiftID        string       `json:"shift_id" validate:"required,uuid"`
	SaleID         string       `json:"sale_id" validate:"required,uuid"`
	ExchangeSaleID string       `json:"exchange_sale_id" validate:"omitempty,uuid"`
	CashierID      string       `json:"cashier_id" validate:"required,mongodb"`
	ApprovedBy     string       `json:"approved_by" validate:"required,mongodb"`
	Reason         string       `json:"reason" validate:"required,max=300"`
	At             time.Time    `json:"at" validate:"required"`
	Lines          []ReturnLine `json:"lines" validate:"required,min=1,max=500,dive"`
	RefundTotal    int64        `json:"refund_total" validate:"min=0"`
	Refunds        []Payment    `json:"refunds" validate:"max=10,dive"`
}

// ---- Back office ----

type Resolve struct {
	Note string `json:"note" validate:"required,max=500"`
}

type Settings struct {
	OverShortThreshold int64 `json:"over_short_threshold" validate:"min=0,max=100000000000"`
}

// SaleQuery filters the sales list. Dates are YYYY-MM-DD in the branch's timezone.
type SaleQuery struct {
	From, To   string
	RegisterID string
	CashierID  string
	Status     string
	Flagged    bool // only sales with sync exceptions
}

// ---- Responses ----

type MethodTotal struct {
	Name   string `json:"name"`
	Kind   string `json:"kind"`
	Count  int    `json:"count"`
	Amount int64  `json:"amount"`
}

// Reading is an X-reading (open shift) or Z-reading (closed shift).
type Reading struct {
	Kind         string        `json:"kind"` // X | Z
	RegisterName string        `json:"register_name"`
	SalesCount   int           `json:"sales_count"`
	Gross        int64         `json:"gross"`
	Exempted     int64         `json:"exempted"`
	Discounts    int64         `json:"discounts"`
	Tax          int64         `json:"tax"`
	Rounding     int64         `json:"rounding"`
	NetSales     int64         `json:"net_sales"`
	VoidCount    int           `json:"void_count"`
	VoidTotal    int64         `json:"void_total"`
	ReturnCount  int           `json:"return_count"`
	RefundTotal  int64         `json:"refund_total"`
	Payments     []MethodTotal `json:"payments"`
	Refunds      []MethodTotal `json:"refunds"`
	CashIn       int64         `json:"cash_in"`
	CashOut      int64         `json:"cash_out"`
	Drops        int64         `json:"drops"`
	OpeningFloat int64         `json:"opening_float"`
	ExpectedCash int64         `json:"expected_cash"`
	CountedCash  *int64        `json:"counted_cash"`
	OverShort    *int64        `json:"over_short"`
}

type DayShift struct {
	ShiftID      string     `json:"shift_id"`
	Register     string     `json:"register"`
	Cashier      string     `json:"cashier"`
	OpenedAt     time.Time  `json:"opened_at"`
	ClosedAt     *time.Time `json:"closed_at"`
	Status       string     `json:"status"`
	NetSales     int64      `json:"net_sales"`
	ExpectedCash int64      `json:"expected_cash"`
	CountedCash  *int64     `json:"counted_cash"`
	OverShort    *int64     `json:"over_short"`
}

// DaySummary is the end-of-day summary of a branch: every shift opened on the business date.
type DaySummary struct {
	Date        string        `json:"date"`
	Shifts      []DayShift    `json:"shifts"`
	SalesCount  int           `json:"sales_count"`
	NetSales    int64         `json:"net_sales"`
	Tax         int64         `json:"tax"`
	Discounts   int64         `json:"discounts"`
	VoidCount   int           `json:"void_count"`
	VoidTotal   int64         `json:"void_total"`
	ReturnCount int           `json:"return_count"`
	RefundTotal int64         `json:"refund_total"`
	Payments    []MethodTotal `json:"payments"`
	OverShort   int64         `json:"over_short"` // closed shifts only
	OpenShifts  int           `json:"open_shifts"`
}
