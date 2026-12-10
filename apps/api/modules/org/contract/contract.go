// Package contract is the only part of the org module other modules may import.
package contract

import "context"

type Branch struct {
	ID       string
	Code     string
	Name     string
	Timezone string
	Active   bool
}

type Reader interface {
	// Branches returns the branches with the given IDs; unknown IDs are simply absent.
	Branches(ctx context.Context, ids []string) ([]Branch, error)
	Company(ctx context.Context) (Company, error)
	// TaxRates returns every tax rate, active or not.
	TaxRates(ctx context.Context) ([]TaxRate, error)
	// Registers returns the registers with the given IDs; unknown IDs are simply absent.
	Registers(ctx context.Context, ids []string) ([]Register, error)
	// BranchRegisters returns every register of a branch, active or not.
	BranchRegisters(ctx context.Context, branchID string) ([]Register, error)
	// PaymentMethods returns every payment method, active or not.
	PaymentMethods(ctx context.Context) ([]PaymentMethod, error)
	// DiscountTypes returns every discount type, active or not.
	DiscountTypes(ctx context.Context) ([]DiscountType, error)
}

type Register struct {
	ID       string `json:"id"`
	BranchID string `json:"branch_id"`
	Code     string `json:"code"`
	Name     string `json:"name"`
	Active   bool   `json:"active"`
}

const (
	PaymentKindCash    = "cash"
	PaymentKindAccount = "account" // charged to a customer account, paid later
)

type PaymentMethod struct {
	ID                string
	Name              string
	Kind              string // cash | other | account
	RequiresReference bool
	BranchIDs         []string // empty = all branches
	SortOrder         int
	Active            bool
}

// AvailableIn reports whether the method can be used in the branch.
func (m PaymentMethod) AvailableIn(branchID string) bool {
	if len(m.BranchIDs) == 0 {
		return true
	}
	for _, b := range m.BranchIDs {
		if b == branchID {
			return true
		}
	}
	return false
}

type DiscountType struct {
	ID                string
	Name              string
	Method            string // percent | fixed
	Value             int64  // percent: basis points; fixed: minor units
	Scope             string // line | order
	RequiresReference bool
	ReferenceLabel    string
	RequiresApproval  bool
	TaxExempt         bool
	Active            bool
}

type Receipt struct {
	Header           string
	Footer           string
	PaperWidth       int // mm
	ShowTaxBreakdown bool
}

type TaxRate struct {
	ID        string
	Name      string
	RateBP    int64 // basis points: 1200 = 12.00%
	IsDefault bool
	Active    bool
}

type Company struct {
	Name         string
	LegalName    string
	TaxID        string
	Address      string
	Phone        string
	Email        string
	Currency     string
	Timezone     string
	TaxInclusive bool
	Receipt      Receipt
}
