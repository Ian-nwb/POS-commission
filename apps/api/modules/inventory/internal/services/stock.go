package services

import (
	"context"
	"fmt"
	"io"
	"strings"

	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"

	"pos/api/internal/utils/apperror"
	"pos/api/internal/utils/csvin"
	"pos/api/internal/utils/export"
	"pos/api/internal/utils/pagination"
	"pos/api/internal/utils/units"
	catc "pos/api/modules/catalog/contract"
	"pos/api/modules/inventory/internal/dto"
	"pos/api/modules/inventory/internal/models"
)

// StockQuery filters the stock list. Filter is "" (every tracked product), "low" or "negative".
type StockQuery struct {
	CategoryID string
	Filter     string
}

const maxRows = 20000

func stockRow(p catc.Product, st models.Stock) dto.StockRow {
	return dto.StockRow{ProductID: p.ID, SKU: p.SKU, Name: p.Name, Unit: p.Unit, CategoryID: p.CategoryID,
		Qty: st.Qty, AvgCost: st.AvgCost, Value: units.Value(st.Qty, st.AvgCost), ReorderPoint: st.ReorderPoint,
		ReorderQty: st.ReorderQty, Location: st.Location, Low: st.ReorderPoint > 0 && st.Qty <= st.ReorderPoint}
}

func oids(ps []catc.Product) []bson.ObjectID {
	out := make([]bson.ObjectID, len(ps))
	for i, p := range ps {
		out[i], _ = bson.ObjectIDFromHex(p.ID)
	}
	return out
}

func (s *Service) join(ctx context.Context, branch bson.ObjectID, ps []catc.Product) ([]dto.StockRow, error) {
	st, err := s.repo.StockFor(ctx, branch, oids(ps))
	if err != nil {
		return nil, err
	}
	rows := make([]dto.StockRow, len(ps))
	for i, p := range ps {
		id, _ := bson.ObjectIDFromHex(p.ID)
		rows[i] = stockRow(p, st[id])
	}
	return rows, nil
}

// stockFilter builds the inventory-side filter for the low/negative views, narrowed to catalog matches.
func (s *Service) stockFilter(ctx context.Context, branch bson.ObjectID, q string, sq StockQuery) (bson.M, error) {
	f := bson.M{"branch_id": branch}
	switch sq.Filter {
	case "low":
		f["reorder_point"] = bson.M{"$gt": 0}
		f["$expr"] = bson.M{"$lte": bson.A{"$qty", "$reorder_point"}}
	case "negative":
		f["qty"] = bson.M{"$lt": 0}
	default:
		return nil, apperror.Field("filter", "Must be low or negative.")
	}
	if q != "" || sq.CategoryID != "" {
		ps, err := s.catalog.Find(ctx, catc.Query{Q: q, CategoryID: sq.CategoryID, TrackedOnly: true}, maxRows)
		if err != nil {
			return nil, err
		}
		f["product_id"] = bson.M{"$in": oids(ps)}
	}
	return f, nil
}

// stockByFilter returns low/negative rows joined with catalog details, in stock-quantity order.
func (s *Service) stockByFilter(ctx context.Context, f bson.M, skip, limit int64) ([]dto.StockRow, int64, error) {
	total, err := s.repo.Stock.C.CountDocuments(ctx, f)
	if err != nil {
		return nil, 0, err
	}
	opts := options.Find().SetSort(bson.D{{Key: "qty", Value: 1}, {Key: "_id", Value: 1}}).SetSkip(skip)
	if limit > 0 {
		opts.SetLimit(limit)
	}
	cur, err := s.repo.Stock.C.Find(ctx, f, opts)
	if err != nil {
		return nil, 0, err
	}
	var st []models.Stock
	if err := cur.All(ctx, &st); err != nil {
		return nil, 0, err
	}
	ids := make([]string, len(st))
	for i, x := range st {
		ids[i] = x.ProductID.Hex()
	}
	ps, err := s.catalog.Products(ctx, ids)
	if err != nil {
		return nil, 0, err
	}
	byID := map[string]catc.Product{}
	for _, p := range ps {
		byID[p.ID] = p
	}
	rows := []dto.StockRow{}
	for _, x := range st {
		if p, ok := byID[x.ProductID.Hex()]; ok {
			rows = append(rows, stockRow(p, x))
		}
	}
	return rows, total, nil
}

func (s *Service) Stock(ctx context.Context, p pagination.Params, sq StockQuery) (pagination.List[dto.StockRow], error) {
	branch := branchOf(ctx)
	if sq.Filter == "" {
		ps, total, err := s.catalog.Page(ctx, catc.Query{Q: p.Q, CategoryID: sq.CategoryID, TrackedOnly: true, ActiveOnly: true}, p.Page, p.Limit)
		if err != nil {
			return pagination.List[dto.StockRow]{}, err
		}
		rows, err := s.join(ctx, branch, ps)
		return pagination.NewList(rows, p, total), err
	}
	f, err := s.stockFilter(ctx, branch, p.Q, sq)
	if err != nil {
		return pagination.List[dto.StockRow]{}, err
	}
	rows, total, err := s.stockByFilter(ctx, f, p.Skip(), int64(p.Limit))
	return pagination.NewList(rows, p, total), err
}

func (s *Service) StockItem(ctx context.Context, productID string) (dto.StockRow, error) {
	ps, err := s.catalog.Products(ctx, []string{productID})
	if err != nil {
		return dto.StockRow{}, err
	}
	if len(ps) == 0 {
		return dto.StockRow{}, apperror.NotFound("Product")
	}
	rows, err := s.join(ctx, branchOf(ctx), ps)
	return rows[0], err
}

func (s *Service) UpdateStockSettings(ctx context.Context, productID string, in dto.StockSettings) (dto.StockRow, error) {
	if _, err := s.products(ctx, "product", []string{productID}, nil); err != nil {
		return dto.StockRow{}, apperror.NotFound("Product")
	}
	branch := branchOf(ctx)
	pid, _ := bson.ObjectIDFromHex(productID)
	filter := bson.M{"branch_id": branch, "product_id": pid}
	before, _ := s.repo.Stock.Get(ctx, filter)
	err := s.db.Tx(ctx, func(ctx context.Context) error {
		if _, err := s.repo.Stock.C.UpdateOne(ctx, filter, bson.M{
			"$set":         bson.M{"reorder_point": in.ReorderPoint, "reorder_qty": in.ReorderQty, "location": strings.TrimSpace(in.Location), "updated_at": now()},
			"$setOnInsert": bson.M{"_id": bson.NewObjectID(), "qty": 0, "avg_cost": 0, "last_sold_at": nil},
		}, options.UpdateOne().SetUpsert(true)); err != nil {
			return err
		}
		return s.audit.Record(ctx, "inventory.stock.settings", "stock", branch.Hex()+":"+productID, before, in)
	})
	if err != nil {
		return dto.StockRow{}, err
	}
	return s.StockItem(ctx, productID)
}

// ---- Stock card (ledger) ----

func (s *Service) Ledger(ctx context.Context, productID string, p pagination.Params) (pagination.List[models.Movement], error) {
	pid, err := bson.ObjectIDFromHex(productID)
	if err != nil {
		return pagination.List[models.Movement]{}, apperror.NotFound("Product")
	}
	items, total, err := s.repo.Ledger.Page(ctx, bson.M{"branch_id": branchOf(ctx), "product_id": pid}, pagination.Params{Page: p.Page, Limit: p.Limit},
		nil, bson.D{{Key: "at", Value: -1}, {Key: "_id", Value: -1}})
	return pagination.NewList(items, p, total), err
}

var moveLabels = map[string]string{models.MoveOpening: "Opening stock", models.MoveStockIn: "Stock in",
	models.MoveAdjustment: "Adjustment", models.MoveCount: "Stock count", models.MoveSupplierReturn: "Supplier return"}

func (s *Service) LedgerTable(ctx context.Context, productID string) (export.Table, error) {
	item, err := s.StockItem(ctx, productID)
	if err != nil {
		return export.Table{}, err
	}
	branch := branchOf(ctx)
	pid, _ := bson.ObjectIDFromHex(productID)
	moves, err := s.repo.Ledger.All(ctx, bson.M{"branch_id": branch, "product_id": pid}, bson.D{{Key: "at", Value: 1}, {Key: "_id", Value: 1}})
	if err != nil {
		return export.Table{}, err
	}
	t, err := s.docTable(ctx, "Stock card", branch)
	if err != nil {
		return t, err
	}
	t.Filters = []string{fmt.Sprintf("Product: %s (%s), unit %s", item.Name, item.SKU, item.Unit),
		fmt.Sprintf("On hand: %s · Average cost: %s", units.FormatQty(item.Qty), units.FormatMoney(item.AvgCost))}
	t.Columns = []export.Column{{Header: "Date", Width: 3}, {Header: "Type", Width: 2}, {Header: "Reference", Width: 2},
		{Header: "In", Right: true, Width: 2}, {Header: "Out", Right: true, Width: 2}, {Header: "Balance", Right: true, Width: 2},
		{Header: "Unit cost", Right: true, Width: 2}, {Header: "By", Width: 2}}
	for _, m := range moves {
		in, out := "", ""
		if m.Qty > 0 {
			in = units.FormatQty(m.Qty)
		} else {
			out = units.FormatQty(-m.Qty)
		}
		t.Rows = append(t.Rows, []string{t.Time(m.At), moveLabels[m.Type], m.RefNo, in, out, units.FormatQty(m.QtyAfter), units.FormatMoney(m.UnitCost), m.UserName})
	}
	return t, s.audit.Record(ctx, "inventory.stock_card.export", "stock", branch.Hex()+":"+productID, nil, map[string]int{"rows": len(t.Rows)})
}

// ---- Stock list export ----

func (s *Service) StockTable(ctx context.Context, q string, sq StockQuery) (export.Table, error) {
	branch := branchOf(ctx)
	var rows []dto.StockRow
	if sq.Filter == "" {
		ps, err := s.catalog.Find(ctx, catc.Query{Q: q, CategoryID: sq.CategoryID, TrackedOnly: true, ActiveOnly: true}, maxRows)
		if err != nil {
			return export.Table{}, err
		}
		if rows, err = s.join(ctx, branch, ps); err != nil {
			return export.Table{}, err
		}
	} else {
		f, err := s.stockFilter(ctx, branch, q, sq)
		if err != nil {
			return export.Table{}, err
		}
		if rows, _, err = s.stockByFilter(ctx, f, 0, maxRows); err != nil {
			return export.Table{}, err
		}
	}
	title := map[string]string{"": "Stock levels", "low": "Low stock", "negative": "Negative stock"}[sq.Filter]
	t, err := s.docTable(ctx, title, branch)
	if err != nil {
		return t, err
	}
	if q != "" {
		t.Filters = append(t.Filters, "Search: "+q)
	}
	t.Columns = []export.Column{{Header: "SKU", Width: 2}, {Header: "Product", Width: 4}, {Header: "Unit"}, {Header: "Location", Width: 2},
		{Header: "On hand", Right: true, Width: 2}, {Header: "Avg cost", Right: true, Width: 2}, {Header: "Value", Right: true, Width: 2},
		{Header: "Reorder at", Right: true, Width: 2}}
	var value int64
	for _, r := range rows {
		value += r.Value
		t.Rows = append(t.Rows, []string{r.SKU, r.Name, r.Unit, r.Location, units.FormatQty(r.Qty), units.FormatMoney(r.AvgCost),
			units.FormatMoney(r.Value), units.FormatQty(r.ReorderPoint)})
	}
	t.Notes = []string{"Total value: " + units.FormatMoney(value)}
	return t, s.audit.Record(ctx, "inventory.stock.export", "stock", branch.Hex(), nil, map[string]int{"rows": len(t.Rows)})
}

// ---- Reorder list ----

func (s *Service) Reorder(ctx context.Context) ([]dto.ReorderRow, error) {
	branch := branchOf(ctx)
	f, _ := s.stockFilter(ctx, branch, "", StockQuery{Filter: "low"})
	low, _, err := s.stockByFilter(ctx, f, 0, maxRows)
	if err != nil {
		return nil, err
	}
	ids := make([]bson.ObjectID, len(low))
	for i, r := range low {
		ids[i], _ = bson.ObjectIDFromHex(r.ProductID)
	}
	last, err := s.lastCosts(ctx, branch, ids)
	if err != nil {
		return nil, err
	}
	out := make([]dto.ReorderRow, len(low))
	for i, r := range low {
		row := dto.ReorderRow{StockRow: r, Suggested: max(r.ReorderQty, r.ReorderPoint-r.Qty)}
		if c, ok := last[ids[i]]; ok {
			row.LastCost, row.LastSupplier, row.LastReceived = &c.UnitCost, c.SupplierName, &c.At
		}
		out[i] = row
	}
	return out, nil
}

func (s *Service) ReorderTable(ctx context.Context) (export.Table, error) {
	rows, err := s.Reorder(ctx)
	if err != nil {
		return export.Table{}, err
	}
	branch := branchOf(ctx)
	t, err := s.docTable(ctx, "Reorder list", branch)
	if err != nil {
		return t, err
	}
	t.Filters = []string{"Products at or below their reorder point. Order quantity is the reorder quantity, or enough to reach the reorder point."}
	t.Columns = []export.Column{{Header: "SKU", Width: 2}, {Header: "Product", Width: 4}, {Header: "Unit"}, {Header: "On hand", Right: true, Width: 2},
		{Header: "Reorder at", Right: true, Width: 2}, {Header: "Order qty", Right: true, Width: 2}, {Header: "Last cost", Right: true, Width: 2},
		{Header: "Last supplier", Width: 3}}
	for _, r := range rows {
		cost := ""
		if r.LastCost != nil {
			cost = units.FormatMoney(*r.LastCost)
		}
		t.Rows = append(t.Rows, []string{r.SKU, r.Name, r.Unit, units.FormatQty(r.Qty), units.FormatQty(r.ReorderPoint),
			units.FormatQty(r.Suggested), cost, r.LastSupplier})
	}
	t.Signatures = []string{"Prepared by", "Approved by"}
	return t, s.audit.Record(ctx, "inventory.reorder.export", "stock", branch.Hex(), nil, map[string]int{"rows": len(t.Rows)})
}

// costPipeline unwinds stock-in lines for the given products in a branch, newest first.
func costPipeline(branch bson.ObjectID, ids []bson.ObjectID) mongo.Pipeline {
	match := bson.M{"lines.product_id": bson.M{"$in": ids}}
	return mongo.Pipeline{
		{{Key: "$match", Value: bson.M{"branch_id": branch, "lines.product_id": bson.M{"$in": ids}}}},
		{{Key: "$unwind", Value: "$lines"}},
		{{Key: "$match", Value: match}},
		{{Key: "$sort", Value: bson.D{{Key: "created_at", Value: -1}, {Key: "_id", Value: -1}}}},
		{{Key: "$project", Value: bson.M{"product_id": "$lines.product_id", "number": 1, "supplier_name": 1,
			"qty": "$lines.qty", "unit_cost": "$lines.unit_cost", "at": "$created_at"}}},
	}
}

func (s *Service) lastCosts(ctx context.Context, branch bson.ObjectID, ids []bson.ObjectID) (map[bson.ObjectID]dto.CostRow, error) {
	p := append(costPipeline(branch, ids), bson.D{{Key: "$group", Value: bson.M{"_id": "$product_id", "row": bson.M{"$first": "$$ROOT"}}}})
	cur, err := s.repo.StockIns.C.Aggregate(ctx, p)
	if err != nil {
		return nil, err
	}
	var res []struct {
		ID  bson.ObjectID `bson:"_id"`
		Row dto.CostRow   `bson:"row"`
	}
	if err := cur.All(ctx, &res); err != nil {
		return nil, err
	}
	out := make(map[bson.ObjectID]dto.CostRow, len(res))
	for _, r := range res {
		out[r.ID] = r.Row
	}
	return out, nil
}

// Costs is the purchase cost history of one product in this branch (latest 50 stock-in lines).
func (s *Service) Costs(ctx context.Context, productID string) ([]dto.CostRow, error) {
	pid, err := bson.ObjectIDFromHex(productID)
	if err != nil {
		return nil, apperror.NotFound("Product")
	}
	cur, err := s.repo.StockIns.C.Aggregate(ctx, append(costPipeline(branchOf(ctx), []bson.ObjectID{pid}), bson.D{{Key: "$limit", Value: 50}}))
	if err != nil {
		return nil, err
	}
	out := []dto.CostRow{}
	err = cur.All(ctx, &out)
	return out, err
}

// ---- Opening stock import ----

// ImportOpening adds stock from a CSV (sku, qty, unit_cost, optional location) as opening balances.
// Nothing is posted if any row has an error.
func (s *Service) ImportOpening(ctx context.Context, r io.Reader) (dto.ImportResult, error) {
	res := dto.ImportResult{Errors: []dto.RowError{}}
	rows, err := csvin.Read(r, 5000, "sku", "qty", "unit_cost")
	if err != nil {
		return res, apperror.Field("file", err.Error())
	}
	skus := make([]string, len(rows))
	for i, row := range rows {
		skus[i] = row.Get("sku")
	}
	ps, err := s.catalog.ProductsBySKU(ctx, skus)
	if err != nil {
		return res, err
	}
	bySKU := map[string]catc.Product{}
	for _, p := range ps {
		bySKU[p.SKU] = p
	}
	fail := func(line int, format string, a ...any) {
		if len(res.Errors) < 100 {
			res.Errors = append(res.Errors, dto.RowError{Line: line, Message: fmt.Sprintf(format, a...)})
		}
	}
	var moves []move
	locations := map[bson.ObjectID]string{}
	for _, row := range rows {
		p, ok := bySKU[strings.ToUpper(row.Get("sku"))]
		qty, qerr := units.ParseQty(row.Get("qty"))
		cost, cerr := units.ParseMoney(row.Get("unit_cost"))
		switch {
		case !ok:
			fail(row.Line, "SKU %q doesn't exist in the catalog.", row.Get("sku"))
		case !p.Active || !p.TrackStock:
			fail(row.Line, "%s is archived or doesn't track stock.", p.SKU)
		case qerr != nil || qty <= 0:
			fail(row.Line, "Quantity %q must be a positive number.", row.Get("qty"))
		case !p.Fractional && qty%units.QtyScale != 0:
			fail(row.Line, "%s is counted in whole units.", p.SKU)
		case cerr != nil || cost < 0:
			fail(row.Line, "Unit cost %q is not a valid amount.", row.Get("unit_cost"))
		default:
			id, _ := bson.ObjectIDFromHex(p.ID)
			moves = append(moves, move{ProductID: id, Qty: qty, Cost: &cost})
			if loc := row.Get("location"); loc != "" {
				locations[id] = loc
			}
		}
	}
	if len(res.Errors) > 0 {
		return res, nil
	}
	branch := branchOf(ctx)
	err = s.db.Tx(ctx, func(ctx context.Context) error {
		no, err := s.nextNumber(ctx, "OS", branch)
		if err != nil {
			return err
		}
		if _, err := s.post(ctx, branch, ref{Type: models.MoveOpening, ID: bson.NewObjectID().Hex(), No: no, Note: "Opening stock import"}, moves); err != nil {
			return err
		}
		for id, loc := range locations {
			if _, err := s.repo.Stock.C.UpdateOne(ctx, bson.M{"branch_id": branch, "product_id": id}, bson.M{"$set": bson.M{"location": loc}}); err != nil {
				return err
			}
		}
		return s.audit.Record(ctx, "inventory.opening.import", "stock", no, nil, map[string]int{"lines": len(moves)})
	})
	res.Posted = len(moves)
	return res, err
}
