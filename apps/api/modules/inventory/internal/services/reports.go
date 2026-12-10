package services

import (
	"cmp"
	"context"
	"fmt"
	"slices"
	"time"

	"go.mongodb.org/mongo-driver/v2/bson"

	"pos/api/internal/core/auth"
	"pos/api/internal/utils/apperror"
	"pos/api/internal/utils/export"
	"pos/api/internal/utils/report"
	"pos/api/internal/utils/units"
	catc "pos/api/modules/catalog/contract"
	"pos/api/modules/inventory/internal/models"
)

// Inventory reports read this module's own documents and ledger.
var inventoryReports = map[string]func(s *Service, ctx context.Context, q report.Query) (export.Table, error){
	"shrinkage":              (*Service).shrinkageReport,
	"count-variances":        (*Service).countVariancesReport,
	"transfer-discrepancies": (*Service).transferDiscrepanciesReport,
	"slow-moving":            (*Service).slowMovingReport,
	"fast-movers":            (*Service).fastMoversReport,
	"movements":              (*Service).movementsReport,
	"stock-in-by-supplier":   (*Service).stockInBySupplierReport,
	"supplier-costs":         (*Service).supplierCostsReport,
}

func (s *Service) Report(ctx context.Context, key string, q report.Query) (export.Table, error) {
	fn, ok := inventoryReports[key]
	if !ok {
		return export.Table{}, apperror.NotFound("Report")
	}
	return fn(s, ctx, q)
}

var (
	money = units.FormatMoney
	qty   = units.FormatQty
)

// reportScope filters by branch (field) and starts the table. With dated, it also checks the
// period, read in the branch's timezone (the company's for several branches).
func (s *Service) reportScope(ctx context.Context, title, field string, q report.Query, dated bool) (bson.M, time.Time, time.Time, export.Table, error) {
	f := bson.M{}
	var from, to time.Time
	if err := report.BranchFilter(ctx, f, field, q.Branch); err != nil {
		return nil, from, to, export.Table{}, err
	}
	c, err := s.org.Company(ctx)
	if err != nil {
		return nil, from, to, export.Table{}, err
	}
	loc, err := time.LoadLocation(c.Timezone)
	if err != nil {
		loc = time.UTC
	}
	branch := "Branches: all you can access"
	if q.Branch != "" {
		if bs, err := s.org.Branches(ctx, []string{q.Branch}); err == nil && len(bs) == 1 {
			branch = "Branch: " + bs[0].Name + " (" + bs[0].Code + ")"
			if l, err := time.LoadLocation(bs[0].Timezone); err == nil {
				loc = l
			}
		}
	}
	p, _ := auth.FromContext(ctx)
	t := export.Table{Title: title, Company: c.Name, Timezone: loc.String(), GeneratedBy: p.Name, Filters: []string{branch}}
	if dated {
		if from, to, err = q.Range(loc); err != nil {
			return nil, from, to, t, err
		}
		t.Filters = append([]string{"Period: " + from.Format("02 Jan 2006") + " to " + to.AddDate(0, 0, -1).Format("02 Jan 2006")}, t.Filters...)
	}
	return f, from, to, t, nil
}

func (s *Service) branchCodes(ctx context.Context, ids []bson.ObjectID) map[bson.ObjectID]string {
	hex := make([]string, len(ids))
	for i, id := range ids {
		hex[i] = id.Hex()
	}
	out := map[bson.ObjectID]string{}
	if bs, err := s.org.Branches(ctx, hex); err == nil {
		for _, b := range bs {
			id, _ := bson.ObjectIDFromHex(b.ID)
			out[id] = b.Code
		}
	}
	return out
}

func (s *Service) productsByID(ctx context.Context, ids []bson.ObjectID) (map[bson.ObjectID]catc.Product, error) {
	hex := make([]string, len(ids))
	for i, id := range ids {
		hex[i] = id.Hex()
	}
	ps, err := s.catalog.Products(ctx, hex)
	out := map[bson.ObjectID]catc.Product{}
	for _, p := range ps {
		id, _ := bson.ObjectIDFromHex(p.ID)
		out[id] = p
	}
	return out, err
}

func (s *Service) shrinkageReport(ctx context.Context, q report.Query) (export.Table, error) {
	f, from, to, t, err := s.reportScope(ctx, "Adjustments by reason", "branch_id", q, true)
	if err != nil {
		return t, err
	}
	f["status"], f["decided_at"] = models.StatusPosted, bson.M{"$gte": from, "$lt": to}
	as, err := s.repo.Adjustments.All(ctx, f, nil)
	if err != nil {
		return t, err
	}
	type acc struct{ docs, lines, out, in, value int64 }
	by := map[string]*acc{}
	var all acc
	for _, a := range as {
		r := by[a.Reason]
		if r == nil {
			r = &acc{}
			by[a.Reason] = r
		}
		r.docs++
		for _, l := range a.Lines {
			v := units.Value(l.Qty, l.UnitCost)
			r.lines++
			r.value += v
			if l.Qty < 0 {
				r.out += -l.Qty
			} else {
				r.in += l.Qty
			}
		}
	}
	t.Columns = []export.Column{{Header: "Reason", Width: 3}, {Header: "Adjustments", Right: true}, {Header: "Lines", Right: true},
		{Header: "Qty removed", Right: true, Width: 2}, {Header: "Qty added", Right: true, Width: 2}, {Header: "Value", Right: true, Width: 2}}
	keys := make([]string, 0, len(by))
	for k := range by {
		keys = append(keys, k)
	}
	slices.SortFunc(keys, func(a, b string) int { return cmp.Compare(by[a].value, by[b].value) }) // biggest loss first
	for _, k := range keys {
		r := by[k]
		all.docs, all.lines, all.out, all.in, all.value = all.docs+r.docs, all.lines+r.lines, all.out+r.out, all.in+r.in, all.value+r.value
		t.Rows = append(t.Rows, []string{reasonLabels[k], fmt.Sprint(r.docs), fmt.Sprint(r.lines), qty(r.out), qty(r.in), money(r.value)})
	}
	if len(keys) > 0 {
		t.Rows = append(t.Rows, []string{"Total", fmt.Sprint(all.docs), fmt.Sprint(all.lines), qty(all.out), qty(all.in), money(all.value)})
		t.Totals = 1
	}
	t.Notes = []string{"Posted adjustments only, by posting date. Value is signed at the cost posted: negative is stock lost."}
	return t, nil
}

func (s *Service) countVariancesReport(ctx context.Context, q report.Query) (export.Table, error) {
	f, from, to, t, err := s.reportScope(ctx, "Stock count variances", "branch_id", q, true)
	if err != nil {
		return t, err
	}
	f["status"], f["posted_at"] = models.StatusPosted, bson.M{"$gte": from, "$lt": to}
	cs, err := s.repo.Counts.All(ctx, f, bson.D{{Key: "posted_at", Value: 1}})
	if err != nil {
		return t, err
	}
	ids := make([]bson.ObjectID, len(cs))
	for i, c := range cs {
		ids[i] = c.BranchID
	}
	codes := s.branchCodes(ctx, ids)
	t.Columns = []export.Column{{Header: "Count", Width: 2}, {Header: "Branch"}, {Header: "Posted", Width: 2}, {Header: "Posted by", Width: 2},
		{Header: "Counted", Right: true}, {Header: "With variance", Right: true}, {Header: "Short", Right: true, Width: 2},
		{Header: "Over", Right: true, Width: 2}, {Header: "Net variance", Right: true, Width: 2}}
	var allShort, allOver int64
	for _, c := range cs {
		var counted, varied, short, over int64
		for _, l := range c.Lines {
			if l.Counted == nil {
				continue
			}
			counted++
			if d := *l.Counted - l.Expected; d != 0 {
				varied++
				if v := units.Value(d, l.UnitCost); v < 0 {
					short += v
				} else {
					over += v
				}
			}
		}
		allShort, allOver = allShort+short, allOver+over
		t.Rows = append(t.Rows, []string{c.Number, codes[c.BranchID], t.Time(*c.PostedAt), c.PostedBy, fmt.Sprint(counted), fmt.Sprint(varied), money(short), money(over), money(short + over)})
	}
	t.Notes = []string{fmt.Sprintf("Short %s · Over %s · Net %s, at the cost each count was posted at.", money(allShort), money(allOver), money(allShort+allOver))}
	return t, nil
}

func (s *Service) transferDiscrepanciesReport(ctx context.Context, q report.Query) (export.Table, error) {
	f, from, to, t, err := s.reportScope(ctx, "Transfer discrepancies", "to_branch_id", q, true)
	if err != nil {
		return t, err
	}
	// A transfer belongs to the report when either branch is in scope.
	if dest, ok := f["to_branch_id"]; ok {
		delete(f, "to_branch_id")
		f["$or"] = bson.A{bson.M{"to_branch_id": dest}, bson.M{"from_branch_id": dest}}
	}
	f["status"], f["received_at"], f["discrepancies"] = models.StatusReceived, bson.M{"$gte": from, "$lt": to}, bson.M{"$gt": 0}
	ts, err := s.repo.Transfers.All(ctx, f, bson.D{{Key: "received_at", Value: 1}})
	if err != nil {
		return t, err
	}
	var ids []bson.ObjectID
	for _, tr := range ts {
		ids = append(ids, tr.FromBranchID, tr.ToBranchID)
	}
	codes := s.branchCodes(ctx, ids)
	t.Columns = []export.Column{{Header: "Transfer", Width: 2}, {Header: "From"}, {Header: "To"}, {Header: "Received", Width: 2},
		{Header: "Received by", Width: 2}, {Header: "Lines differing", Right: true}, {Header: "Value short", Right: true, Width: 2}, {Header: "Note", Width: 4}}
	var all int64
	for _, tr := range ts {
		all += tr.Shortage
		t.Rows = append(t.Rows, []string{tr.Number, codes[tr.FromBranchID], codes[tr.ToBranchID], t.Time(*tr.ReceivedAt), tr.ReceivedBy,
			fmt.Sprint(tr.Discrepancies), money(tr.Shortage), tr.ReceiveNote})
	}
	t.Notes = []string{"Value short is at the cost the goods were sent at; negative means more arrived than was sent. Total: " + money(all)}
	return t, nil
}

// lastSold maps (branch, product) to its latest sale in the ledger. Only the one-time
// last_sold_at backfill needs it; reports read last_sold_at on the stock rows.
func (s *Service) lastSold(ctx context.Context, f bson.M) (map[[2]bson.ObjectID]time.Time, error) {
	type row struct {
		ID struct {
			B bson.ObjectID `bson:"b"`
			P bson.ObjectID `bson:"p"`
		} `bson:"_id"`
		At time.Time `bson:"at"`
	}
	m := bson.M{"type": models.MoveSale}
	for k, v := range f {
		m[k] = v
	}
	cur, err := s.repo.Ledger.C.Aggregate(ctx, bson.A{bson.M{"$match": m},
		bson.M{"$group": bson.M{"_id": bson.M{"b": "$branch_id", "p": "$product_id"}, "at": bson.M{"$max": "$at"}}}})
	if err != nil {
		return nil, err
	}
	var rows []row
	if err := cur.All(ctx, &rows); err != nil {
		return nil, err
	}
	out := map[[2]bson.ObjectID]time.Time{}
	for _, r := range rows {
		out[[2]bson.ObjectID{r.ID.B, r.ID.P}] = r.At
	}
	return out, nil
}

func (s *Service) slowMovingReport(ctx context.Context, q report.Query) (export.Table, error) {
	days := q.Days
	if days <= 0 {
		days = 30
	}
	if days > 730 {
		return export.Table{}, apperror.Field("days", "Look back at most 730 days.")
	}
	f, _, _, t, err := s.reportScope(ctx, "Slow-moving and dead stock", "branch_id", q, false)
	if err != nil {
		return t, err
	}
	t.Filters = append(t.Filters, fmt.Sprintf("No sales in the last %d days", days))
	f["qty"] = bson.M{"$gt": 0}
	f["$or"] = bson.A{bson.M{"last_sold_at": nil}, bson.M{"last_sold_at": bson.M{"$lt": now().AddDate(0, 0, -days)}}}
	slow, err := s.repo.Stock.All(ctx, f, nil)
	if err != nil {
		return t, err
	}
	var bids, pids []bson.ObjectID
	for _, st := range slow {
		bids, pids = append(bids, st.BranchID), append(pids, st.ProductID)
	}
	products, err := s.productsByID(ctx, pids)
	if err != nil {
		return t, err
	}
	codes := s.branchCodes(ctx, bids)
	slices.SortFunc(slow, func(a, b models.Stock) int {
		return cmp.Compare(units.Value(b.Qty, b.AvgCost), units.Value(a.Qty, a.AvgCost))
	})
	t.Columns = []export.Column{{Header: "Branch"}, {Header: "SKU", Width: 2}, {Header: "Product", Width: 4}, {Header: "On hand", Right: true},
		{Header: "Value", Right: true, Width: 2}, {Header: "Last sold", Width: 2}}
	var all int64
	for _, st := range slow {
		p := products[st.ProductID]
		if !p.Active {
			continue // archived products aren't on sale anyway
		}
		last := "Never"
		if st.LastSoldAt != nil {
			last = t.Time(*st.LastSoldAt)
		}
		v := units.Value(st.Qty, st.AvgCost)
		all += v
		t.Rows = append(t.Rows, []string{codes[st.BranchID], p.SKU, p.Name, qty(st.Qty), money(v), last})
	}
	t.Notes = []string{"Active products with stock on hand. Value at average cost: " + money(all)}
	return t, nil
}

// movementTotals sums ledger quantities per product and movement type.
func (s *Service) movementTotals(ctx context.Context, f bson.M) (map[bson.ObjectID]map[string]int64, error) {
	type row struct {
		ID struct {
			P bson.ObjectID `bson:"p"`
			T string        `bson:"t"`
		} `bson:"_id"`
		Qty int64 `bson:"qty"`
	}
	cur, err := s.repo.Ledger.C.Aggregate(ctx, bson.A{bson.M{"$match": f},
		bson.M{"$group": bson.M{"_id": bson.M{"p": "$product_id", "t": "$type"}, "qty": bson.M{"$sum": "$qty"}}}})
	if err != nil {
		return nil, err
	}
	var rows []row
	if err := cur.All(ctx, &rows); err != nil {
		return nil, err
	}
	out := map[bson.ObjectID]map[string]int64{}
	for _, r := range rows {
		if out[r.ID.P] == nil {
			out[r.ID.P] = map[string]int64{}
		}
		out[r.ID.P][r.ID.T] = r.Qty
	}
	return out, nil
}

func keys(m map[bson.ObjectID]map[string]int64) []bson.ObjectID {
	out := make([]bson.ObjectID, 0, len(m))
	for k := range m {
		out = append(out, k)
	}
	return out
}

func sold(t map[string]int64) int64 {
	return -(t[models.MoveSale] + t[models.MoveVoid] + t[models.MoveReturn])
}

const fastMoversLimit = 50

func (s *Service) fastMoversReport(ctx context.Context, q report.Query) (export.Table, error) {
	f, from, to, t, err := s.reportScope(ctx, "Fast movers", "branch_id", q, true)
	if err != nil {
		return t, err
	}
	stockFilter := bson.M{}
	if b, ok := f["branch_id"]; ok {
		stockFilter["branch_id"] = b
	}
	f["at"] = bson.M{"$gte": from, "$lt": to}
	f["type"] = bson.M{"$in": bson.A{models.MoveSale, models.MoveVoid, models.MoveReturn}}
	totals, err := s.movementTotals(ctx, f)
	if err != nil {
		return t, err
	}
	ids := keys(totals)
	slices.SortFunc(ids, func(a, b bson.ObjectID) int { return cmp.Compare(sold(totals[b]), sold(totals[a])) })
	if len(ids) > fastMoversLimit {
		ids = ids[:fastMoversLimit]
	}
	products, err := s.productsByID(ctx, ids)
	if err != nil {
		return t, err
	}
	stockFilter["product_id"] = bson.M{"$in": ids}
	stock, err := s.repo.Stock.All(ctx, stockFilter, nil)
	if err != nil {
		return t, err
	}
	onHand := map[bson.ObjectID]int64{}
	for _, st := range stock {
		onHand[st.ProductID] += st.Qty
	}
	days := to.Sub(from).Hours() / 24
	t.Columns = []export.Column{{Header: "#"}, {Header: "SKU", Width: 2}, {Header: "Product", Width: 4}, {Header: "Qty sold", Right: true, Width: 2},
		{Header: "Per day", Right: true, Width: 2}, {Header: "On hand", Right: true, Width: 2}}
	for i, id := range ids {
		n := sold(totals[id])
		if n <= 0 {
			break
		}
		p := products[id]
		t.Rows = append(t.Rows, []string{fmt.Sprint(i + 1), p.SKU, p.Name, qty(n), qty(n / int64(days)), qty(onHand[id])})
	}
	t.Notes = []string{fmt.Sprintf("Top %d stock-tracked products by quantity sold, net of voids and returns.", fastMoversLimit)}
	return t, nil
}

func (s *Service) movementsReport(ctx context.Context, q report.Query) (export.Table, error) {
	f, from, to, t, err := s.reportScope(ctx, "Stock movement summary", "branch_id", q, true)
	if err != nil {
		return t, err
	}
	f["at"] = bson.M{"$gte": from, "$lt": to}
	totals, err := s.movementTotals(ctx, f)
	if err != nil {
		return t, err
	}
	ids := keys(totals)
	products, err := s.productsByID(ctx, ids)
	if err != nil {
		return t, err
	}
	slices.SortFunc(ids, func(a, b bson.ObjectID) int { return cmp.Compare(products[a].Name, products[b].Name) })
	t.Columns = []export.Column{{Header: "SKU", Width: 2}, {Header: "Product", Width: 4}, {Header: "Received", Right: true, Width: 2},
		{Header: "Transfers in", Right: true, Width: 2}, {Header: "Sold", Right: true, Width: 2}, {Header: "Transfers out", Right: true, Width: 2},
		{Header: "Adjusted", Right: true, Width: 2}, {Header: "Counted", Right: true, Width: 2}, {Header: "Net change", Right: true, Width: 2}}
	for _, id := range ids {
		m := totals[id]
		var net int64
		for _, v := range m {
			net += v
		}
		p := products[id]
		t.Rows = append(t.Rows, []string{p.SKU, p.Name, qty(m[models.MoveStockIn] + m[models.MoveOpening] + m[models.MoveSupplierReturn]), qty(m[models.MoveTransferIn]),
			qty(sold(m)), qty(-m[models.MoveTransferOut]), qty(m[models.MoveAdjustment]), qty(m[models.MoveCount]), qty(net)})
	}
	t.Notes = []string{"Received includes opening stock, less returns to suppliers. Sold is net of voids and returns. Adjusted and counted are signed."}
	return t, nil
}

func (s *Service) stockInBySupplierReport(ctx context.Context, q report.Query) (export.Table, error) {
	f, from, to, t, err := s.reportScope(ctx, "Stock in by supplier", "branch_id", q, true)
	if err != nil {
		return t, err
	}
	f["created_at"] = bson.M{"$gte": from, "$lt": to}
	type row struct {
		Name  string    `bson:"_id"`
		Count int64     `bson:"count"`
		Lines int64     `bson:"lines"`
		Total int64     `bson:"total"`
		Last  time.Time `bson:"last"`
	}
	cur, err := s.repo.StockIns.C.Aggregate(ctx, bson.A{bson.M{"$match": f},
		bson.M{"$group": bson.M{"_id": "$supplier_name", "count": bson.M{"$sum": 1}, "lines": bson.M{"$sum": bson.M{"$size": "$lines"}},
			"total": bson.M{"$sum": "$total"}, "last": bson.M{"$max": "$created_at"}}}, bson.M{"$sort": bson.M{"total": -1}}})
	if err != nil {
		return t, err
	}
	var rows []row
	if err := cur.All(ctx, &rows); err != nil {
		return t, err
	}
	t.Columns = []export.Column{{Header: "Supplier", Width: 4}, {Header: "Deliveries", Right: true}, {Header: "Lines", Right: true},
		{Header: "Value", Right: true, Width: 2}, {Header: "Last delivery", Width: 2}}
	var all int64
	for _, r := range rows {
		name := r.Name
		if name == "" {
			name = "No supplier"
		}
		all += r.Total
		t.Rows = append(t.Rows, []string{name, fmt.Sprint(r.Count), fmt.Sprint(r.Lines), money(r.Total), t.Time(r.Last)})
	}
	if len(rows) > 1 {
		t.Rows = append(t.Rows, []string{"Total", "", "", money(all), ""})
		t.Totals = 1
	}
	return t, nil
}

func (s *Service) supplierCostsReport(ctx context.Context, q report.Query) (export.Table, error) {
	f, _, _, t, err := s.reportScope(ctx, "Supplier last cost", "branch_id", q, false)
	if err != nil {
		return t, err
	}
	type row struct {
		ID struct {
			P bson.ObjectID `bson:"p"`
			S string        `bson:"s"`
		} `bson:"_id"`
		SKU  string    `bson:"sku"`
		Name string    `bson:"name"`
		Unit string    `bson:"unit"`
		Cost int64     `bson:"cost"`
		At   time.Time `bson:"at"`
		No   string    `bson:"no"`
	}
	cur, err := s.repo.StockIns.C.Aggregate(ctx, bson.A{bson.M{"$match": f}, bson.M{"$sort": bson.M{"created_at": -1}}, bson.M{"$unwind": "$lines"},
		bson.M{"$group": bson.M{"_id": bson.M{"p": "$lines.product_id", "s": "$supplier_name"}, "sku": bson.M{"$first": "$lines.sku"},
			"name": bson.M{"$first": "$lines.name"}, "unit": bson.M{"$first": "$lines.unit"}, "cost": bson.M{"$first": "$lines.unit_cost"},
			"at": bson.M{"$first": "$created_at"}, "no": bson.M{"$first": "$number"}}},
		bson.M{"$sort": bson.D{{Key: "name", Value: 1}, {Key: "at", Value: -1}}}})
	if err != nil {
		return t, err
	}
	var rows []row
	if err := cur.All(ctx, &rows); err != nil {
		return t, err
	}
	t.Columns = []export.Column{{Header: "SKU", Width: 2}, {Header: "Product", Width: 4}, {Header: "Supplier", Width: 3}, {Header: "Last cost", Right: true, Width: 2},
		{Header: "Received", Width: 2}, {Header: "Stock in", Width: 2}}
	for _, r := range rows {
		sup := r.ID.S
		if sup == "" {
			sup = "No supplier"
		}
		t.Rows = append(t.Rows, []string{r.SKU, r.Name, sup, money(r.Cost) + " / " + r.Unit, t.Time(r.At), r.No})
	}
	t.Notes = []string{"The latest unit cost each supplier delivered each product at, from stock in."}
	return t, nil
}
