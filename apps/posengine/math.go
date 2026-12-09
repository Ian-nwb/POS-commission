package posengine

// QtyScale is the number of milli-units in one unit: quantities are int64 milli-units.
const QtyScale = 1000

// bpScale is 100.00% in basis points.
const bpScale = 10000

// mulDiv returns a*b/c rounded half away from zero. c must be positive.
// shortcut: int64 intermediate overflows past ~9.2e18 (e.g. 92 billion pesos x 1,000,000 milli-units), far beyond any sale.
func mulDiv(a, b, c int64) int64 {
	n := a * b
	q, r := n/c, n%c
	if r < 0 {
		r = -r
	}
	if 2*r >= c {
		if n < 0 {
			q--
		} else {
			q++
		}
	}
	return q
}

// Value is qty (milli-units) x unit price (minor units), in minor units.
func Value(qty, unitPrice int64) int64 { return mulDiv(qty, unitPrice, QtyScale) }

// percentOf is bp basis points of amount.
func percentOf(amount, bp int64) int64 { return mulDiv(amount, bp, bpScale) }

// withoutTax removes inclusive tax: the amount the price would be without tax at rate bp.
func withoutTax(amount, bp int64) int64 { return mulDiv(amount, bpScale, bpScale+bp) }

// roundTo rounds v to the nearest multiple of step, half away from zero.
func roundTo(v, step int64) int64 {
	if step <= 1 {
		return v
	}
	return mulDiv(v, 1, step) * step
}
