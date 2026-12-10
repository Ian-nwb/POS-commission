package dto

type ReceiptSettings struct {
	Header           string `json:"header" validate:"max=500"`
	Footer           string `json:"footer" validate:"max=500"`
	PaperWidth       int    `json:"paper_width" validate:"oneof=58 80"`
	ShowTaxBreakdown bool   `json:"show_tax_breakdown"`
}

type Company struct {
	Name         string          `json:"name" validate:"required,max=120"`
	LegalName    string          `json:"legal_name" validate:"max=200"`
	TaxID        string          `json:"tax_id" validate:"max=50"`
	Address      string          `json:"address" validate:"max=300"`
	Phone        string          `json:"phone" validate:"max=50"`
	Email        string          `json:"email" validate:"omitempty,email,max=120"`
	Currency     string          `json:"currency" validate:"required,iso4217"`
	Timezone     string          `json:"timezone" validate:"required,timezone"`
	TaxInclusive bool            `json:"tax_inclusive"`
	Receipt      ReceiptSettings `json:"receipt"`
}

type BranchCreate struct {
	Code string `json:"code" validate:"required,min=2,max=6,alphanum"`
	BranchUpdate
}

type BranchUpdate struct {
	Name     string `json:"name" validate:"required,max=120"`
	Address  string `json:"address" validate:"max=300"`
	Phone    string `json:"phone" validate:"max=50"`
	Timezone string `json:"timezone" validate:"required,timezone"`
	Status   string `json:"status" validate:"omitempty,oneof=active archived"`
}

type Register struct {
	Code   string `json:"code" validate:"required,min=2,max=6,alphanum"`
	Name   string `json:"name" validate:"required,max=80"`
	Status string `json:"status" validate:"omitempty,oneof=active archived"`
}

type PaymentMethod struct {
	Name              string   `json:"name" validate:"required,max=60"`
	Kind              string   `json:"kind" validate:"omitempty,oneof=other account"` // set when created only
	RequiresReference bool     `json:"requires_reference"`
	BranchIDs         []string `json:"branch_ids" validate:"dive,mongodb"`
	SortOrder         int      `json:"sort_order" validate:"min=0,max=999"`
	Active            bool     `json:"active"`
}

type TaxRate struct {
	Name      string `json:"name" validate:"required,max=60"`
	RateBP    int64  `json:"rate_bp" validate:"min=0,max=10000"`
	IsDefault bool   `json:"is_default"`
	Active    bool   `json:"active"`
}

type DiscountType struct {
	Name              string `json:"name" validate:"required,max=60"`
	Method            string `json:"method" validate:"required,oneof=percent fixed"`
	Value             int64  `json:"value" validate:"min=1"`
	Scope             string `json:"scope" validate:"required,oneof=line order"`
	RequiresReference bool   `json:"requires_reference"`
	ReferenceLabel    string `json:"reference_label" validate:"required_if=RequiresReference true,max=60"`
	RequiresApproval  bool   `json:"requires_approval"`
	TaxExempt         bool   `json:"tax_exempt"`
	Active            bool   `json:"active"`
}
