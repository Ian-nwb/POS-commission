package dto

type Customer struct {
	Name        string `json:"name" validate:"required,max=160"`
	Phone       string `json:"phone" validate:"max=50"`
	Email       string `json:"email" validate:"omitempty,email,max=120"`
	Address     string `json:"address" validate:"max=300"`
	TaxID       string `json:"tax_id" validate:"max=50"`
	CreditLimit int64  `json:"credit_limit" validate:"min=0,max=100000000000"`
	Note        string `json:"note" validate:"max=500"`
	Active      bool   `json:"active"`
}

type Payment struct {
	Amount    int64  `json:"amount" validate:"min=1,max=100000000000"`
	MethodID  string `json:"method_id" validate:"required,mongodb"`
	Reference string `json:"reference" validate:"max=80"`
	Note      string `json:"note" validate:"max=300"`
}
