package services

import (
	"context"
	"fmt"
	"strconv"

	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo/options"

	"pos/api/internal/utils/export"
	"pos/api/internal/utils/units"
	"pos/api/modules/sales/internal/dto"
	"pos/api/modules/sales/internal/models"
)

const exportLimit = 20000

var money = units.FormatMoney

func moneyPtr(v *int64) string {
	if v == nil {
		return "–"
	}
	return money(*v)
}

// ReceiptTable is a copy of a sale's receipt.
func (s *Service) ReceiptTable(ctx context.Context, id string) (export.Table, error) {
	d, err := s.Sale(ctx, id)
	if err != nil {
		return export.Table{}, err
	}
	sale := d.Sale
	t, err := s.docTable(ctx, "Receipt "+sale.Number, sale.BranchID)
	if err != nil {
		return t, err
	}
	c, err := s.org.Company(ctx)
	if err != nil {
		return t, err
	}
	t.Filters = []string{"Date: " + t.Time(sale.At), "Cashier: " + sale.Cashier.Name}
	if c.LegalName != "" || c.TaxID != "" {
		t.Filters = append([]string{fmt.Sprintf("%s · Tax ID %s", c.LegalName, c.TaxID)}, t.Filters...)
	}
	if sale.Customer != nil {
		t.Filters = append(t.Filters, fmt.Sprintf("Customer: %s · Tax ID %s · %s", sale.Customer.Name, sale.Customer.TaxID, sale.Customer.Address))
	}
	if sale.Status == models.StatusVoided {
		t.Filters = append(t.Filters, "VOIDED "+t.Time(sale.Void.At)+" by "+sale.Void.By.Name+": "+sale.Void.Reason)
	}
	t.Columns = []export.Column{{Header: "Item", Width: 5}, {Header: "Qty", Right: true}, {Header: "Price", Right: true, Width: 2},
		{Header: "Discount", Right: true, Width: 2}, {Header: "Amount", Right: true, Width: 2}}
	for _, l := range sale.Lines {
		name := l.Name
		if l.TaxExempt {
			name += " (tax exempt)"
		}
		t.Rows = append(t.Rows, []string{name, units.FormatQty(l.Qty) + " " + l.Unit, money(l.UnitPrice),
			money(l.LineDiscount + l.OrderDiscount), money(l.Total)})
	}
	t.Notes = []string{"Subtotal: " + money(sale.Subtotal)}
	if sale.Exempted != 0 {
		t.Notes = append(t.Notes, "Tax exemption: -"+money(sale.Exempted))
	}
	if sale.Discount != 0 {
		t.Notes = append(t.Notes, "Discounts: -"+money(sale.Discount))
	}
	for _, d := range append(sale.Discounts, lineDiscounts(sale)...) {
		if d.Reference != "" {
			t.Notes = append(t.Notes, d.Name+" reference: "+d.Reference)
		}
	}
	if sale.Rounding != 0 {
		t.Notes = append(t.Notes, "Rounding: "+money(sale.Rounding))
	}
	t.Notes = append(t.Notes, "Total: "+money(sale.Total), "Tax included: "+money(sale.Tax))
	for _, p := range sale.Payments {
		line := p.Name + ": " + money(p.Amount)
		if p.Reference != "" {
			line += " (ref " + p.Reference + ")"
		}
		t.Notes = append(t.Notes, line)
	}
	if sale.Change != 0 {
		t.Notes = append(t.Notes, "Change: "+money(sale.Change))
	}
	if c.Receipt.Footer != "" {
		t.Notes = append(t.Notes, c.Receipt.Footer)
	}
	t.Notes = append(t.Notes, "Copy from the back office. Not an original receipt.")
	return t, nil
}

func lineDiscounts(sale models.Sale) []models.AppliedDiscount {
	var out []models.AppliedDiscount
	for _, l := range sale.Lines {
		out = append(out, l.Discounts...)
	}
	return out
}

// ReadingTable is the X- or Z-reading of a shift.
func (s *Service) ReadingTable(ctx context.Context, id string) (export.Table, error) {
	d, err := s.Shift(ctx, id)
	if err != nil {
		return export.Table{}, err
	}
	r, sh := d.Reading, d.Shift
	title := "X-reading"
	if r.Kind == "Z" {
		title = "Z-reading"
	}
	t, err := s.docTable(ctx, title, sh.BranchID)
	if err != nil {
		return t, err
	}
	t.Filters = []string{"Register: " + r.RegisterName, "Cashier: " + sh.Cashier.Name, "Opened: " + t.Time(sh.OpenedAt)}
	if sh.Close != nil {
		t.Filters = append(t.Filters, "Closed: "+t.Time(sh.Close.At)+" by "+sh.Close.By.Name)
	}
	t.Columns = []export.Column{{Header: "Item", Width: 3}, {Header: "Count", Right: true}, {Header: "Amount", Right: true, Width: 2}}
	row := func(label string, count any, amount int64) {
		c := ""
		if count != nil {
			c = fmt.Sprint(count)
		}
		t.Rows = append(t.Rows, []string{label, c, money(amount)})
	}
	row("Gross sales", r.SalesCount, r.Gross)
	row("Tax exemptions", nil, -r.Exempted)
	row("Discounts", nil, -r.Discounts)
	row("Rounding", nil, r.Rounding)
	row("Net sales", r.SalesCount, r.NetSales)
	row("Tax included", nil, r.Tax)
	row("Voided sales", r.VoidCount, r.VoidTotal)
	row("Returns", r.ReturnCount, -r.RefundTotal)
	for _, p := range r.Payments {
		row("Payments: "+p.Name, p.Count, p.Amount)
	}
	for _, p := range r.Refunds {
		row("Refunds: "+p.Name, p.Count, -p.Amount)
	}
	row("Opening float", nil, r.OpeningFloat)
	row("Cash in", nil, r.CashIn)
	row("Cash out", nil, -r.CashOut)
	row("Cash drops", nil, -r.Drops)
	t.Notes = []string{"Expected cash in drawer: " + money(r.ExpectedCash)}
	if r.CountedCash != nil {
		t.Notes = append(t.Notes, "Counted cash: "+money(*r.CountedCash), "Over/short: "+money(*r.OverShort))
		if sh.Close.ApprovedBy != nil {
			t.Notes = append(t.Notes, "Signed off by "+sh.Close.ApprovedBy.Name)
		}
	}
	t.Signatures = []string{"Cashier", "Manager"}
	return t, nil
}

func (s *Service) DaySummaryTable(ctx context.Context, date string) (export.Table, error) {
	d, err := s.DaySummary(ctx, date)
	if err != nil {
		return export.Table{}, err
	}
	t, err := s.docTable(ctx, "End-of-day summary "+date, branchOf(ctx))
	if err != nil {
		return t, err
	}
	t.Columns = []export.Column{{Header: "Register", Width: 2}, {Header: "Cashier", Width: 2}, {Header: "Opened", Width: 2},
		{Header: "Closed", Width: 2}, {Header: "Net sales", Right: true, Width: 2}, {Header: "Expected cash", Right: true, Width: 2},
		{Header: "Counted", Right: true, Width: 2}, {Header: "Over/short", Right: true, Width: 2}}
	for _, sh := range d.Shifts {
		closed := "Open"
		if sh.ClosedAt != nil {
			closed = t.Time(*sh.ClosedAt)
		}
		t.Rows = append(t.Rows, []string{sh.Register, sh.Cashier, t.Time(sh.OpenedAt), closed, money(sh.NetSales),
			money(sh.ExpectedCash), moneyPtr(sh.CountedCash), moneyPtr(sh.OverShort)})
	}
	t.Notes = []string{
		fmt.Sprintf("Sales: %d, net %s, tax included %s, discounts %s", d.SalesCount, money(d.NetSales), money(d.Tax), money(d.Discounts)),
		fmt.Sprintf("Voids: %d, %s · Returns: %d, %s refunded", d.VoidCount, money(d.VoidTotal), d.ReturnCount, money(d.RefundTotal)),
	}
	for _, p := range d.Payments {
		t.Notes = append(t.Notes, fmt.Sprintf("%s: %s (%d)", p.Name, money(p.Amount), p.Count))
	}
	t.Notes = append(t.Notes, "Over/short of closed shifts: "+money(d.OverShort))
	if d.OpenShifts > 0 {
		t.Notes = append(t.Notes, strconv.Itoa(d.OpenShifts)+" shifts still open: totals may change.")
	}
	t.Signatures = []string{"Prepared by", "Checked by"}
	return t, nil
}

func (s *Service) SalesTable(ctx context.Context, q string, sq dto.SaleQuery) (export.Table, error) {
	f, err := s.saleFilter(ctx, q, sq)
	if err != nil {
		return export.Table{}, err
	}
	cur, err := s.repo.Sales.C.Find(ctx, f, options.Find().SetSort(newest("at")).SetLimit(exportLimit).
		SetProjection(bson.M{"lines": 0}))
	if err != nil {
		return export.Table{}, err
	}
	var sales []models.Sale
	if err := cur.All(ctx, &sales); err != nil {
		return export.Table{}, err
	}
	t, err := s.docTable(ctx, "Sales", branchOf(ctx))
	if err != nil {
		return t, err
	}
	if sq.From != "" || sq.To != "" {
		t.Filters = append(t.Filters, "Dates: "+sq.From+" to "+sq.To)
	}
	t.Columns = []export.Column{{Header: "Receipt", Width: 2}, {Header: "Date", Width: 2}, {Header: "Cashier", Width: 2},
		{Header: "Status"}, {Header: "Discount", Right: true}, {Header: "Tax", Right: true}, {Header: "Total", Right: true}, {Header: "Flags", Width: 2}}
	var total int64
	for _, sale := range sales {
		t.Rows = append(t.Rows, []string{sale.Number, t.Time(sale.At), sale.Cashier.Name, sale.Status, money(sale.Discount),
			money(sale.Tax), money(sale.Total), fmt.Sprint(len(sale.ExceptionCode))})
		if sale.Status == models.StatusCompleted {
			total += sale.Total
		}
	}
	t.Notes = []string{"Completed sales total: " + money(total)}
	return t, nil
}

var approvalLabel = map[string]string{
	models.ApprovePriceOverride: "Price override", models.ApproveDiscount: "Discount", models.ApproveVoid: "Void",
	models.ApproveReturn: "Return", models.ApproveOverShort: "Cash over/short",
}

func (s *Service) ApprovalsTable(ctx context.Context, q, action, from, to string) (export.Table, error) {
	f, err := s.approvalFilter(ctx, q, action, from, to)
	if err != nil {
		return export.Table{}, err
	}
	list, err := s.repo.Approvals.All(ctx, f, newest("at"))
	if err != nil {
		return export.Table{}, err
	}
	t, err := s.docTable(ctx, "Approvals log", branchOf(ctx))
	if err != nil {
		return t, err
	}
	t.Columns = []export.Column{{Header: "Date", Width: 2}, {Header: "Action", Width: 2}, {Header: "Record", Width: 2},
		{Header: "Approver", Width: 2}, {Header: "Cashier", Width: 2}, {Header: "Amount", Right: true, Width: 2}, {Header: "Detail", Width: 4}}
	for _, a := range list {
		t.Rows = append(t.Rows, []string{t.Time(a.At), approvalLabel[a.Action], a.RecordNo, a.Approver.Name, a.Cashier.Name, money(a.Amount), a.Detail})
	}
	return t, nil
}
