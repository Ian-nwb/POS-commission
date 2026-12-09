package pagination

// Params are list query parameters: ?page=&limit=&sort=&q=
type Params struct {
	Page  int
	Limit int
	Sort  string // field name, "-" prefix for descending
	Q     string
}

func (p Params) Skip() int64 { return int64((p.Page - 1) * p.Limit) }

// Normalize clamps page and limit to sane values.
func (p Params) Normalize() Params {
	if p.Page < 1 {
		p.Page = 1
	}
	if p.Limit < 1 {
		p.Limit = 25
	}
	if p.Limit > 200 {
		p.Limit = 200
	}
	return p
}

type List[T any] struct {
	Data  []T   `json:"data"`
	Page  int   `json:"page"`
	Limit int   `json:"limit"`
	Total int64 `json:"total"`
}

func NewList[T any](data []T, p Params, total int64) List[T] {
	if data == nil {
		data = []T{}
	}
	return List[T]{Data: data, Page: p.Page, Limit: p.Limit, Total: total}
}
