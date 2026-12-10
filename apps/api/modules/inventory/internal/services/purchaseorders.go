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

func (s *Service) PurchaseOrders(ctx context.Context, p pagination.Params, status string) (pagination.List[models.PurchaseOrder], error) {
	f := database.Search(p.Q, "number", "supplier_name", "note")
	f["branch_id"] = branchOf(ctx)
	if status != "" {
		f["status"] = status
	}
	items, total, err := s.repo.PurchaseOrders.Page(ctx, f, p, map[string]string{"created_at": "created_at", "total": "total", "number": "number"}, newestFirst)
	return pagination.NewList(items, p, total), err
}

func (s *Service) PurchaseOrder(ctx context.Context, id bson.ObjectID) (models.PurchaseOrder, error) {
	v, err := s.repo.PurchaseOrders.Get(ctx, bson.M{"_id": id, "branch_id": branchOf(ctx)})
	if database.IsNotFound(err) {
		return v, apperror.NotFound("Purchase order")
	}
	return v, err
}

// activeSupplier loads a supplier for a new document; field names the input for errors.
func (s *Service) activeSupplier(ctx context.Context, hex string) (models.Supplier, error) {
	id, _ := bson.ObjectIDFromHex(hex)
	sup, err := s.repo.Suppliers.ByID(ctx, id)
	if database.IsNotFound(err) || err == nil && !sup.Active {
		return sup, apperror.Field("supplier_id", "Choose an active supplier.")
	}
	return sup, err
}

// orderLines checks the products and builds the order's lines and total.
func (s *Service) orderLines(ctx context.Context, in dto.PurchaseOrder) ([]models.OrderLine, int64, error) {
	ids, qtys := make([]string, len(in.Lines)), make([]int64, len(in.Lines))
	for i, l := range in.Lines {
		ids[i], qtys[i] = l.ProductID, l.Qty
	}
	products, err := s.products(ctx, "lines", ids, qtys)
	if err != nil {
		return nil, 0, err
	}
	lines := make([]models.OrderLine, len(in.Lines))
	var total int64
	for i, l := range in.Lines {
		lines[i] = models.OrderLine{Line: line(products[l.ProductID], l.Qty, l.UnitCost)}
		total += units.Value(l.Qty, l.UnitCost)
	}
	return lines, total, nil
}

// CreatePurchaseOrder saves a draft order; it moves no stock.
func (s *Service) CreatePurchaseOrder(ctx context.Context, in dto.PurchaseOrder) (models.PurchaseOrder, error) {
	sup, err := s.activeSupplier(ctx, in.SupplierID)
	if err != nil {
		return models.PurchaseOrder{}, err
	}
	lines, total, err := s.orderLines(ctx, in)
	if err != nil {
		return models.PurchaseOrder{}, err
	}
	branch := branchOf(ctx)
	uid, uname := who(ctx)
	t := now()
	po := models.PurchaseOrder{ID: bson.NewObjectID(), BranchID: branch, SupplierID: sup.ID, SupplierName: sup.Name,
		Note: strings.TrimSpace(in.Note), Lines: lines, Total: total, Status: models.StatusDraft,
		CreatedByID: uid, CreatedBy: uname, CreatedAt: t, UpdatedAt: t}
	return po, s.db.Tx(ctx, func(ctx context.Context) error {
		no, err := s.nextNumber(ctx, "PO", branch)
		if err != nil {
			return err
		}
		po.Number = no
		if err := s.repo.PurchaseOrders.Insert(ctx, po); err != nil {
			return err
		}
		return s.audit.Record(ctx, "inventory.purchase_order.create", "purchase_order", po.ID.Hex(), nil, po)
	})
}

// UpdatePurchaseOrder replaces a draft's supplier, note and lines.
func (s *Service) UpdatePurchaseOrder(ctx context.Context, id bson.ObjectID, in dto.PurchaseOrder) (models.PurchaseOrder, error) {
	before, err := s.PurchaseOrder(ctx, id)
	if err != nil {
		return before, err
	}
	if before.Status != models.StatusDraft {
		return before, apperror.Conflict("NOT_DRAFT", "Only a draft order can be edited.")
	}
	sup, err := s.activeSupplier(ctx, in.SupplierID)
	if err != nil {
		return before, err
	}
	lines, total, err := s.orderLines(ctx, in)
	if err != nil {
		return before, err
	}
	po := before
	po.SupplierID, po.SupplierName, po.Note, po.Lines, po.Total, po.UpdatedAt = sup.ID, sup.Name, strings.TrimSpace(in.Note), lines, total, now()
	return po, s.save(ctx, "update", before, po)
}

// SetPurchaseOrderStatus marks a draft as ordered (sent to the supplier), or cancels an order
// that isn't fully received; deliveries already received stay in stock.
func (s *Service) SetPurchaseOrderStatus(ctx context.Context, id bson.ObjectID, status string) (models.PurchaseOrder, error) {
	before, err := s.PurchaseOrder(ctx, id)
	if err != nil {
		return before, err
	}
	allowed := map[string][]string{
		models.StatusOrdered:   {models.StatusDraft},
		models.StatusCancelled: {models.StatusDraft, models.StatusOrdered, models.StatusPartial},
	}[status]
	if !contains(allowed, before.Status) {
		return before, apperror.Conflict("BAD_STATUS", "This order is "+orderStatus(before.Status)+".")
	}
	po := before
	t := now()
	po.Status, po.UpdatedAt = status, t
	if status == models.StatusOrdered {
		po.OrderedAt = &t
	}
	action := map[string]string{models.StatusOrdered: "order", models.StatusCancelled: "cancel"}[status]
	return po, s.save(ctx, action, before, po)
}

func (s *Service) save(ctx context.Context, action string, before, po models.PurchaseOrder) error {
	return s.db.Tx(ctx, func(ctx context.Context) error {
		// The status in the filter makes two concurrent changes conflict instead of both applying.
		n, err := s.repo.PurchaseOrders.C.ReplaceOne(ctx, bson.M{"_id": po.ID, "status": before.Status}, po)
		if err != nil {
			return err
		}
		if n.MatchedCount == 0 {
			return apperror.Conflict("CHANGED", "This order was changed by someone else. Reload and try again.")
		}
		return s.audit.Record(ctx, "inventory.purchase_order."+action, "purchase_order", po.ID.Hex(), before, po)
	})
}

// receiveOrder adds a stock in's quantities to its purchase order. It runs inside the stock in's
// transaction. Products not on the order are received but don't count towards it.
func (s *Service) receiveOrder(ctx context.Context, si *models.StockIn, hex string) error {
	id, _ := bson.ObjectIDFromHex(hex)
	po, err := s.PurchaseOrder(ctx, id)
	if err != nil {
		return err
	}
	if po.Status != models.StatusOrdered && po.Status != models.StatusPartial {
		return apperror.Field("purchase_order_id", "This order is "+orderStatus(po.Status)+", so it can't be received.")
	}
	before := po
	po.Lines, po.Status = receive(po.Lines, si.Lines)
	po.UpdatedAt = now()
	si.PurchaseOrderID, si.PurchaseOrderNo, si.SupplierID, si.SupplierName = &po.ID, po.Number, &po.SupplierID, po.SupplierName
	if _, err := s.repo.PurchaseOrders.C.ReplaceOne(ctx, bson.M{"_id": po.ID}, po); err != nil {
		return err
	}
	return s.audit.Record(ctx, "inventory.purchase_order.receive", "purchase_order", po.ID.Hex(), before, po)
}

func (s *Service) PurchaseOrderTable(ctx context.Context, id bson.ObjectID) (export.Table, error) {
	po, err := s.PurchaseOrder(ctx, id)
	if err != nil {
		return export.Table{}, err
	}
	t, err := s.docTable(ctx, "Purchase order "+po.Number, po.BranchID)
	if err != nil {
		return t, err
	}
	t.Filters = []string{"Supplier: " + po.SupplierName, "Status: " + strings.TrimPrefix(orderStatus(po.Status), "a "), "Created: " + t.Time(po.CreatedAt) + " by " + po.CreatedBy}
	if po.OrderedAt != nil {
		t.Filters = append(t.Filters, "Ordered: "+t.Time(*po.OrderedAt))
	}
	if po.Note != "" {
		t.Filters = append(t.Filters, "Note: "+po.Note)
	}
	t.Columns = append(lineColumns("Unit cost", "Line total"), export.Column{Header: "Received", Right: true, Width: 2})
	for i, l := range po.Lines {
		t.Rows = append(t.Rows, append(lineRow(i, l.Line, units.FormatQty(l.Qty), units.Value(l.Qty, l.UnitCost)), units.FormatQty(l.Received)))
	}
	t.Notes = []string{"Total: " + units.FormatMoney(po.Total)}
	t.Signatures = []string{"Prepared by", "Approved by"}
	return t, nil
}

func orderStatus(s string) string {
	return map[string]string{models.StatusDraft: "a draft", models.StatusOrdered: "ordered", models.StatusPartial: "partly received",
		models.StatusReceived: "fully received", models.StatusCancelled: "cancelled"}[s]
}

func contains(list []string, v string) bool {
	for _, x := range list {
		if x == v {
			return true
		}
	}
	return false
}

// receive adds delivered quantities to a copy of the order's lines and returns the order's new
// status. A product on two lines is credited to the first; extra products are ignored.
func receive(order []models.OrderLine, delivered []models.Line) ([]models.OrderLine, string) {
	out := append([]models.OrderLine(nil), order...)
	for _, d := range delivered {
		for i := range out {
			if out[i].ProductID == d.ProductID {
				out[i].Received += d.Qty
				break
			}
		}
	}
	for _, l := range out {
		if l.Received < l.Qty {
			return out, models.StatusPartial
		}
	}
	return out, models.StatusReceived
}
