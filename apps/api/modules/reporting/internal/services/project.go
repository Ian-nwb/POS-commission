package services

import (
	"fmt"
	"math/big"
	"strings"
	"time"

	"pos/api/internal/utils/report"
	"pos/api/internal/utils/units"
	"pos/api/modules/reporting/internal/models"
	salc "pos/api/modules/sales/contract"
)

// cashKind is the org payment kind for cash; change comes out of it.
const cashKind = "cash"

func names(ds []salc.FactDiscount) string {
	out := make([]string, len(ds))
	for i, d := range ds {
		out[i] = d.Name
	}
	return strings.Join(out, " + ")
}

// projectSale turns a sale into its report doc and lines. costs maps product id to the unit cost
// stock left at; products without an entry don't track stock and count at zero cost.
func projectSale(f salc.SaleFact, costs map[string]int64, loc *time.Location) (models.Doc, []models.Line) {
	at := f.At.In(loc)
	d := models.Doc{ID: f.ID, Kind: models.KindSale, Number: f.Number, SaleID: f.ID, SaleNumber: f.Number, BranchID: f.BranchID,
		RegisterID: f.RegisterID, Cashier: models.Person(f.Cashier), At: f.At, Date: report.Date(f.At, loc), Hour: at.Hour(),
		Gross: f.Subtotal, Discount: f.Discount, Tax: f.Tax, Total: f.Total, Payments: []models.Payment{}}
	change := f.Change
	for _, p := range f.Payments {
		amount := p.Amount
		if p.Kind == cashKind {
			amount -= change
			change = 0
		}
		d.Payments = append(d.Payments, models.Payment{MethodID: p.MethodID, Name: p.Name, Amount: amount})
	}
	if f.Void != nil {
		d.Voided = true
		d.Void = &models.Void{At: f.Void.At, By: f.Void.By.Name, ApprovedBy: f.Void.ApprovedBy.Name, Reason: f.Void.Reason}
	}
	orderNames := names(f.Discounts)
	lines := make([]models.Line, len(f.Lines))
	for i, l := range f.Lines {
		cost, costed := costs[l.ProductID]
		ln := models.Line{ID: fmt.Sprintf("%s:%d", f.ID, i), DocID: f.ID, Kind: models.KindSale, Number: f.Number, BranchID: f.BranchID,
			RegisterID: f.RegisterID, Cashier: d.Cashier, At: f.At, Date: d.Date, Hour: d.Hour, ProductID: l.ProductID, SKU: l.SKU,
			Name: l.Name, Unit: l.Unit, CategoryID: l.CategoryID, Qty: l.Qty, Gross: l.Gross, Discount: l.LineDiscount + l.OrderDiscount,
			Net: l.Net, Tax: l.Tax, Total: l.Total, Cost: units.Value(l.Qty, cost), Costed: costed, PromoID: l.PromoID,
			LineDiscount: l.LineDiscount, OrderDiscount: l.OrderDiscount, Price: l.Price, Charged: l.UnitPrice, Voided: d.Voided}
		if l.LineDiscount != 0 {
			ln.LineDiscountNames = names(l.Discounts)
		}
		if l.OrderDiscount != 0 {
			ln.OrderDiscountNames = orderNames
		}
		if l.Override != nil {
			ln.Override, ln.OverrideAmount, ln.OverrideReason = true, units.Value(l.Qty, l.Price-*l.Override), l.OverrideReason
			if l.OverrideBy != nil {
				ln.OverrideBy = l.OverrideBy.Name
			}
		} else if l.PromoID != "" {
			ln.PromoAmount = units.Value(l.Qty, l.Price-l.UnitPrice)
		}
		lines[i] = ln
		d.Items += l.Qty
		d.Net += l.Net
		d.Cost += ln.Cost
	}
	return d, lines
}

// share is v x part / whole, rounded half away from zero, without overflow.
func share(v, part, whole int64) int64 {
	if whole == 0 {
		return 0
	}
	n := new(big.Int).Mul(big.NewInt(v), big.NewInt(part))
	q, r := new(big.Int).QuoRem(n, big.NewInt(whole), new(big.Int))
	if new(big.Int).Mul(new(big.Int).Abs(r), big.NewInt(2)).Cmp(new(big.Int).Abs(big.NewInt(whole))) >= 0 {
		if n.Sign() < 0 {
			q.Sub(q, big.NewInt(1))
		} else {
			q.Add(q, big.NewInt(1))
		}
	}
	return q.Int64()
}

// projectReturn turns a return into negative amounts. Net, discount and cost come from the
// original sale line in proportion to the quantity returned; tax is what's left of the refund.
// orig maps the sale's line index to its report line.
func projectReturn(f salc.ReturnFact, orig map[int]models.Line, loc *time.Location) (models.Doc, []models.Line) {
	at := f.At.In(loc)
	d := models.Doc{ID: f.ID, Kind: models.KindReturn, Number: f.Number, SaleID: f.SaleID, SaleNumber: f.SaleNumber, BranchID: f.BranchID,
		RegisterID: f.RegisterID, Cashier: models.Person(f.Cashier), At: f.At, Date: report.Date(f.At, loc), Hour: at.Hour(),
		Total: -f.RefundTotal, Payments: []models.Payment{}, Reason: f.Reason, ApprovedBy: f.ApprovedBy.Name}
	for _, p := range f.Refunds {
		d.Payments = append(d.Payments, models.Payment{MethodID: p.MethodID, Name: p.Name, Amount: -p.Amount})
	}
	lines := make([]models.Line, len(f.Lines))
	for i, rl := range f.Lines {
		o := orig[rl.Line]
		net := share(o.Net, rl.Qty, o.Qty)
		ln := models.Line{ID: fmt.Sprintf("%s:%d", f.ID, i), DocID: f.ID, Kind: models.KindReturn, Number: f.Number, BranchID: f.BranchID,
			RegisterID: f.RegisterID, Cashier: d.Cashier, At: f.At, Date: d.Date, Hour: d.Hour, ProductID: rl.ProductID, SKU: o.SKU,
			Name: o.Name, Unit: o.Unit, CategoryID: o.CategoryID, Qty: -rl.Qty, Gross: -share(o.Gross, rl.Qty, o.Qty),
			Discount: -share(o.Discount, rl.Qty, o.Qty), Net: -net, Tax: -(rl.Refund - net), Total: -rl.Refund,
			Cost: -share(o.Cost, rl.Qty, o.Qty), Costed: o.Costed, Price: o.Price, Charged: o.Charged}
		lines[i] = ln
		d.Items += ln.Qty
		d.Gross += ln.Gross
		d.Discount += ln.Discount
		d.Net += ln.Net
		d.Tax += ln.Tax
		d.Cost += ln.Cost
	}
	return d, lines
}
