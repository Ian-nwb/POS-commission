package models

import (
	"time"

	"go.mongodb.org/mongo-driver/v2/bson"
)

const (
	CompanyCollection       = "org_company"
	BranchCollection        = "org_branches"
	RegisterCollection      = "org_registers"
	PaymentMethodCollection = "org_payment_methods"
	TaxRateCollection       = "org_tax_rates"
	DiscountTypeCollection  = "org_discount_types"
	CompanyID               = "company"
	StatusActive            = "active"
	StatusArchived          = "archived"
	PaymentKindCash         = "cash"
	PaymentKindOther        = "other"
	PaymentKindAccount      = "account" // charged to a customer account, paid later
)

type Company struct {
	ID           string          `bson:"_id" json:"-"`
	Name         string          `bson:"name" json:"name"`
	LegalName    string          `bson:"legal_name" json:"legal_name"`
	TaxID        string          `bson:"tax_id" json:"tax_id"`
	Address      string          `bson:"address" json:"address"`
	Phone        string          `bson:"phone" json:"phone"`
	Email        string          `bson:"email" json:"email"`
	Currency     string          `bson:"currency" json:"currency"`
	Timezone     string          `bson:"timezone" json:"timezone"`
	TaxInclusive bool            `bson:"tax_inclusive" json:"tax_inclusive"`
	Receipt      ReceiptSettings `bson:"receipt" json:"receipt"`
	UpdatedAt    time.Time       `bson:"updated_at" json:"updated_at"`
}

type ReceiptSettings struct {
	Header           string `bson:"header" json:"header"`
	Footer           string `bson:"footer" json:"footer"`
	PaperWidth       int    `bson:"paper_width" json:"paper_width"` // mm: 58 or 80
	ShowTaxBreakdown bool   `bson:"show_tax_breakdown" json:"show_tax_breakdown"`
}

type Branch struct {
	ID        bson.ObjectID `bson:"_id" json:"id"`
	Code      string        `bson:"code" json:"code"`
	Name      string        `bson:"name" json:"name"`
	Address   string        `bson:"address" json:"address"`
	Phone     string        `bson:"phone" json:"phone"`
	Timezone  string        `bson:"timezone" json:"timezone"`
	Status    string        `bson:"status" json:"status"`
	CreatedAt time.Time     `bson:"created_at" json:"created_at"`
	UpdatedAt time.Time     `bson:"updated_at" json:"updated_at"`
}

type Register struct {
	ID        bson.ObjectID `bson:"_id" json:"id"`
	BranchID  bson.ObjectID `bson:"branch_id" json:"branch_id"`
	Code      string        `bson:"code" json:"code"`
	Name      string        `bson:"name" json:"name"`
	Status    string        `bson:"status" json:"status"`
	CreatedAt time.Time     `bson:"created_at" json:"created_at"`
	UpdatedAt time.Time     `bson:"updated_at" json:"updated_at"`
}

type PaymentMethod struct {
	ID                bson.ObjectID   `bson:"_id" json:"id"`
	Name              string          `bson:"name" json:"name"`
	Kind              string          `bson:"kind" json:"kind"`
	RequiresReference bool            `bson:"requires_reference" json:"requires_reference"`
	BranchIDs         []bson.ObjectID `bson:"branch_ids" json:"branch_ids"` // empty = all branches
	SortOrder         int             `bson:"sort_order" json:"sort_order"`
	Active            bool            `bson:"active" json:"active"`
	System            bool            `bson:"system" json:"system"`
	CreatedAt         time.Time       `bson:"created_at" json:"created_at"`
	UpdatedAt         time.Time       `bson:"updated_at" json:"updated_at"`
}

type TaxRate struct {
	ID        bson.ObjectID `bson:"_id" json:"id"`
	Name      string        `bson:"name" json:"name"`
	RateBP    int64         `bson:"rate_bp" json:"rate_bp"` // basis points: 1200 = 12.00%
	IsDefault bool          `bson:"is_default" json:"is_default"`
	Active    bool          `bson:"active" json:"active"`
	CreatedAt time.Time     `bson:"created_at" json:"created_at"`
	UpdatedAt time.Time     `bson:"updated_at" json:"updated_at"`
}

type DiscountType struct {
	ID                bson.ObjectID `bson:"_id" json:"id"`
	Name              string        `bson:"name" json:"name"`
	Method            string        `bson:"method" json:"method"` // percent | fixed
	Value             int64         `bson:"value" json:"value"`   // percent: basis points; fixed: minor units
	Scope             string        `bson:"scope" json:"scope"`   // line | order
	RequiresReference bool          `bson:"requires_reference" json:"requires_reference"`
	ReferenceLabel    string        `bson:"reference_label" json:"reference_label"`
	RequiresApproval  bool          `bson:"requires_approval" json:"requires_approval"`
	TaxExempt         bool          `bson:"tax_exempt" json:"tax_exempt"`
	Active            bool          `bson:"active" json:"active"`
	CreatedAt         time.Time     `bson:"created_at" json:"created_at"`
	UpdatedAt         time.Time     `bson:"updated_at" json:"updated_at"`
}

const NotificationCollection = "org_notifications"

// Notification kinds.
const (
	NotifyLowStock         = "low_stock"
	NotifyTransferIncoming = "transfer_incoming"
	NotifyTransferReceived = "transfer_received"
	NotifyRegisterStale    = "register_stale"
	NotifySyncException    = "sync_exception"
)

// Notification is an alert for the people who work in a branch. Perm, when set, limits it to
// users holding that permission. Each user's read state is kept in ReadBy.
type Notification struct {
	ID        bson.ObjectID `bson:"_id" json:"id"`
	BranchID  bson.ObjectID `bson:"branch_id" json:"branch_id"`
	Kind      string        `bson:"kind" json:"kind"`
	Title     string        `bson:"title" json:"title"`
	Body      string        `bson:"body" json:"body"`
	Link      string        `bson:"link" json:"link"` // back-office path, opened in the notification's branch
	Perm      string        `bson:"perm" json:"-"`
	CreatedAt time.Time     `bson:"created_at" json:"created_at"`
	ReadBy    []string      `bson:"read_by" json:"-"`
	Read      bool          `bson:"-" json:"read"`
}
