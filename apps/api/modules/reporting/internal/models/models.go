// Package models holds the reporting read models. They are rebuilt from sales records at any
// time (the rebuild-reports command), so nothing here is the system of record.
package models

import (
	"time"

	"go.mongodb.org/mongo-driver/v2/bson"
)

const (
	DocCollection  = "rep_docs"
	LineCollection = "rep_lines"
	KindSale       = "sale"
	KindReturn     = "return"
)

type Person struct {
	ID   string `bson:"id"`
	Name string `bson:"name"`
}

type Payment struct {
	MethodID string `bson:"method_id"`
	Name     string `bson:"name"`
	Amount   int64  `bson:"amount"` // cash net of change; refunds are negative
}

type Void struct {
	At         time.Time `bson:"at"`
	By         string    `bson:"by"`
	ApprovedBy string    `bson:"approved_by"`
	Reason     string    `bson:"reason"`
}

// Doc is one sale or return. Amounts are signed: returns are negative. Date and Hour are local
// to the branch at the time the register recorded it, so late-synced records land on the right day.
type Doc struct {
	ID         string        `bson:"_id"`
	Kind       string        `bson:"kind"`
	Number     string        `bson:"number"`
	SaleID     string        `bson:"sale_id"` // returns: the original sale
	SaleNumber string        `bson:"sale_number"`
	BranchID   bson.ObjectID `bson:"branch_id"`
	RegisterID bson.ObjectID `bson:"register_id"`
	Cashier    Person        `bson:"cashier"`
	At         time.Time     `bson:"at"`
	Date       string        `bson:"date"` // YYYY-MM-DD
	Hour       int           `bson:"hour"`
	Items      int64         `bson:"items"` // milli-units
	Gross      int64         `bson:"gross"`
	Discount   int64         `bson:"discount"`
	Net        int64         `bson:"net"` // excluding tax
	Tax        int64         `bson:"tax"`
	Total      int64         `bson:"total"` // what was paid or refunded, rounding included
	Cost       int64         `bson:"cost"`
	Payments   []Payment     `bson:"payments"`
	Voided     bool          `bson:"voided"`
	Void       *Void         `bson:"void,omitempty"`
	Reason     string        `bson:"reason,omitempty"`      // returns
	ApprovedBy string        `bson:"approved_by,omitempty"` // returns
}

// Line is one line of a sale or return, with the same dimensions as its Doc.
type Line struct {
	ID                 string        `bson:"_id"` // "<doc id>:<line index>"
	DocID              string        `bson:"doc_id"`
	Kind               string        `bson:"kind"`
	Number             string        `bson:"number"`
	BranchID           bson.ObjectID `bson:"branch_id"`
	RegisterID         bson.ObjectID `bson:"register_id"`
	Cashier            Person        `bson:"cashier"`
	At                 time.Time     `bson:"at"`
	Date               string        `bson:"date"`
	Hour               int           `bson:"hour"`
	ProductID          string        `bson:"product_id"`
	SKU                string        `bson:"sku"`
	Name               string        `bson:"name"`
	Unit               string        `bson:"unit"`
	CategoryID         string        `bson:"category_id"`
	Qty                int64         `bson:"qty"`
	Gross              int64         `bson:"gross"`
	Discount           int64         `bson:"discount"` // line + share of order discounts
	Net                int64         `bson:"net"`
	Tax                int64         `bson:"tax"`
	Total              int64         `bson:"total"`
	Cost               int64         `bson:"cost"`
	Costed             bool          `bson:"costed"` // false when the product doesn't track stock
	PromoID            string        `bson:"promo_id,omitempty"`
	PromoAmount        int64         `bson:"promo_amount"`
	LineDiscount       int64         `bson:"line_discount"`
	LineDiscountNames  string        `bson:"line_discount_names,omitempty"`
	OrderDiscount      int64         `bson:"order_discount"`
	OrderDiscountNames string        `bson:"order_discount_names,omitempty"`
	Price              int64         `bson:"price"` // list price
	Charged            int64         `bson:"charged"`
	Override           bool          `bson:"override"`
	OverrideAmount     int64         `bson:"override_amount"` // list minus charged, for the line
	OverrideReason     string        `bson:"override_reason,omitempty"`
	OverrideBy         string        `bson:"override_by,omitempty"`
	Voided             bool          `bson:"voided"`
}
