package services

import (
	"context"
	"strings"

	"go.mongodb.org/mongo-driver/v2/bson"

	"pos/api/internal/database"
	"pos/api/internal/utils/apperror"
	"pos/api/internal/utils/export"
	"pos/api/internal/utils/pagination"
	"pos/api/internal/utils/units"
	"pos/api/modules/inventory/internal/dto"
	"pos/api/modules/inventory/internal/models"
)

var newestFirst = bson.D{{Key: "created_at", Value: -1}, {Key: "_id", Value: -1}}

func (s *Service) StockIns(ctx context.Context, p pagination.Params) (pagination.List[models.StockIn], error) {
	f := database.Search(p.Q, "number", "reference", "supplier_name")
	f["branch_id"] = branchOf(ctx)
	items, total, err := s.repo.StockIns.Page(ctx, f, p, map[string]string{"created_at": "created_at", "total": "total", "number": "number"}, newestFirst)
	return pagination.NewList(items, p, total), err
}

func (s *Service) StockIn(ctx context.Context, id bson.ObjectID) (models.StockIn, error) {
	v, err := s.repo.StockIns.Get(ctx, bson.M{"_id": id, "branch_id": branchOf(ctx)})
	if database.IsNotFound(err) {
		return v, apperror.NotFound("Stock in")
	}
	return v, err
}

// CreateStockIn receives goods: stock goes up and the moving average cost is updated per line.
func (s *Service) CreateStockIn(ctx context.Context, in dto.StockIn) (models.StockIn, error) {
	ids, qtys := make([]string, len(in.Lines)), make([]int64, len(in.Lines))
	for i, l := range in.Lines {
		ids[i], qtys[i] = l.ProductID, l.Qty
	}
	products, err := s.products(ctx, "lines", ids, qtys)
	if err != nil {
		return models.StockIn{}, err
	}
	branch := branchOf(ctx)
	uid, uname := who(ctx)
	si := models.StockIn{ID: bson.NewObjectID(), BranchID: branch, Reference: strings.TrimSpace(in.Reference), Note: in.Note,
		CreatedByID: uid, CreatedBy: uname, CreatedAt: now()}
	if in.SupplierID != "" && in.PurchaseOrderID == "" {
		sup, err := s.activeSupplier(ctx, in.SupplierID)
		if err != nil {
			return si, err
		}
		si.SupplierID, si.SupplierName = &sup.ID, sup.Name
	}
	moves := make([]move, len(in.Lines))
	for i, l := range in.Lines {
		cost := l.UnitCost
		si.Lines = append(si.Lines, line(products[l.ProductID], l.Qty, cost))
		si.Total += units.Value(l.Qty, cost)
		moves[i] = move{ProductID: si.Lines[i].ProductID, Qty: l.Qty, Cost: &cost}
	}
	return si, s.db.Tx(ctx, func(ctx context.Context) error {
		no, err := s.nextNumber(ctx, "SI", branch)
		if err != nil {
			return err
		}
		si.Number = no
		if in.PurchaseOrderID != "" {
			if err := s.receiveOrder(ctx, &si, in.PurchaseOrderID); err != nil {
				return err
			}
		}
		if _, err := s.post(ctx, branch, ref{Type: models.MoveStockIn, ID: si.ID.Hex(), No: no, Note: si.SupplierName}, moves); err != nil {
			return err
		}
		if err := s.repo.StockIns.Insert(ctx, si); err != nil {
			return err
		}
		if err := s.bus.Publish(ctx, EventStockReceived, bson.M{"stock_in_id": si.ID.Hex(), "branch_id": branch.Hex()}); err != nil {
			return err
		}
		return s.audit.Record(ctx, "inventory.stock_in.create", "stock_in", si.ID.Hex(), nil, si)
	})
}

func (s *Service) StockInTable(ctx context.Context, id bson.ObjectID) (export.Table, error) {
	si, err := s.StockIn(ctx, id)
	if err != nil {
		return export.Table{}, err
	}
	t, err := s.docTable(ctx, "Stock in "+si.Number, si.BranchID)
	if err != nil {
		return t, err
	}
	supplier := si.SupplierName
	if supplier == "" {
		supplier = "None"
	}
	t.Filters = []string{"Supplier: " + supplier, "Reference: " + dash(si.Reference), "Received: " + t.Time(si.CreatedAt) + " by " + si.CreatedBy}
	if si.PurchaseOrderNo != "" {
		t.Filters = append(t.Filters, "Purchase order: "+si.PurchaseOrderNo)
	}
	if si.Note != "" {
		t.Filters = append(t.Filters, "Note: "+si.Note)
	}
	t.Columns = lineColumns("Unit cost", "Line total")
	for i, l := range si.Lines {
		t.Rows = append(t.Rows, lineRow(i, l, units.FormatQty(l.Qty), units.Value(l.Qty, l.UnitCost)))
	}
	t.Notes = []string{"Total: " + units.FormatMoney(si.Total)}
	t.Signatures = []string{"Delivered by", "Received by", "Checked by"}
	return t, nil
}

func lineColumns(costHeader, totalHeader string) []export.Column {
	return []export.Column{{Header: "#"}, {Header: "SKU", Width: 2}, {Header: "Product", Width: 5}, {Header: "Unit"},
		{Header: "Qty", Right: true, Width: 2}, {Header: costHeader, Right: true, Width: 2}, {Header: totalHeader, Right: true, Width: 2}}
}

func lineRow(i int, l models.Line, qty string, total int64) []string {
	return []string{itoa(i + 1), l.SKU, l.Name, l.Unit, qty, units.FormatMoney(l.UnitCost), units.FormatMoney(total)}
}

func dash(s string) string {
	if s == "" {
		return "–"
	}
	return s
}
