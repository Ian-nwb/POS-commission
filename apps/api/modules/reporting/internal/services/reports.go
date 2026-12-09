package services

import (
	"cmp"
	"context"
	"fmt"
	"slices"
	"strconv"
	"time"

	"go.mongodb.org/mongo-driver/v2/bson"

	"pos/api/internal/utils/apperror"
	"pos/api/internal/utils/export"
	"pos/api/internal/utils/report"
	"pos/api/internal/utils/units"
	"pos/api/modules/reporting/internal/models"
	"pos/api/modules/reporting/internal/repositories"
)

var (
	money = units.FormatMoney
	qty   = units.FormatQty
)

type reportFunc func(s *Service, ctx context.Context, q report.Query) (export.Table, error)

// Reports by key. Each answers with one table; the controller sends it as JSON, CSV or PDF.
var reports = map[string]reportFunc{
	"sales-summary":     (*Service).salesSummary,
	"sales-by-product":  (*Service).byProduct,
	"sales-by-category": (*Service).byCategory,
	"sales-by-branch":   (*Service).byBranch,
	"sales-by-cashier":  (*Service).byCashier,
	"sales-by-payment":  (*Service).byPayment,
	"sales-by-hour":     (*Service).byHour,
	"sales-comparison":  (*Service).comparison,
	"profit":            (*Service).profit,
	"discounts":         (*Service).discounts,
	"loss-by-cashier":   (*Service).lossByCashier,
	"voids":             (*Service).voids,
	"returns":           (*Service).returns,
	"price-overrides":   (*Service).overrides,
}

func (s *Service) Report(ctx context.Context, key string, q report.Query) (export.Table, error) {
	fn, ok := reports[key]
	if !ok {
		return export.Table{}, apperror.NotFound("Report")
	}
	return fn(s, ctx, q)
}

// match builds the filter shared by every report, plus the filter lines printed on it.
// Voided sales are left out unless withVoided.
func (s *Service) match(ctx context.Context, q report.Query, lines, withVoided bool) (bson.M, []string, error) {
	if _, _, err := q.Range(time.UTC); err != nil {
		return nil, nil, err
	}
	f := bson.M{"date": bson.M{"$gte": q.From, "$lte": q.To}}
	if !withVoided {
		f["voided"] = false
	}
	if err := report.BranchFilter(ctx, f, "branch_id", q.Branch); err != nil {
		return nil, nil, err
	}
	from, _ := time.Parse("2006-01-02", q.From)
	to, _ := time.Parse("2006-01-02", q.To)
	desc := []string{"Period: " + from.Format("02 Jan 2006") + " to " + to.Format("02 Jan 2006")}
	if q.Branch == "" {
		desc = append(desc, "Branches: all you can access")
	} else {
		id, _ := bson.ObjectIDFromHex(q.Branch)
		desc = append(desc, "Branch: "+s.branchNames(ctx, []bson.ObjectID{id})[id])
	}
	if q.Register != "" {
		id, err := bson.ObjectIDFromHex(q.Register)
		if err != nil {
			return nil, nil, apperror.Field("register", "Unknown register.")
		}
		f["register_id"] = id
		if rs, err := s.org.Registers(ctx, []string{q.Register}); err == nil && len(rs) == 1 {
			desc = append(desc, "Register: "+rs[0].Name+" ("+rs[0].Code+")")
		}
	}
	if q.Cashier != "" {
		f["cashier.id"] = q.Cashier
		if d, err := s.repo.Docs.Get(ctx, bson.M{"cashier.id": q.Cashier}); err == nil {
			desc = append(desc, "Cashier: "+d.Cashier.Name)
		}
	}
	if q.Category != "" {
		if !lines {
			return nil, nil, apperror.Field("category", "This report can't be filtered by category.")
		}
		f["category_id"] = q.Category
		if names, err := s.catalog.CategoryNames(ctx); err == nil {
			desc = append(desc, "Category: "+names[q.Category])
		}
	}
	return f, desc, nil
}

// branchNames maps branch ids to "Name (CODE)".
func (s *Service) branchNames(ctx context.Context, ids []bson.ObjectID) map[bson.ObjectID]string {
	hex := make([]string, len(ids))
	for i, id := range ids {
		hex[i] = id.Hex()
	}
	out := map[bson.ObjectID]string{}
	bs, _ := s.org.Branches(ctx, hex)
	for _, b := range bs {
		id, _ := bson.ObjectIDFromHex(b.ID)
		out[id] = b.Name + " (" + b.Code + ")"
	}
	return out
}

// totals is what most reports add up, per group.
type totals struct {
	Key      bson.RawValue `bson:"_id"`
	Label    string        `bson:"label"`
	Extra    string        `bson:"extra"`
	Sales    int64         `bson:"sales"`
	Returns  int64         `bson:"returns"`
	Items    int64         `bson:"items"`
	Gross    int64         `bson:"gross"`
	Discount int64         `bson:"discount"`
	Refunds  int64         `bson:"refunds"`
	Net      int64         `bson:"net"`
	Tax      int64         `bson:"tax"`
	Total    int64         `bson:"total"`
	Cost     int64         `bson:"cost"`
	Uncosted int64         `bson:"uncosted"`
}

func (t totals) key() string {
	switch t.Key.Type {
	case bson.TypeString:
		return t.Key.StringValue()
	case bson.TypeObjectID:
		return t.Key.ObjectID().Hex()
	case bson.TypeInt32:
		return strconv.Itoa(int(t.Key.Int32()))
	case bson.TypeInt64:
		return strconv.FormatInt(t.Key.Int64(), 10)
	}
	return ""
}

func (t *totals) add(o totals) {
	t.Sales += o.Sales
	t.Returns += o.Returns
	t.Items += o.Items
	t.Gross += o.Gross
	t.Discount += o.Discount
	t.Refunds += o.Refunds
	t.Net += o.Net
	t.Tax += o.Tax
	t.Total += o.Total
	t.Cost += o.Cost
	t.Uncosted += o.Uncosted
}

func when(kind string, v any) bson.M {
	return bson.M{"$sum": bson.M{"$cond": bson.A{bson.M{"$eq": bson.A{"$kind", kind}}, v, 0}}}
}

// group sums docs or lines by key; label and extra keep a display value from the first row.
func group(key, label, extra any, lines bool) bson.M {
	g := bson.M{"_id": key, "items": bson.M{"$sum": "$qty"}, "gross": bson.M{"$sum": "$gross"}, "discount": bson.M{"$sum": "$discount"},
		"refunds": when(models.KindReturn, "$total"), "net": bson.M{"$sum": "$net"}, "tax": bson.M{"$sum": "$tax"},
		"total": bson.M{"$sum": "$total"}, "cost": bson.M{"$sum": "$cost"}}
	if lines {
		g["uncosted"] = bson.M{"$sum": bson.M{"$cond": bson.A{"$costed", 0, 1}}}
	} else {
		g["items"] = bson.M{"$sum": "$items"}
		g["sales"], g["returns"] = when(models.KindSale, 1), when(models.KindReturn, 1)
	}
	if label != nil {
		g["label"] = bson.M{"$first": label}
	}
	if extra != nil {
		g["extra"] = bson.M{"$first": extra}
	}
	return g
}

func (s *Service) sum(ctx context.Context, lines bool, f bson.M, g bson.M, sort bson.D) ([]totals, error) {
	c := s.repo.Docs.C
	if lines {
		c = s.repo.Lines.C
	}
	p := bson.A{bson.M{"$match": f}, bson.M{"$group": g}}
	if sort != nil {
		p = append(p, bson.M{"$sort": sort})
	}
	return repositories.Aggregate[totals](ctx, c, p)
}

func avg(total, n int64) string {
	if n == 0 {
		return ""
	}
	return money(total / n)
}

var right = func(h string, w int) export.Column { return export.Column{Header: h, Right: true, Width: w} }

// ---- Sales ----

func (s *Service) salesSummary(ctx context.Context, q report.Query) (export.Table, error) {
	f, desc, err := s.match(ctx, q, false, false)
	if err != nil {
		return export.Table{}, err
	}
	days, err := s.sum(ctx, false, f, group("$date", nil, nil, false), bson.D{{Key: "_id", Value: 1}})
	if err != nil {
		return export.Table{}, err
	}
	period := func(date string) string { return date }
	label := "Day"
	switch q.Group {
	case "week":
		label = "Week of"
		period = func(date string) string {
			d, _ := time.Parse("2006-01-02", date)
			return d.AddDate(0, 0, -((int(d.Weekday()) + 6) % 7)).Format("2006-01-02") // Monday
		}
	case "month":
		label, period = "Month", func(date string) string { return date[:7] }
	case "", "day":
	default:
		return export.Table{}, apperror.Field("group", "Group by day, week or month.")
	}
	var keys []string
	byPeriod := map[string]*totals{}
	var all totals
	for _, d := range days {
		k := period(d.key())
		if byPeriod[k] == nil {
			byPeriod[k] = &totals{}
			keys = append(keys, k)
		}
		byPeriod[k].add(d)
		all.add(d)
	}
	t, err := s.table(ctx, "Sales summary", desc...)
	t.Columns = []export.Column{{Header: label, Width: 2}, right("Sales", 1), right("Returns", 1), right("Items", 1), right("Gross", 2),
		right("Discounts", 2), right("Refunds", 2), right("Net sales", 2), right("Tax", 2), right("Total", 2)}
	row := func(name string, v totals) []string {
		return []string{name, itoa(v.Sales), itoa(v.Returns), qty(v.Items), money(v.Gross), money(v.Discount), money(-v.Refunds),
			money(v.Net), money(v.Tax), money(v.Total)}
	}
	for _, k := range keys {
		t.Rows = append(t.Rows, row(k, *byPeriod[k]))
	}
	if len(keys) > 0 {
		t.Rows = append(t.Rows, row("Total", all))
		t.Totals = 1
	}
	t.Notes = []string{"Gross is before discounts; returns are included in items, net sales, tax and total. Net sales exclude tax. Voided sales are left out."}
	return t, err
}

func itoa(n int64) string { return strconv.FormatInt(n, 10) }

func (s *Service) byProduct(ctx context.Context, q report.Query) (export.Table, error) {
	f, desc, err := s.match(ctx, q, true, false)
	if err != nil {
		return export.Table{}, err
	}
	rows, err := s.sum(ctx, true, f, group("$product_id", "$name", "$sku", true), bson.D{{Key: "net", Value: -1}})
	if err != nil {
		return export.Table{}, err
	}
	var all totals
	for _, r := range rows {
		all.add(r)
	}
	t, err := s.table(ctx, "Sales by product", desc...)
	t.Columns = []export.Column{{Header: "SKU", Width: 2}, {Header: "Product", Width: 4}, right("Qty sold", 1), right("Discounts", 2),
		right("Net sales", 2), right("Tax", 2), right("Total", 2), right("Share", 1)}
	for _, r := range rows {
		t.Rows = append(t.Rows, []string{r.Extra, r.Label, qty(r.Items), money(r.Discount), money(r.Net), money(r.Tax), money(r.Total), report.Percent(r.Net, all.Net)})
	}
	if len(rows) > 0 {
		t.Rows = append(t.Rows, []string{"", "Total", qty(all.Items), money(all.Discount), money(all.Net), money(all.Tax), money(all.Total), ""})
		t.Totals = 1
	}
	t.Notes = []string{"Quantities are net of returns. Share is of net sales."}
	return t, err
}

func (s *Service) byCategory(ctx context.Context, q report.Query) (export.Table, error) {
	f, desc, err := s.match(ctx, q, true, false)
	if err != nil {
		return export.Table{}, err
	}
	rows, err := s.sum(ctx, true, f, group("$category_id", nil, nil, true), bson.D{{Key: "net", Value: -1}})
	if err != nil {
		return export.Table{}, err
	}
	names, err := s.catalog.CategoryNames(ctx)
	if err != nil {
		return export.Table{}, err
	}
	var all totals
	for _, r := range rows {
		all.add(r)
	}
	t, err := s.table(ctx, "Sales by category", desc...)
	t.Columns = []export.Column{{Header: "Category", Width: 4}, right("Qty sold", 1), right("Discounts", 2), right("Net sales", 2), right("Total", 2), right("Share", 1)}
	for _, r := range rows {
		name := names[r.key()]
		if name == "" {
			name = "Uncategorised"
		}
		t.Rows = append(t.Rows, []string{name, qty(r.Items), money(r.Discount), money(r.Net), money(r.Total), report.Percent(r.Net, all.Net)})
	}
	if len(rows) > 0 {
		t.Rows = append(t.Rows, []string{"Total", qty(all.Items), money(all.Discount), money(all.Net), money(all.Total), ""})
		t.Totals = 1
	}
	return t, err
}

func (s *Service) byBranch(ctx context.Context, q report.Query) (export.Table, error) {
	f, desc, err := s.match(ctx, q, false, false)
	if err != nil {
		return export.Table{}, err
	}
	rows, err := s.sum(ctx, false, f, group("$branch_id", nil, nil, false), bson.D{{Key: "net", Value: -1}})
	if err != nil {
		return export.Table{}, err
	}
	ids := make([]bson.ObjectID, len(rows))
	for i, r := range rows {
		ids[i] = r.Key.ObjectID()
	}
	names := s.branchNames(ctx, ids)
	var all totals
	t, err := s.table(ctx, "Sales by branch", desc...)
	t.Columns = []export.Column{{Header: "Branch", Width: 3}, right("Sales", 1), right("Avg sale", 2), right("Items", 1), right("Discounts", 2),
		right("Refunds", 2), right("Net sales", 2), right("Gross profit", 2), right("Margin", 1), right("Total", 2)}
	row := func(name string, r totals) []string {
		return []string{name, itoa(r.Sales), avg(r.Total-r.Refunds, r.Sales), qty(r.Items), money(r.Discount), money(-r.Refunds), money(r.Net),
			money(r.Net - r.Cost), report.Percent(r.Net-r.Cost, r.Net), money(r.Total)}
	}
	for _, r := range rows {
		all.add(r)
		t.Rows = append(t.Rows, row(names[r.Key.ObjectID()], r))
	}
	if len(rows) > 1 {
		t.Rows = append(t.Rows, row("All branches", all))
		t.Totals = 1
	}
	t.Notes = []string{"Average sale is the total paid per sale. Gross profit uses the cost stock left at; products that don't track stock count at zero cost."}
	return t, err
}

func (s *Service) byCashier(ctx context.Context, q report.Query) (export.Table, error) {
	f, desc, err := s.match(ctx, q, false, false)
	if err != nil {
		return export.Table{}, err
	}
	rows, err := s.sum(ctx, false, f, group("$cashier.id", "$cashier.name", nil, false), bson.D{{Key: "net", Value: -1}})
	if err != nil {
		return export.Table{}, err
	}
	t, err := s.table(ctx, "Sales by cashier", desc...)
	t.Columns = []export.Column{{Header: "Cashier", Width: 3}, right("Sales", 1), right("Avg sale", 2), right("Items", 1), right("Discounts", 2),
		right("Returns", 1), right("Refunds", 2), right("Net sales", 2), right("Total", 2)}
	for _, r := range rows {
		t.Rows = append(t.Rows, []string{r.Label, itoa(r.Sales), avg(r.Total-r.Refunds, r.Sales), qty(r.Items), money(r.Discount), itoa(r.Returns),
			money(-r.Refunds), money(r.Net), money(r.Total)})
	}
	return t, err
}

func (s *Service) byPayment(ctx context.Context, q report.Query) (export.Table, error) {
	f, desc, err := s.match(ctx, q, false, false)
	if err != nil {
		return export.Table{}, err
	}
	type row struct {
		Name     string `bson:"_id"`
		Count    int64  `bson:"count"`
		Received int64  `bson:"received"`
		Refunded int64  `bson:"refunded"`
	}
	rows, err := repositories.Aggregate[row](ctx, s.repo.Docs.C, bson.A{
		bson.M{"$match": f}, bson.M{"$unwind": "$payments"},
		bson.M{"$group": bson.M{"_id": "$payments.name", "count": when(models.KindSale, 1),
			"received": when(models.KindSale, "$payments.amount"), "refunded": when(models.KindReturn, "$payments.amount")}},
		bson.M{"$sort": bson.M{"received": -1}},
	})
	if err != nil {
		return export.Table{}, err
	}
	t, err := s.table(ctx, "Sales by payment method", desc...)
	t.Columns = []export.Column{{Header: "Method", Width: 3}, right("Payments", 1), right("Received", 2), right("Refunded", 2), right("Net", 2)}
	var all row
	for _, r := range rows {
		all.Count, all.Received, all.Refunded = all.Count+r.Count, all.Received+r.Received, all.Refunded+r.Refunded
		t.Rows = append(t.Rows, []string{r.Name, itoa(r.Count), money(r.Received), money(-r.Refunded), money(r.Received + r.Refunded)})
	}
	if len(rows) > 1 {
		t.Rows = append(t.Rows, []string{"Total", itoa(all.Count), money(all.Received), money(-all.Refunded), money(all.Received + all.Refunded)})
		t.Totals = 1
	}
	t.Notes = []string{"Cash is net of change given. A split payment counts once per method."}
	return t, err
}

func (s *Service) byHour(ctx context.Context, q report.Query) (export.Table, error) {
	f, desc, err := s.match(ctx, q, false, false)
	if err != nil {
		return export.Table{}, err
	}
	rows, err := s.sum(ctx, false, f, group("$hour", nil, nil, false), bson.D{{Key: "_id", Value: 1}})
	if err != nil {
		return export.Table{}, err
	}
	var all totals
	for _, r := range rows {
		all.add(r)
	}
	t, err := s.table(ctx, "Sales by hour of day", desc...)
	t.Columns = []export.Column{{Header: "Hour", Width: 2}, right("Sales", 1), right("Avg sale", 2), right("Net sales", 2), right("Share of sales", 1)}
	for _, r := range rows {
		h, _ := strconv.Atoi(r.key())
		t.Rows = append(t.Rows, []string{fmt.Sprintf("%02d:00–%02d:59", h, h), itoa(r.Sales), avg(r.Total-r.Refunds, r.Sales), money(r.Net), report.Percent(r.Sales, all.Sales)})
	}
	t.Notes = []string{"Hours are local to each branch. Use a single branch to see its peak hours."}
	return t, err
}

func (s *Service) comparison(ctx context.Context, q report.Query) (export.Table, error) {
	f, desc, err := s.match(ctx, q, false, false)
	if err != nil {
		return export.Table{}, err
	}
	prev := q.Previous()
	pf, _, err := s.match(ctx, prev, false, false)
	if err != nil {
		return export.Table{}, err
	}
	one := func(f bson.M) (totals, error) {
		rows, err := s.sum(ctx, false, f, group(nil, nil, nil, false), nil)
		if err != nil || len(rows) == 0 {
			return totals{}, err
		}
		return rows[0], nil
	}
	cur, err := one(f)
	if err != nil {
		return export.Table{}, err
	}
	old, err := one(pf)
	if err != nil {
		return export.Table{}, err
	}
	t, err := s.table(ctx, "Period comparison", append(desc, "Previous period: "+prev.From+" to "+prev.To)...)
	t.Columns = []export.Column{{Header: "Measure", Width: 3}, right("This period", 2), right("Previous period", 2), right("Change", 2), right("Change %", 1)}
	add := func(name string, a, b int64, f func(int64) string) {
		t.Rows = append(t.Rows, []string{name, f(a), f(b), f(a - b), report.Percent(a-b, b)})
	}
	count := func(n int64) string { return itoa(n) }
	add("Net sales", cur.Net, old.Net, money)
	add("Gross profit", cur.Net-cur.Cost, old.Net-old.Cost, money)
	add("Sales", cur.Sales, old.Sales, count)
	avgOf := func(v totals) int64 {
		if v.Sales == 0 {
			return 0
		}
		return (v.Total - v.Refunds) / v.Sales
	}
	add("Average sale", avgOf(cur), avgOf(old), money)
	add("Items sold", cur.Items, old.Items, qty)
	add("Discounts", cur.Discount, old.Discount, money)
	add("Refunds", -cur.Refunds, -old.Refunds, money)
	add("Total collected", cur.Total, old.Total, money)
	return t, err
}

// ---- Profit ----

func (s *Service) profit(ctx context.Context, q report.Query) (export.Table, error) {
	f, desc, err := s.match(ctx, q, true, false)
	if err != nil {
		return export.Table{}, err
	}
	var g bson.M
	var head export.Column
	switch q.Group {
	case "", "product":
		g, head = group("$product_id", "$name", "$sku", true), export.Column{Header: "Product", Width: 4}
	case "category":
		g, head = group("$category_id", nil, nil, true), export.Column{Header: "Category", Width: 4}
	case "branch":
		g, head = group("$branch_id", nil, nil, true), export.Column{Header: "Branch", Width: 4}
	default:
		return export.Table{}, apperror.Field("group", "Group by product, category or branch.")
	}
	rows, err := s.sum(ctx, true, f, g, bson.D{{Key: "net", Value: -1}})
	if err != nil {
		return export.Table{}, err
	}
	label := func(r totals) string { return r.Label }
	switch q.Group {
	case "category":
		names, err := s.catalog.CategoryNames(ctx)
		if err != nil {
			return export.Table{}, err
		}
		label = func(r totals) string {
			if n := names[r.key()]; n != "" {
				return n
			}
			return "Uncategorised"
		}
	case "branch":
		ids := make([]bson.ObjectID, len(rows))
		for i, r := range rows {
			ids[i] = r.Key.ObjectID()
		}
		names := s.branchNames(ctx, ids)
		label = func(r totals) string { return names[r.Key.ObjectID()] }
	}
	t, err := s.table(ctx, "Gross profit", desc...)
	t.Columns = []export.Column{head, right("Qty sold", 1), right("Net sales", 2), right("Cost", 2), right("Gross profit", 2), right("Margin", 1)}
	var all totals
	for _, r := range rows {
		all.add(r)
		t.Rows = append(t.Rows, []string{label(r), qty(r.Items), money(r.Net), money(r.Cost), money(r.Net - r.Cost), report.Percent(r.Net-r.Cost, r.Net)})
	}
	if len(rows) > 0 {
		t.Rows = append(t.Rows, []string{"Total", qty(all.Items), money(all.Net), money(all.Cost), money(all.Net - all.Cost), report.Percent(all.Net-all.Cost, all.Net)})
		t.Totals = 1
	}
	t.Notes = []string{"Net sales exclude tax. Cost is the average cost stock left at when it was sold; returns reverse both."}
	if all.Uncosted > 0 {
		t.Notes = append(t.Notes, fmt.Sprintf("%d lines are products that don't track stock; they count at zero cost.", all.Uncosted))
	}
	return t, err
}

// ---- Promotions ----

func (s *Service) discounts(ctx context.Context, q report.Query) (export.Table, error) {
	f, desc, err := s.match(ctx, q, true, false)
	if err != nil {
		return export.Table{}, err
	}
	f["kind"] = models.KindSale
	type row struct {
		Name   string `bson:"_id"`
		Lines  int64  `bson:"lines"`
		Qty    int64  `bson:"qty"`
		Amount int64  `bson:"amount"`
	}
	by := func(field, amount string) ([]row, error) {
		m := bson.M{}
		for k, v := range f {
			m[k] = v
		}
		m[amount] = bson.M{"$ne": 0}
		return repositories.Aggregate[row](ctx, s.repo.Lines.C, bson.A{bson.M{"$match": m},
			bson.M{"$group": bson.M{"_id": "$" + field, "lines": bson.M{"$sum": 1}, "qty": bson.M{"$sum": "$qty"}, "amount": bson.M{"$sum": "$" + amount}}},
			bson.M{"$sort": bson.M{"amount": -1}}})
	}
	promos, err := by("promo_id", "promo_amount")
	if err != nil {
		return export.Table{}, err
	}
	lineDs, err := by("line_discount_names", "line_discount")
	if err != nil {
		return export.Table{}, err
	}
	orderDs, err := by("order_discount_names", "order_discount")
	if err != nil {
		return export.Table{}, err
	}
	ids := make([]string, len(promos))
	for i, p := range promos {
		ids[i] = p.Name
	}
	promoNames, err := s.catalog.PromoNames(ctx, ids)
	if err != nil {
		return export.Table{}, err
	}
	t, err := s.table(ctx, "Promotions and discounts", desc...)
	t.Columns = []export.Column{{Header: "Type", Width: 2}, {Header: "Name", Width: 4}, right("Lines", 1), right("Qty", 1), right("Amount given", 2)}
	var all int64
	for _, r := range promos {
		name := promoNames[r.Name]
		if name == "" {
			name = "Deleted promotion"
		}
		t.Rows = append(t.Rows, []string{"Promotion", name, itoa(r.Lines), qty(r.Qty), money(r.Amount)})
		all += r.Amount
	}
	for _, r := range lineDs {
		t.Rows = append(t.Rows, []string{"Item discount", r.Name, itoa(r.Lines), qty(r.Qty), money(r.Amount)})
		all += r.Amount
	}
	for _, r := range orderDs {
		t.Rows = append(t.Rows, []string{"Sale discount", r.Name, itoa(r.Lines), qty(r.Qty), money(r.Amount)})
		all += r.Amount
	}
	if len(t.Rows) > 0 {
		t.Rows = append(t.Rows, []string{"Total", "", "", "", money(all)})
		t.Totals = 1
	}
	t.Notes = []string{"Promotions: list price minus promotional price. Discounts: amount taken off, including tax where prices include it. Returns are not deducted."}
	return t, err
}

// ---- Loss prevention ----

func (s *Service) lossByCashier(ctx context.Context, q report.Query) (export.Table, error) {
	f, desc, err := s.match(ctx, q, false, true)
	if err != nil {
		return export.Table{}, err
	}
	type docRow struct {
		Name     string `bson:"name"`
		Voids    int64  `bson:"voids"`
		VoidAmt  int64  `bson:"void_amount"`
		Returns  int64  `bson:"returns"`
		Refunds  int64  `bson:"refunds"`
		Discount int64  `bson:"discount"`
	}
	voided := bson.M{"$and": bson.A{bson.M{"$eq": bson.A{"$kind", models.KindSale}}, "$voided"}}
	live := bson.M{"$and": bson.A{bson.M{"$eq": bson.A{"$kind", models.KindSale}}, bson.M{"$not": "$voided"}}}
	docs, err := repositories.Aggregate[struct {
		ID     string `bson:"_id"`
		docRow `bson:",inline"`
	}](ctx, s.repo.Docs.C, bson.A{bson.M{"$match": f}, bson.M{"$group": bson.M{"_id": "$cashier.id", "name": bson.M{"$first": "$cashier.name"},
		"voids": bson.M{"$sum": bson.M{"$cond": bson.A{voided, 1, 0}}}, "void_amount": bson.M{"$sum": bson.M{"$cond": bson.A{voided, "$total", 0}}},
		"returns": when(models.KindReturn, 1), "refunds": when(models.KindReturn, "$total"),
		"discount": bson.M{"$sum": bson.M{"$cond": bson.A{live, "$discount", 0}}}}}})
	if err != nil {
		return export.Table{}, err
	}
	lf := bson.M{}
	for k, v := range f {
		lf[k] = v
	}
	lf["override"], lf["voided"] = true, false
	type ovRow struct {
		ID     string `bson:"_id"`
		Count  int64  `bson:"count"`
		Amount int64  `bson:"amount"`
	}
	ovs, err := repositories.Aggregate[ovRow](ctx, s.repo.Lines.C, bson.A{bson.M{"$match": lf},
		bson.M{"$group": bson.M{"_id": "$cashier.id", "count": bson.M{"$sum": 1}, "amount": bson.M{"$sum": "$override_amount"}}}})
	if err != nil {
		return export.Table{}, err
	}
	ov := map[string]ovRow{}
	for _, o := range ovs {
		ov[o.ID] = o
	}
	// Largest exposure first: voided plus refunded plus given below list.
	exposure := func(id string, d docRow) int64 { return d.VoidAmt - d.Refunds + ov[id].Amount }
	slices.SortFunc(docs, func(a, b struct {
		ID     string `bson:"_id"`
		docRow `bson:",inline"`
	}) int {
		return cmp.Compare(exposure(b.ID, b.docRow), exposure(a.ID, a.docRow))
	})
	t, err := s.table(ctx, "Voids, returns, discounts and overrides by cashier", desc...)
	t.Columns = []export.Column{{Header: "Cashier", Width: 3}, right("Voids", 1), right("Voided", 2), right("Returns", 1), right("Refunded", 2),
		right("Discounts", 2), right("Overrides", 1), right("Below list", 2)}
	for _, d := range docs {
		o := ov[d.ID]
		t.Rows = append(t.Rows, []string{d.Name, itoa(d.Voids), money(d.VoidAmt), itoa(d.Returns), money(-d.Refunds), money(d.Discount), itoa(o.Count), money(o.Amount)})
	}
	t.Notes = []string{"Grouped by the cashier who rang up the sale or took the return. Below list: list price minus the overridden price."}
	return t, err
}

func (s *Service) voids(ctx context.Context, q report.Query) (export.Table, error) {
	f, desc, err := s.match(ctx, q, false, true)
	if err != nil {
		return export.Table{}, err
	}
	f["voided"] = true
	ds, err := s.repo.Docs.All(ctx, f, bson.D{{Key: "at", Value: 1}})
	if err != nil {
		return export.Table{}, err
	}
	t, err := s.table(ctx, "Voided sales", desc...)
	names := s.docBranches(ctx, ds)
	t.Columns = []export.Column{{Header: "Sold", Width: 2}, {Header: "Sale", Width: 2}, {Header: "Branch", Width: 2}, {Header: "Cashier", Width: 2},
		{Header: "Voided by", Width: 2}, {Header: "Approved by", Width: 2}, {Header: "Reason", Width: 3}, right("Amount", 2)}
	var all int64
	for _, d := range ds {
		all += d.Total
		v := d.Void
		if v == nil {
			v = &models.Void{}
		}
		t.Rows = append(t.Rows, []string{t.Time(d.At), d.Number, names[d.BranchID], d.Cashier.Name, v.By, v.ApprovedBy, v.Reason, money(d.Total)})
	}
	t.Notes = []string{fmt.Sprintf("%d voided sales, %s in total.", len(ds), money(all))}
	return t, err
}

func (s *Service) docBranches(ctx context.Context, ds []models.Doc) map[bson.ObjectID]string {
	ids := make([]bson.ObjectID, len(ds))
	for i, d := range ds {
		ids[i] = d.BranchID
	}
	return s.branchNames(ctx, ids)
}

func (s *Service) returns(ctx context.Context, q report.Query) (export.Table, error) {
	f, desc, err := s.match(ctx, q, false, true)
	if err != nil {
		return export.Table{}, err
	}
	f["kind"] = models.KindReturn
	ds, err := s.repo.Docs.All(ctx, f, bson.D{{Key: "at", Value: 1}})
	if err != nil {
		return export.Table{}, err
	}
	t, err := s.table(ctx, "Returns", desc...)
	names := s.docBranches(ctx, ds)
	t.Columns = []export.Column{{Header: "Date", Width: 2}, {Header: "Return", Width: 2}, {Header: "Sale", Width: 2}, {Header: "Branch", Width: 2},
		{Header: "Cashier", Width: 2}, {Header: "Approved by", Width: 2}, {Header: "Reason", Width: 3}, right("Items", 1), right("Refunded", 2)}
	var all int64
	for _, d := range ds {
		all -= d.Total
		t.Rows = append(t.Rows, []string{t.Time(d.At), d.Number, d.SaleNumber, names[d.BranchID], d.Cashier.Name, d.ApprovedBy, d.Reason, qty(-d.Items), money(-d.Total)})
	}
	t.Notes = []string{fmt.Sprintf("%d returns, %s refunded.", len(ds), money(all))}
	return t, err
}

func (s *Service) overrides(ctx context.Context, q report.Query) (export.Table, error) {
	f, desc, err := s.match(ctx, q, true, false)
	if err != nil {
		return export.Table{}, err
	}
	f["override"] = true
	ls, err := s.repo.Lines.All(ctx, f, bson.D{{Key: "at", Value: 1}})
	if err != nil {
		return export.Table{}, err
	}
	t, err := s.table(ctx, "Price overrides", desc...)
	t.Columns = []export.Column{{Header: "Date", Width: 2}, {Header: "Sale", Width: 2}, {Header: "Cashier", Width: 2}, {Header: "Product", Width: 3},
		right("Qty", 1), right("List price", 2), right("Charged", 2), right("Below list", 2), {Header: "Reason", Width: 3}, {Header: "By", Width: 2}}
	var all int64
	for _, l := range ls {
		all += l.OverrideAmount
		t.Rows = append(t.Rows, []string{t.Time(l.At), l.Number, l.Cashier.Name, l.Name, qty(l.Qty), money(l.Price), money(l.Charged), money(l.OverrideAmount), l.OverrideReason, l.OverrideBy})
	}
	t.Notes = []string{fmt.Sprintf("%d overridden lines, %s below list price.", len(ls), money(all))}
	return t, err
}
