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

func (s *Service) SupplierReturns(ctx context.Context, p pagination.Params) (pagination.List[models.SupplierReturn], error) {
	f := database.Search(p.Q, "number", "reference", "supplier_name")
	f["branch_id"] = branchOf(ctx)
	items, total, err := s.repo.SupplierReturns.Page(ctx, f, p, map[string]string{"created_at": "created_at", "total": "total", "number": "number"}, newestFirst)
	return pagination.NewList(items, p, total), err
}

func (s *Service) SupplierReturn(ctx context.Context, id bson.ObjectID) (models.SupplierReturn, error) {
	v, err := s.repo.SupplierReturns.Get(ctx, bson.M{"_id": id, "branch_id": branchOf(ctx)})
	if database.IsNotFound(err) {
		return v, apperror.NotFound("Supplier return")
	}
	return v, err
}

// CreateSupplierReturn sends stock back to a supplier: stock goes down at the average cost.
// Unlike a sale, it can't take stock below zero: you can only send back what is on hand.
func (s *Service) CreateSupplierReturn(ctx context.Context, in dto.SupplierReturn) (models.SupplierReturn, error) {
	sup, err := s.activeSupplier(ctx, in.SupplierID)
	if err != nil {
		return models.SupplierReturn{}, err
	}
	ids, qtys := make([]string, len(in.Lines)), make([]int64, len(in.Lines))
	for i, l := range in.Lines {
		ids[i], qtys[i] = l.ProductID, l.Qty
	}
	products, err := s.products(ctx, "lines", ids, qtys)
	if err != nil {
		return models.SupplierReturn{}, err
	}
	branch := branchOf(ctx)
	uid, uname := who(ctx)
	sr := models.SupplierReturn{ID: bson.NewObjectID(), BranchID: branch, SupplierID: sup.ID, SupplierName: sup.Name,
		Reference: strings.TrimSpace(in.Reference), Note: strings.TrimSpace(in.Note), CreatedByID: uid, CreatedBy: uname, CreatedAt: now()}
	moves := make([]move, len(in.Lines))
	want := map[bson.ObjectID]int64{}
	for i, l := range in.Lines {
		sr.Lines = append(sr.Lines, line(products[l.ProductID], l.Qty, 0))
		moves[i] = move{ProductID: sr.Lines[i].ProductID, Qty: -l.Qty}
		want[sr.Lines[i].ProductID] += l.Qty
	}
	return sr, s.db.Tx(ctx, func(ctx context.Context) error {
		// Checked inside the transaction so a sale posting at the same time can't slip past it.
		pids := make([]bson.ObjectID, 0, len(want))
		for id := range want {
			pids = append(pids, id)
		}
		stock, err := s.repo.StockFor(ctx, branch, pids)
		if err != nil {
			return err
		}
		for i, l := range sr.Lines {
			if have := stock[l.ProductID].Qty; want[l.ProductID] > have {
				return apperror.Field("lines["+itoa(i)+"].qty", "Only "+units.FormatQty(max(have, 0))+" "+l.Unit+" on hand.")
			}
		}
		no, err := s.nextNumber(ctx, "SR", branch)
		if err != nil {
			return err
		}
		sr.Number = no
		costs, err := s.post(ctx, branch, ref{Type: models.MoveSupplierReturn, ID: sr.ID.Hex(), No: no, Note: sr.SupplierName}, moves)
		if err != nil {
			return err
		}
		for i := range sr.Lines {
			sr.Lines[i].UnitCost = costs[i]
			sr.Total += units.Value(sr.Lines[i].Qty, costs[i])
		}
		if err := s.repo.SupplierReturns.Insert(ctx, sr); err != nil {
			return err
		}
		return s.audit.Record(ctx, "inventory.supplier_return.create", "supplier_return", sr.ID.Hex(), nil, sr)
	})
}

func (s *Service) SupplierReturnTable(ctx context.Context, id bson.ObjectID) (export.Table, error) {
	sr, err := s.SupplierReturn(ctx, id)
	if err != nil {
		return export.Table{}, err
	}
	t, err := s.docTable(ctx, "Supplier return "+sr.Number, sr.BranchID)
	if err != nil {
		return t, err
	}
	t.Filters = []string{"Supplier: " + sr.SupplierName, "Reference: " + dash(sr.Reference), "Returned: " + t.Time(sr.CreatedAt) + " by " + sr.CreatedBy}
	if sr.Note != "" {
		t.Filters = append(t.Filters, "Note: "+sr.Note)
	}
	t.Columns = lineColumns("Avg cost", "Line value")
	for i, l := range sr.Lines {
		t.Rows = append(t.Rows, lineRow(i, l, units.FormatQty(l.Qty), units.Value(l.Qty, l.UnitCost)))
	}
	t.Notes = []string{"Value at average cost: " + units.FormatMoney(sr.Total)}
	t.Signatures = []string{"Released by", "Received by (supplier)"}
	return t, nil
}
