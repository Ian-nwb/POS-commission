package posengine

import (
	"errors"
	"reflect"
	"testing"
)

func p(v int64) *int64 { return &v }

const vat = 1200 // 12.00%

func TestCompute(t *testing.T) {
	senior := Discount{TypeID: "senior", Method: MethodPercent, Value: 2000, TaxExempt: true}
	tests := []struct {
		name string
		in   Input
		want Result // only the totals are compared; lines are checked through want lines when given
		line *LineResult
	}{
		{
			name: "tax-inclusive price",
			in:   Input{TaxInclusive: true, Lines: []Line{{ProductID: "coke", Qty: 2000, Price: 8900, TaxRateBP: vat}}},
			// 17800 / 1.12 = 15892.857 -> 15893 net, 1907 tax
			want: Result{Subtotal: 17800, Tax: 1907, Total: 17800},
			line: &LineResult{UnitPrice: 8900, Gross: 17800, Tax: 1907, Net: 15893, Total: 17800},
		},
		{
			name: "tax-exclusive price",
			in:   Input{Lines: []Line{{Qty: 1000, Price: 10000, TaxRateBP: vat}}},
			want: Result{Subtotal: 10000, Tax: 1200, Total: 11200},
		},
		{
			name: "weighed quantity rounds half away from zero",
			in:   Input{Lines: []Line{{Qty: 375, Price: 32050}}}, // 0.375 kg x 320.50 = 120.1875
			want: Result{Subtotal: 12019, Total: 12019},
		},
		{
			name: "lowest promo wins",
			in: Input{
				Lines:  []Line{{ProductID: "coke", CategoryID: "drinks", Qty: 1000, Price: 8900}},
				Promos: []Promo{{ID: "pct", Method: MethodPercent, Value: 1000, CategoryIDs: []string{"drinks"}}, {ID: "fix", Method: MethodPrice, Value: 7900, ProductIDs: []string{"coke"}}},
			},
			want: Result{Subtotal: 7900, Total: 7900},
			line: &LineResult{UnitPrice: 7900, PromoID: "fix", Gross: 7900, Net: 7900, Total: 7900},
		},
		{
			name: "promo above list price is ignored",
			in:   Input{Lines: []Line{{ProductID: "coke", Qty: 1000, Price: 8900}}, Promos: []Promo{{ID: "x", Method: MethodPrice, Value: 9900, ProductIDs: []string{"coke"}}}},
			want: Result{Subtotal: 8900, Total: 8900},
		},
		{
			name: "override disables promos",
			in:   Input{Lines: []Line{{ProductID: "coke", Qty: 1000, Price: 8900, Override: p(8500)}}, Promos: []Promo{{ID: "x", Method: MethodPrice, Value: 7900, ProductIDs: []string{"coke"}}}},
			want: Result{Subtotal: 8500, Total: 8500},
		},
		{
			name: "line discounts apply in order on the remainder",
			in: Input{Lines: []Line{{Qty: 2000, Price: 8900, Discounts: []Discount{
				{Method: MethodPercent, Value: 1000}, // 1780
				{Method: MethodFixed, Value: 500},
			}}}},
			want: Result{Subtotal: 17800, Discount: 2280, Total: 15520},
		},
		{
			name: "fixed discount is capped at the line",
			in:   Input{Lines: []Line{{Qty: 1000, Price: 3000, Discounts: []Discount{{Method: MethodFixed, Value: 5000}}}}},
			want: Result{Subtotal: 3000, Discount: 3000, Total: 0},
		},
		{
			name: "tax-exempt discount on inclusive price removes tax first",
			in:   Input{TaxInclusive: true, Lines: []Line{{Qty: 1000, Price: 11200, TaxRateBP: vat, Discounts: []Discount{senior}}}},
			// 112.00 -> 100.00 without VAT, 20% off -> 80.00, no tax
			want: Result{Subtotal: 11200, Exempted: 1200, Discount: 2000, Total: 8000},
			line: &LineResult{UnitPrice: 11200, Gross: 11200, Exempted: 1200, LineDiscount: 2000, TaxExempt: true, Net: 8000, Total: 8000},
		},
		{
			name: "tax-exempt discount on exclusive price adds no tax",
			in:   Input{Lines: []Line{{Qty: 1000, Price: 10000, TaxRateBP: vat, Discounts: []Discount{senior}}}},
			want: Result{Subtotal: 10000, Discount: 2000, Total: 8000},
		},
		{
			name: "tax-exempt order discount exempts every taxed line",
			in: Input{TaxInclusive: true, Discounts: []Discount{senior}, Lines: []Line{
				{Qty: 1000, Price: 11200, TaxRateBP: vat},
				{Qty: 1000, Price: 5000}, // untaxed line: discounted, nothing to exempt
			}},
			// lines 100.00 + 50.00 = 150.00, 20% = 30.00 split 20.00 / 10.00
			want: Result{Subtotal: 16200, Exempted: 1200, Discount: 3000, Total: 12000},
		},
		{
			name: "order discount is allocated by largest remainder",
			in:   Input{Discounts: []Discount{{Method: MethodFixed, Value: 1000}}, Lines: []Line{{Qty: 1000, Price: 10000}, {Qty: 1000, Price: 5000}}},
			want: Result{Subtotal: 15000, Discount: 1000, Total: 14000},
		},
		{
			name: "order discount after line discount, then inclusive tax on the rest",
			in: Input{TaxInclusive: true, Discounts: []Discount{{Method: MethodPercent, Value: 1000}}, Lines: []Line{
				{Qty: 1000, Price: 11200, TaxRateBP: vat, Discounts: []Discount{{Method: MethodFixed, Value: 1200}}},
			}},
			// 112 - 12 = 100, -10% = 90.00; tax = 90 - 90/1.12 (80.357 -> 80.36) = 9.64
			want: Result{Subtotal: 11200, Discount: 2200, Tax: 964, Total: 9000},
		},
		{
			name: "cash rounding to 0.25",
			in:   Input{Rounding: 25, Lines: []Line{{Qty: 1000, Price: 1238}}},
			want: Result{Subtotal: 1238, Rounding: 12, Total: 1250},
		},
		{
			name: "cash rounding down",
			in:   Input{Rounding: 25, Lines: []Line{{Qty: 1000, Price: 1234}}},
			want: Result{Subtotal: 1234, Rounding: -9, Total: 1225},
		},
		{
			name: "zero-rated line with exempt discount is not marked exempt",
			in:   Input{TaxInclusive: true, Lines: []Line{{Qty: 1000, Price: 10000, Discounts: []Discount{senior}}}},
			want: Result{Subtotal: 10000, Discount: 2000, Total: 8000},
			line: &LineResult{UnitPrice: 10000, Gross: 10000, LineDiscount: 2000, Net: 8000, Total: 8000},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := Compute(tt.in)
			if err != nil {
				t.Fatal(err)
			}
			if tt.line != nil && got.Lines[0] != *tt.line {
				t.Errorf("line 0 = %+v, want %+v", got.Lines[0], *tt.line)
			}
			got.Lines, tt.want.Lines = nil, nil
			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("got %+v, want %+v", got, tt.want)
			}
		})
	}
}

// Every result must reconcile: line totals add up, and each line splits into net + tax.
func TestComputeInvariants(t *testing.T) {
	in := Input{TaxInclusive: true, Rounding: 25, Discounts: []Discount{{Method: MethodPercent, Value: 733}, {Method: MethodFixed, Value: 137}}}
	for i := range 40 {
		in.Lines = append(in.Lines, Line{Qty: int64(250 + i*137), Price: int64(999 + i*7919%50000), TaxRateBP: []int64{0, vat, 500}[i%3],
			Discounts: []Discount{{Method: MethodPercent, Value: int64(i * 50)}}})
	}
	r, err := Compute(in)
	if err != nil {
		t.Fatal(err)
	}
	var sum, tax, disc, gross int64
	for i, l := range r.Lines {
		if l.Net+l.Tax != l.Total {
			t.Errorf("line %d: net %d + tax %d != total %d", i, l.Net, l.Tax, l.Total)
		}
		if l.Gross-l.Exempted-l.LineDiscount-l.OrderDiscount != l.Total {
			t.Errorf("line %d: gross does not reconcile to total", i)
		}
		sum += l.Total
		tax += l.Tax
		disc += l.LineDiscount + l.OrderDiscount
		gross += l.Gross
	}
	if sum+r.Rounding != r.Total || tax != r.Tax || disc != r.Discount || gross != r.Subtotal || r.Total%25 != 0 {
		t.Errorf("totals do not reconcile: %+v (sum %d)", r, sum)
	}
}

func TestComputeRejectsBadInput(t *testing.T) {
	cases := map[string]Input{
		"lines":                 {},
		"lines[0].qty":          {Lines: []Line{{Qty: 0, Price: 1}}},
		"lines[0].price":        {Lines: []Line{{Qty: 1, Price: -1}}},
		"lines[0].override":     {Lines: []Line{{Qty: 1, Price: 1, Override: p(-5)}}},
		"lines[0].discounts[0]": {Lines: []Line{{Qty: 1, Discounts: []Discount{{Method: MethodPercent, Value: 10001}}}}},
		"discounts[0]":          {Lines: []Line{{Qty: 1}}, Discounts: []Discount{{Method: "bogus"}}},
		"lines[0].tax_rate_bp":  {Lines: []Line{{Qty: 1, TaxRateBP: -1}}},
		"promos[0]":             {Lines: []Line{{Qty: 1}}, Promos: []Promo{{Method: MethodFixed}}},
		"rounding":              {Lines: []Line{{Qty: 1}}, Rounding: -5},
	}
	for field, in := range cases {
		_, err := Compute(in)
		var e *Error
		if !errors.As(err, &e) || e.Field != field {
			t.Errorf("%s: got %v", field, err)
		}
	}
}

func TestTender(t *testing.T) {
	tests := []struct {
		name     string
		total    int64
		payments []Payment
		change   int64
		fails    bool
	}{
		{"exact card", 15520, []Payment{{Amount: 15520}}, 0, false},
		{"cash change", 15520, []Payment{{Amount: 20000, Cash: true}}, 4480, false},
		{"split with cash change", 15520, []Payment{{Amount: 10000}, {Amount: 10000, Cash: true}}, 4480, false},
		{"short", 15520, []Payment{{Amount: 15000, Cash: true}}, 0, true},
		{"card overpaid", 15520, []Payment{{Amount: 16000}}, 0, true},
		{"change larger than cash", 15520, []Payment{{Amount: 15000}, {Amount: 1000, Cash: true}}, 480, false},
		{"card overpay beyond cash", 15520, []Payment{{Amount: 16000}, {Amount: 100, Cash: true}}, 0, true},
		{"zero payment", 0, []Payment{{Amount: 0, Cash: true}}, 0, true},
	}
	for _, tt := range tests {
		change, err := Tender(tt.total, tt.payments)
		if (err != nil) != tt.fails || change != tt.change {
			t.Errorf("%s: change %d err %v", tt.name, change, err)
		}
	}
}

func TestRefundShareAddsUp(t *testing.T) {
	var got, before int64
	for _, q := range []int64{1000, 1000, 1000} {
		r, err := RefundShare(10000, 3000, before, q)
		if err != nil {
			t.Fatal(err)
		}
		got += r
		before += q
	}
	if got != 10000 {
		t.Fatalf("refunds add up to %d, want 10000", got)
	}
	if _, err := RefundShare(10000, 3000, 2500, 1000); err == nil {
		t.Fatal("returning more than was sold must fail")
	}
}
