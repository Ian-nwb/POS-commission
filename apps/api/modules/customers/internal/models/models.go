package models

import (
	"time"

	"go.mongodb.org/mongo-driver/v2/bson"
)

const (
	CustomerCollection = "cust_customers"
	EntryCollection    = "cust_entries"
)

// Entry types on a customer's statement.
const (
	EntryCharge  = "charge"  // a sale charged to the account
	EntryVoid    = "void"    // a charged sale voided
	EntryReturn  = "return"  // goods returned, refunded to the account
	EntryPayment = "payment" // money received from the customer
)

type Customer struct {
	ID          bson.ObjectID `bson:"_id" json:"id"`
	Name        string        `bson:"name" json:"name"`
	Phone       string        `bson:"phone" json:"phone"`
	Email       string        `bson:"email" json:"email"`
	Address     string        `bson:"address" json:"address"`
	TaxID       string        `bson:"tax_id" json:"tax_id"`
	CreditLimit int64         `bson:"credit_limit" json:"credit_limit"` // 0 = can't be charged
	Balance     int64         `bson:"balance" json:"balance"`           // owed; negative is credit
	Note        string        `bson:"note" json:"note"`
	Active      bool          `bson:"active" json:"active"`
	CreatedAt   time.Time     `bson:"created_at" json:"created_at"`
	UpdatedAt   time.Time     `bson:"updated_at" json:"updated_at"`
}

// Entry is one line on a customer's statement. Amount is signed: positive adds to what is owed.
type Entry struct {
	ID           bson.ObjectID `bson:"_id" json:"id"`
	CustomerID   bson.ObjectID `bson:"customer_id" json:"customer_id"`
	BranchID     bson.ObjectID `bson:"branch_id" json:"branch_id"`
	Type         string        `bson:"type" json:"type"`
	Amount       int64         `bson:"amount" json:"amount"`
	BalanceAfter int64         `bson:"-" json:"balance_after"` // worked out in date order when listed
	RefID        string        `bson:"ref_id" json:"ref_id"`   // the sale, return or payment
	RefNo        string        `bson:"ref_no" json:"ref_no"`
	Method       string        `bson:"method,omitempty" json:"method,omitempty"` // payments: how it was paid
	Reference    string        `bson:"reference,omitempty" json:"reference,omitempty"`
	Note         string        `bson:"note,omitempty" json:"note,omitempty"`
	UserName     string        `bson:"user_name,omitempty" json:"user_name,omitempty"`
	At           time.Time     `bson:"at" json:"at"`
}
