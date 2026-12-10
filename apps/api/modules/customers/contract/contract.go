// Package contract is the only part of the customers module other modules may import.
package contract

import "context"

// Account is a customer that can be charged at the register.
type Account struct {
	ID          string
	Name        string
	TaxID       string
	Address     string
	CreditLimit int64 // the most the customer may owe
	Balance     int64 // owed now; negative is credit in the customer's favour
}

type Reader interface {
	// Accounts lists the active customers with a credit limit, by name.
	Accounts(ctx context.Context) ([]Account, error)
}
