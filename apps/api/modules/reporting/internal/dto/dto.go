package dto

import "time"

type Figures struct {
	Sales  int64 `json:"sales"`
	Net    int64 `json:"net"`    // excluding tax, after returns
	Total  int64 `json:"total"`  // collected
	Profit int64 `json:"profit"` // net minus cost
	Avg    int64 `json:"avg"`    // total paid per sale
}

type BranchDay struct {
	BranchID string `json:"branch_id"`
	Branch   string `json:"branch"`
	Figures
}

type Day struct {
	Date string `json:"date"`
	Figures
}

type OpenShift struct {
	Branch   string    `json:"branch"`
	Register string    `json:"register"`
	Cashier  string    `json:"cashier"`
	OpenedAt time.Time `json:"opened_at"`
}

type Dashboard struct {
	Date       string      `json:"date"`
	Today      Figures     `json:"today"`
	Yesterday  Figures     `json:"yesterday"`
	Branches   []BranchDay `json:"branches"`
	Days       []Day       `json:"days"` // the last 14 days, oldest first
	OpenShifts []OpenShift `json:"open_shifts"`
}

type Cashier struct {
	ID   string `json:"id" bson:"_id"`
	Name string `json:"name" bson:"name"`
}
