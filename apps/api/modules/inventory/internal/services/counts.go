package services

import (
	"cmp"
	"context"
	"fmt"
	"slices"
	"strings"
	"time"

	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"

	"pos/api/internal/database"
	"pos/api/internal/utils/apperror"
	"pos/api/internal/utils/export"
	"pos/api/internal/utils/pagination"
	"pos/api/internal/utils/units"
	catc "pos/api/modules/catalog/contract"
	"pos/api/modules/inventory/internal/dto"
	"pos/api/modules/inventory/internal/models"
)

// CountSummary is a count without its lines, for lists.
type CountSummary struct {
	ID         bson.ObjectID  `bson:"_id" json:"id"`
	Number     string         `bson:"number" json:"number"`
	Scope      string         `bson:"scope" json:"scope"`
	Location   string         `bson:"location" json:"location"`
	Status     string         `bson:"status" json:"status"`
	Lines      int            `bson:"line_count" json:"line_count"`
	Counted    int            `bson:"counted_count" json:"counted_count"`
	CreatedBy  string         `bson:"created_by" json:"created_by"`
	CreatedAt  time.Time      `bson:"created_at" json:"created_at"`
	PostedAt   *time.Time     `bson:"posted_at,omitempty" json:"posted_at,omitempty"`
	CategoryID *bson.ObjectID `bson:"category_id" json:"category_id"`
}

func (s *Service) Counts(ctx context.Context, p pagination.Params, status string) (pagination.List[CountSummary], error) {
	f := database.Search(p.Q, "number", "note")
	f["branch_id"] = branchOf(ctx)
	if status != "" {
		f["status"] = status
	}
	total, err := s.repo.Counts.C.CountDocuments(ctx, f)
	if err != nil {
		return pagination.List[CountSummary]{}, err
	}
	cur, err := s.repo.Counts.C.Aggregate(ctx, mongo.Pipeline{
		{{Key: "$match", Value: f}},
		{{Key: "$sort", Value: newestFirst}},
		{{Key: "$skip", Value: p.Skip()}},
		{{Key: "$limit", Value: p.Limit}},
		{{Key: "$project", Value: bson.M{"number": 1, "scope": 1, "location": 1, "status": 1, "created_by": 1, "created_at": 1,
			"posted_at": 1, "category_id": 1, "line_count": bson.M{"$size": "$lines"},
			"counted_count": bson.M{"$size": bson.M{"$filter": bson.M{"input": "$lines", "cond": bson.M{"$ne": bson.A{"$$this.counted", nil}}}}}}}},
	})
	if err != nil {
		return pagination.List[CountSummary]{}, err
	}
	items := []CountSummary{}
	err = cur.All(ctx, &items)
	return pagination.NewList(items, p, total), err
}

func (s *Service) Count(ctx context.Context, id bson.ObjectID) (models.Count, error) {
	v, err := s.repo.Counts.Get(ctx, bson.M{"_id": id, "branch_id": branchOf(ctx)})
	if database.IsNotFound(err) {
		return v, apperror.NotFound("Stock count")
	}
	return v, err
}

// CreateCount snapshots on-hand quantities for the products in scope. One count can be open per branch.
func (s *Service) CreateCount(ctx context.Context, in dto.CountCreate) (models.Count, error) {
	branch := branchOf(ctx)
	var products []catc.Product
	var err error
	switch in.Scope {
	case "location":
		var st []models.Stock
		st, err = s.repo.Stock.All(ctx, bson.M{"branch_id": branch, "location": strings.TrimSpace(in.Location)}, nil)
		if err == nil {
			ids := make([]string, len(st))
			for i, x := range st {
				ids[i] = x.ProductID.Hex()
			}
			products, err = s.catalog.Find(ctx, catc.Query{IDs: ids, TrackedOnly: true, ActiveOnly: true}, 0)
		}
	default:
		q := catc.Query{TrackedOnly: true, ActiveOnly: true}
		if in.Scope == "category" {
			q.CategoryID = in.CategoryID
		}
		products, err = s.catalog.Find(ctx, q, maxRows)
	}
	if err != nil {
		return models.Count{}, err
	}
	if len(products) == 0 {
		return models.Count{}, apperror.Field("scope", "No products match this count.")
	}
	stock, err := s.repo.StockFor(ctx, branch, oids(products))
	if err != nil {
		return models.Count{}, err
	}
	uid, uname := who(ctx)
	c := models.Count{ID: bson.NewObjectID(), BranchID: branch, Scope: in.Scope, Location: strings.TrimSpace(in.Location),
		Note: strings.TrimSpace(in.Note), Status: models.StatusOpen, CreatedByID: uid, CreatedBy: uname, CreatedAt: now()}
	if in.Scope == "category" {
		cid, _ := bson.ObjectIDFromHex(in.CategoryID)
		c.CategoryID = &cid
	}
	for _, p := range products {
		id, _ := bson.ObjectIDFromHex(p.ID)
		st := stock[id]
		c.Lines = append(c.Lines, models.CountLine{ProductID: id, SKU: p.SKU, Name: p.Name, Unit: p.Unit, Location: st.Location, Expected: st.Qty})
	}
	// Count sheets follow the shelves: by location, then name. Products without a location go last.
	slices.SortStableFunc(c.Lines, func(a, b models.CountLine) int {
		if (a.Location == "") != (b.Location == "") {
			if a.Location == "" {
				return 1
			}
			return -1
		}
		return cmp.Or(cmp.Compare(a.Location, b.Location), cmp.Compare(a.Name, b.Name))
	})
	err = s.db.Tx(ctx, func(ctx context.Context) error {
		no, err := s.nextNumber(ctx, "CNT", branch)
		if err != nil {
			return err
		}
		c.Number = no
		if err := s.repo.Counts.Insert(ctx, c); err != nil {
			return err
		}
		return s.audit.Record(ctx, "inventory.count.create", "count", c.ID.Hex(), nil, map[string]any{"number": no, "scope": c.Scope, "lines": len(c.Lines)})
	})
	if database.IsDuplicate(err) {
		return c, apperror.Conflict("COUNT_OPEN", "This branch already has an open stock count. Post or cancel it first.")
	}
	return c, err
}

// SaveCounts records counted quantities line by line, so several people can enter counts at once.
func (s *Service) SaveCounts(ctx context.Context, id bson.ObjectID, in dto.CountEntries) (map[string]int, error) {
	c, err := s.Count(ctx, id)
	if err != nil {
		return nil, err
	}
	if c.Status != models.StatusOpen {
		return nil, apperror.Conflict("COUNT_CLOSED", "This count is already "+c.Status+".")
	}
	unit := map[bson.ObjectID]string{}
	for _, l := range c.Lines {
		unit[l.ProductID] = l.Unit
	}
	writes := make([]mongo.WriteModel, 0, len(in.Lines))
	for i, e := range in.Lines {
		pid, _ := bson.ObjectIDFromHex(e.ProductID)
		u, ok := unit[pid]
		if !ok {
			return nil, apperror.Field(fmt.Sprintf("lines[%d].product_id", i), "This product isn't part of the count.")
		}
		if e.Counted != nil && *e.Counted%units.QtyScale != 0 && !slices.Contains([]string{"kg", "g", "l", "ml", "m"}, u) {
			return nil, apperror.Field(fmt.Sprintf("lines[%d].counted", i), "Counted in whole units.")
		}
		writes = append(writes, mongo.NewUpdateOneModel().
			SetFilter(bson.M{"_id": id, "status": models.StatusOpen}).
			SetUpdate(bson.M{"$set": bson.M{"lines.$[l].counted": e.Counted}}).
			SetArrayFilters([]any{bson.M{"l.product_id": pid}}))
	}
	if _, err := s.repo.Counts.C.BulkWrite(ctx, writes, options.BulkWrite().SetOrdered(true)); err != nil {
		return nil, err
	}
	return map[string]int{"saved": len(writes)}, nil
}

// PostCount applies the variance (counted - expected) of every counted line to stock.
// Lines not counted are left unchanged.
func (s *Service) PostCount(ctx context.Context, id bson.ObjectID) (models.Count, error) {
	c, err := s.Count(ctx, id)
	if err != nil {
		return c, err
	}
	if c.Status != models.StatusOpen {
		return c, apperror.Conflict("COUNT_CLOSED", "This count is already "+c.Status+".")
	}
	uid, uname := who(ctx)
	err = s.db.Tx(ctx, func(ctx context.Context) error {
		ids := make([]bson.ObjectID, len(c.Lines))
		for i, l := range c.Lines {
			ids[i] = l.ProductID
		}
		stock, err := s.repo.StockFor(ctx, c.BranchID, ids)
		if err != nil {
			return err
		}
		var moves []move
		var idx []int
		for i, l := range c.Lines {
			c.Lines[i].UnitCost = stock[l.ProductID].AvgCost
			if l.Counted != nil && *l.Counted != l.Expected {
				moves = append(moves, move{ProductID: l.ProductID, Qty: *l.Counted - l.Expected})
				idx = append(idx, i)
			}
		}
		costs, err := s.post(ctx, c.BranchID, ref{Type: models.MoveCount, ID: c.ID.Hex(), No: c.Number}, moves)
		if err != nil {
			return err
		}
		for j, i := range idx {
			c.Lines[i].UnitCost = costs[j]
		}
		t := now()
		c.Status, c.PostedByID, c.PostedBy, c.PostedAt = models.StatusPosted, uid, uname, &t
		res, err := s.repo.Counts.C.ReplaceOne(ctx, bson.M{"_id": c.ID, "status": models.StatusOpen}, c)
		if err != nil {
			return err
		}
		if res.MatchedCount == 0 {
			return apperror.Conflict("COUNT_CLOSED", "This count was already posted or cancelled.")
		}
		return s.audit.Record(ctx, "inventory.count.post", "count", c.ID.Hex(), nil, map[string]any{"number": c.Number, "adjusted_lines": len(moves)})
	})
	return c, err
}

func (s *Service) CancelCount(ctx context.Context, id bson.ObjectID) error {
	c, err := s.Count(ctx, id)
	if err != nil {
		return err
	}
	return s.db.Tx(ctx, func(ctx context.Context) error {
		res, err := s.repo.Counts.C.UpdateOne(ctx, bson.M{"_id": c.ID, "status": models.StatusOpen}, bson.M{"$set": bson.M{"status": models.StatusCancelled}})
		if err != nil {
			return err
		}
		if res.MatchedCount == 0 {
			return apperror.Conflict("COUNT_CLOSED", "This count is already "+c.Status+".")
		}
		return s.audit.Record(ctx, "inventory.count.cancel", "count", c.ID.Hex(), nil, map[string]string{"number": c.Number})
	})
}

// CountSheet is the printable sheet staff fill in on the floor. It hides expected quantities.
func (s *Service) CountSheet(ctx context.Context, id bson.ObjectID) (export.Table, error) {
	c, err := s.Count(ctx, id)
	if err != nil {
		return export.Table{}, err
	}
	t, err := s.docTable(ctx, "Count sheet "+c.Number, c.BranchID)
	if err != nil {
		return t, err
	}
	t.Filters = []string{"Scope: " + s.scopeLabel(ctx, c), "Started: " + t.Time(c.CreatedAt) + " by " + c.CreatedBy}
	t.Columns = []export.Column{{Header: "#"}, {Header: "Location", Width: 2}, {Header: "SKU", Width: 2}, {Header: "Product", Width: 4},
		{Header: "Unit"}, {Header: "Counted", Width: 2}}
	t.RowHeight = 9
	for i, l := range c.Lines {
		t.Rows = append(t.Rows, []string{itoa(i + 1), l.Location, l.SKU, l.Name, l.Unit, ""})
	}
	t.Signatures = []string{"Counted by", "Checked by"}
	return t, nil
}

// VarianceTable lists counted lines with their variance. Costs are final once posted, current averages before.
func (s *Service) VarianceTable(ctx context.Context, id bson.ObjectID) (export.Table, error) {
	c, err := s.Count(ctx, id)
	if err != nil {
		return export.Table{}, err
	}
	if c.Status == models.StatusOpen {
		ids := make([]bson.ObjectID, len(c.Lines))
		for i, l := range c.Lines {
			ids[i] = l.ProductID
		}
		stock, err := s.repo.StockFor(ctx, c.BranchID, ids)
		if err != nil {
			return export.Table{}, err
		}
		for i, l := range c.Lines {
			c.Lines[i].UnitCost = stock[l.ProductID].AvgCost
		}
	}
	t, err := s.docTable(ctx, "Variance report "+c.Number, c.BranchID)
	if err != nil {
		return t, err
	}
	status := "Open (not posted yet; values use current average costs)"
	if c.PostedAt != nil {
		status = "Posted " + t.Time(*c.PostedAt) + " by " + c.PostedBy
	} else if c.Status == models.StatusCancelled {
		status = "Cancelled"
	}
	t.Filters = []string{"Scope: " + s.scopeLabel(ctx, c), "Status: " + status}
	t.Columns = []export.Column{{Header: "SKU", Width: 2}, {Header: "Product", Width: 4}, {Header: "Unit"},
		{Header: "Expected", Right: true, Width: 2}, {Header: "Counted", Right: true, Width: 2}, {Header: "Variance", Right: true, Width: 2},
		{Header: "Unit cost", Right: true, Width: 2}, {Header: "Value", Right: true, Width: 2}}
	var total int64
	uncounted := 0
	for _, l := range c.Lines {
		if l.Counted == nil {
			uncounted++
			continue
		}
		v := *l.Counted - l.Expected
		val := units.Value(v, l.UnitCost)
		total += val
		diff := units.FormatQty(v)
		if v > 0 {
			diff = "+" + diff
		}
		t.Rows = append(t.Rows, []string{l.SKU, l.Name, l.Unit, units.FormatQty(l.Expected), units.FormatQty(*l.Counted), diff,
			units.FormatMoney(l.UnitCost), units.FormatMoney(val)})
	}
	t.Notes = []string{"Net variance value: " + units.FormatMoney(total)}
	if uncounted > 0 {
		t.Notes = append(t.Notes, fmt.Sprintf("%d products not counted (left unchanged)", uncounted))
	}
	t.Signatures = []string{"Counted by", "Reviewed by"}
	return t, s.audit.Record(ctx, "inventory.count.variance_export", "count", c.ID.Hex(), nil, map[string]int{"rows": len(t.Rows)})
}

func (s *Service) scopeLabel(ctx context.Context, c models.Count) string {
	switch c.Scope {
	case "location":
		return "Location " + c.Location
	case "category":
		if c.CategoryID != nil {
			names, _ := s.catalog.CategoryNames(ctx)
			return "Category " + names[c.CategoryID.Hex()]
		}
	}
	return "All products"
}
