// Package posengine computes sale totals: line prices, promos, discounts, tax, rounding,
// tender and refunds. It is pure: no I/O, no clock. The POS runs it (as WebAssembly) to
// ring up a sale and the API runs it again to verify every synced sale, so both must use
// exactly this code.
//
// Money is int64 minor units, quantities int64 milli-units, rates int64 basis points.
package posengine

import (
	"fmt"
	"slices"
)

const (
	MethodPercent = "percent" // promo or discount: Value is basis points off
	MethodFixed   = "fixed"   // discount: Value is an amount off, minor units
	MethodPrice   = "price"   // promo: Value is the promo unit price
)

// Promo is a promotion in effect for the sale's branch at the sale time; the caller filters by branch and date.
type Promo struct {
	ID          string   `json:"id"`
	Method      string   `json:"method"` // percent | price
	Value       int64    `json:"value"`
	ProductIDs  []string `json:"product_ids"`
	CategoryIDs []string `json:"category_ids"`
}

// Discount is one use of a discount type, on a line or on the whole order.
type Discount struct {
	TypeID    string `json:"type_id"`
	Method    string `json:"method"` // percent | fixed
	Value     int64  `json:"value"`
	TaxExempt bool   `json:"tax_exempt"` // the discounted lines are sold without tax (e.g. senior/PWD-type discounts)
}

type Line struct {
	ProductID  string     `json:"product_id"`
	CategoryID string     `json:"category_id"`
	Qty        int64      `json:"qty"`      // milli-units, above zero
	Price      int64      `json:"price"`    // list unit price for the branch
	Override   *int64     `json:"override"` // manual unit price; when set, promos don't apply
	TaxRateBP  int64      `json:"tax_rate_bp"`
	Discounts  []Discount `json:"discounts"` // line discounts, applied in order
}

type Input struct {
	TaxInclusive bool       `json:"tax_inclusive"` // prices already include tax
	Lines        []Line     `json:"lines"`
	Promos       []Promo    `json:"promos"`
	Discounts    []Discount `json:"discounts"` // order discounts, applied in order after line discounts
	Rounding     int64      `json:"rounding"`  // round the total to a multiple of this; 0 or 1 = none
}

type LineResult struct {
	UnitPrice     int64  `json:"unit_price"` // after override or promo
	PromoID       string `json:"promo_id,omitempty"`
	Gross         int64  `json:"gross"`          // qty x unit price
	Exempted      int64  `json:"exempted"`       // tax taken out of an inclusive price because the line is tax-exempt
	LineDiscount  int64  `json:"line_discount"`  // from this line's discounts
	OrderDiscount int64  `json:"order_discount"` // this line's share of the order discounts
	TaxExempt     bool   `json:"tax_exempt"`
	Tax           int64  `json:"tax"`
	Net           int64  `json:"net"`   // excluding tax
	Total         int64  `json:"total"` // what the customer pays for the line
}

type Result struct {
	Lines    []LineResult `json:"lines"`
	Subtotal int64        `json:"subtotal"` // sum of gross
	Exempted int64        `json:"exempted"`
	Discount int64        `json:"discount"` // line + order discounts
	Tax      int64        `json:"tax"`
	Rounding int64        `json:"rounding"` // adjustment added to reach Total
	Total    int64        `json:"total"`
}

// Error is an invalid input; Field uses the API's path format, e.g. lines[0].qty.
type Error struct {
	Field   string `json:"field"`
	Message string `json:"message"`
}

func (e *Error) Error() string { return e.Field + ": " + e.Message }

func invalid(field, format string, args ...any) error {
	return &Error{Field: field, Message: fmt.Sprintf(format, args...)}
}

func checkDiscount(field string, d Discount) error {
	switch {
	case d.Method == MethodPercent && (d.Value < 0 || d.Value > bpScale):
		return invalid(field, "percentage must be between 0 and 100")
	case d.Method == MethodFixed && d.Value < 0:
		return invalid(field, "amount can't be negative")
	case d.Method != MethodPercent && d.Method != MethodFixed:
		return invalid(field, "unknown discount method %q", d.Method)
	}
	return nil
}

func validate(in Input) error {
	if len(in.Lines) == 0 {
		return invalid("lines", "a sale needs at least one line")
	}
	if in.Rounding < 0 {
		return invalid("rounding", "can't be negative")
	}
	for i, l := range in.Lines {
		f := fmt.Sprintf("lines[%d]", i)
		switch {
		case l.Qty <= 0:
			return invalid(f+".qty", "must be above zero")
		case l.Price < 0:
			return invalid(f+".price", "can't be negative")
		case l.Override != nil && *l.Override < 0:
			return invalid(f+".override", "can't be negative")
		case l.TaxRateBP < 0 || l.TaxRateBP > bpScale:
			return invalid(f+".tax_rate_bp", "must be between 0 and 100%%")
		}
		for j, d := range l.Discounts {
			if err := checkDiscount(fmt.Sprintf("%s.discounts[%d]", f, j), d); err != nil {
				return err
			}
		}
	}
	for j, d := range in.Discounts {
		if err := checkDiscount(fmt.Sprintf("discounts[%d]", j), d); err != nil {
			return err
		}
	}
	for j, p := range in.Promos {
		if (p.Method != MethodPercent && p.Method != MethodPrice) || p.Value < 0 || (p.Method == MethodPercent && p.Value > bpScale) {
			return invalid(fmt.Sprintf("promos[%d]", j), "invalid promo")
		}
	}
	return nil
}

// unitPrice applies the override, or else the promo giving the lowest price.
func unitPrice(l Line, promos []Promo) (int64, string) {
	if l.Override != nil {
		return *l.Override, ""
	}
	best, id := l.Price, ""
	for _, p := range promos {
		if !slices.Contains(p.ProductIDs, l.ProductID) && (l.CategoryID == "" || !slices.Contains(p.CategoryIDs, l.CategoryID)) {
			continue
		}
		price := l.Price - percentOf(l.Price, p.Value)
		if p.Method == MethodPrice {
			price = p.Value
		}
		if price < best {
			best, id = price, p.ID
		}
	}
	return best, id
}

// apply takes the discounts off amount in order and returns the total taken.
func apply(amount int64, ds []Discount) int64 {
	off := int64(0)
	for _, d := range ds {
		cut := d.Value
		if d.Method == MethodPercent {
			cut = percentOf(amount-off, d.Value)
		}
		off += min(cut, amount-off)
	}
	return off
}

// allocate splits total across weights in proportion, by largest remainder, so the shares sum exactly to total.
func allocate(total int64, weights []int64) []int64 {
	out := make([]int64, len(weights))
	var sum int64
	for _, w := range weights {
		sum += w
	}
	if sum == 0 || total == 0 {
		return out
	}
	rem := make([]int64, len(weights))
	given := int64(0)
	for i, w := range weights {
		out[i] = total * w / sum
		rem[i] = total * w % sum
		given += out[i]
	}
	idx := make([]int, len(weights))
	for i := range idx {
		idx[i] = i
	}
	slices.SortStableFunc(idx, func(a, b int) int { return int(rem[b] - rem[a]) })
	for k := 0; given < total; k++ {
		out[idx[k%len(idx)]]++
		given++
	}
	return out
}

// Compute rings up a sale.
func Compute(in Input) (Result, error) {
	if err := validate(in); err != nil {
		return Result{}, err
	}
	exemptOrder := slices.ContainsFunc(in.Discounts, func(d Discount) bool { return d.TaxExempt })
	res := Result{Lines: make([]LineResult, len(in.Lines))}
	after := make([]int64, len(in.Lines))
	for i, l := range in.Lines {
		r := &res.Lines[i]
		r.UnitPrice, r.PromoID = unitPrice(l, in.Promos)
		r.Gross = Value(l.Qty, r.UnitPrice)
		r.TaxExempt = l.TaxRateBP > 0 && (exemptOrder || slices.ContainsFunc(l.Discounts, func(d Discount) bool { return d.TaxExempt }))
		base := r.Gross
		if r.TaxExempt && in.TaxInclusive {
			base = withoutTax(r.Gross, l.TaxRateBP)
			r.Exempted = r.Gross - base
		}
		r.LineDiscount = apply(base, l.Discounts)
		after[i] = base - r.LineDiscount
	}

	var sum int64
	for _, a := range after {
		sum += a
	}
	shares := allocate(apply(sum, in.Discounts), after)

	var pre int64
	for i, l := range in.Lines {
		r := &res.Lines[i]
		r.OrderDiscount = shares[i]
		amount := after[i] - shares[i]
		switch {
		case r.TaxExempt || l.TaxRateBP == 0:
			r.Net, r.Total = amount, amount
		case in.TaxInclusive:
			r.Net = withoutTax(amount, l.TaxRateBP)
			r.Tax, r.Total = amount-r.Net, amount
		default:
			r.Tax = percentOf(amount, l.TaxRateBP)
			r.Net, r.Total = amount, amount+r.Tax
		}
		res.Subtotal += r.Gross
		res.Exempted += r.Exempted
		res.Discount += r.LineDiscount + r.OrderDiscount
		res.Tax += r.Tax
		pre += r.Total
	}
	res.Total = roundTo(pre, in.Rounding)
	res.Rounding = res.Total - pre
	return res, nil
}

type Payment struct {
	Amount int64 `json:"amount"`
	Cash   bool  `json:"cash"`
}

// Tender checks the payments cover the total and returns the change, which only cash can give.
func Tender(total int64, payments []Payment) (change int64, err error) {
	var paid, cash int64
	for i, p := range payments {
		if p.Amount <= 0 {
			return 0, invalid(fmt.Sprintf("payments[%d].amount", i), "must be above zero")
		}
		paid += p.Amount
		if p.Cash {
			cash += p.Amount
		}
	}
	if paid < total {
		return 0, invalid("payments", "payments are %d short of the total", total-paid)
	}
	change = paid - total
	if change > cash {
		return 0, invalid("payments", "non-cash payments can't exceed the amount due")
	}
	return change, nil
}

// RefundShare is what returning qty of a sold line gives back, given how much was returned before.
// Shares of successive partial returns add up exactly to the line amount once everything is returned.
func RefundShare(amount, soldQty, returnedBefore, qty int64) (int64, error) {
	if qty <= 0 || soldQty <= 0 || returnedBefore < 0 || returnedBefore+qty > soldQty {
		return 0, invalid("qty", "can't return more than was sold")
	}
	return mulDiv(amount, returnedBefore+qty, soldQty) - mulDiv(amount, returnedBefore, soldQty), nil
}
