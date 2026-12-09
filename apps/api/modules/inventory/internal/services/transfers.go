package services

import (
	"context"
	"fmt"
	"strings"

	"go.mongodb.org/mongo-driver/v2/bson"

	"pos/api/internal/database"
	"pos/api/internal/utils/apperror"
	"pos/api/internal/utils/export"
	"pos/api/internal/utils/pagination"
	"pos/api/internal/utils/units"
	"pos/api/modules/inventory/contract"
	"pos/api/modules/inventory/internal/dto"
	"pos/api/modules/inventory/internal/models"
)

// Transfers lists the transfers going out of (direction "out") or coming into ("in") this branch, or both.
func (s *Service) Transfers(ctx context.Context, p pagination.Params, direction, status string) (pagination.List[models.Transfer], error) {
	branch := branchOf(ctx)
	f := database.Search(p.Q, "number", "note")
	switch direction {
	case "out":
		f["from_branch_id"] = branch
	case "in":
		f["to_branch_id"] = branch
	default:
		f["$or"] = bson.A{bson.M{"from_branch_id": branch}, bson.M{"to_branch_id": branch}}
	}
	if status != "" {
		f["status"] = status
	}
	items, total, err := s.repo.Transfers.Page(ctx, f, p, map[string]string{"created_at": "created_at", "number": "number", "value": "value"}, newestFirst)
	return pagination.NewList(items, p, total), err
}

// Transfer is visible from both the source and the destination branch.
func (s *Service) Transfer(ctx context.Context, id bson.ObjectID) (models.Transfer, error) {
	branch := branchOf(ctx)
	t, err := s.repo.Transfers.Get(ctx, bson.M{"_id": id, "$or": bson.A{bson.M{"from_branch_id": branch}, bson.M{"to_branch_id": branch}}})
	if database.IsNotFound(err) {
		return t, apperror.NotFound("Transfer")
	}
	return t, err
}

// transferLines checks the destination and products of a draft and builds its lines.
func (s *Service) transferLines(ctx context.Context, in dto.Transfer) (bson.ObjectID, []models.TransferLine, error) {
	to, _ := bson.ObjectIDFromHex(in.ToBranchID)
	if to == branchOf(ctx) {
		return to, nil, apperror.Field("to_branch_id", "Choose a different branch from this one.")
	}
	bs, err := s.org.Branches(ctx, []string{in.ToBranchID})
	if err != nil {
		return to, nil, err
	}
	if len(bs) != 1 || !bs[0].Active {
		return to, nil, apperror.Field("to_branch_id", "Choose an active branch.")
	}
	ids, qtys := make([]string, len(in.Lines)), make([]int64, len(in.Lines))
	seen := map[string]bool{}
	for i, l := range in.Lines {
		if seen[l.ProductID] {
			return to, nil, apperror.Field(fmt.Sprintf("lines[%d].product_id", i), "This product is already on the transfer.")
		}
		seen[l.ProductID] = true
		ids[i], qtys[i] = l.ProductID, l.Qty
	}
	products, err := s.products(ctx, "lines", ids, qtys)
	if err != nil {
		return to, nil, err
	}
	lines := make([]models.TransferLine, len(in.Lines))
	for i, l := range in.Lines {
		lines[i] = models.TransferLine{Line: line(products[l.ProductID], l.Qty, 0)}
	}
	return to, lines, nil
}

func (s *Service) CreateTransfer(ctx context.Context, in dto.Transfer) (models.Transfer, error) {
	to, lines, err := s.transferLines(ctx, in)
	if err != nil {
		return models.Transfer{}, err
	}
	branch := branchOf(ctx)
	uid, uname := who(ctx)
	t := models.Transfer{ID: bson.NewObjectID(), FromBranchID: branch, ToBranchID: to, Status: models.StatusDraft,
		Note: strings.TrimSpace(in.Note), Lines: lines, CreatedByID: uid, CreatedBy: uname, CreatedAt: now(), UpdatedAt: now()}
	return t, s.db.Tx(ctx, func(ctx context.Context) error {
		no, err := s.nextNumber(ctx, "TR", branch)
		if err != nil {
			return err
		}
		t.Number = no
		if err := s.repo.Transfers.Insert(ctx, t); err != nil {
			return err
		}
		return s.audit.Record(ctx, "inventory.transfer.create", "transfer", t.ID.Hex(), nil, t)
	})
}

// draft loads a transfer the source branch can still change.
func (s *Service) draft(ctx context.Context, id bson.ObjectID) (models.Transfer, error) {
	t, err := s.Transfer(ctx, id)
	if err != nil {
		return t, err
	}
	if t.FromBranchID != branchOf(ctx) {
		return t, apperror.Forbidden("Only the sending branch can change this transfer.")
	}
	if t.Status != models.StatusDraft {
		return t, apperror.Conflict("NOT_DRAFT", "This transfer is already "+statusText(t.Status)+".")
	}
	return t, nil
}

func (s *Service) UpdateTransfer(ctx context.Context, id bson.ObjectID, in dto.Transfer) (models.Transfer, error) {
	t, err := s.draft(ctx, id)
	if err != nil {
		return t, err
	}
	to, lines, err := s.transferLines(ctx, in)
	if err != nil {
		return t, err
	}
	before := t
	t.ToBranchID, t.Note, t.Lines, t.UpdatedAt = to, strings.TrimSpace(in.Note), lines, now()
	return t, s.db.Tx(ctx, func(ctx context.Context) error {
		if err := s.replaceIf(ctx, t, models.StatusDraft); err != nil {
			return err
		}
		return s.audit.Record(ctx, "inventory.transfer.update", "transfer", t.ID.Hex(), before, t)
	})
}

// replaceIf saves t only if it is still in status, so two people can't dispatch or receive it twice.
func (s *Service) replaceIf(ctx context.Context, t models.Transfer, status string) error {
	res, err := s.repo.Transfers.C.ReplaceOne(ctx, bson.M{"_id": t.ID, "status": status}, t)
	if err != nil {
		return err
	}
	if res.MatchedCount == 0 {
		return apperror.Conflict("STATUS_CHANGED", "Someone else changed this transfer. Reload it and try again.")
	}
	return nil
}

func (s *Service) CancelTransfer(ctx context.Context, id bson.ObjectID) (models.Transfer, error) {
	t, err := s.draft(ctx, id)
	if err != nil {
		return t, err
	}
	before := t
	_, uname := who(ctx)
	at := now()
	t.Status, t.CancelledBy, t.CancelledAt, t.UpdatedAt = models.StatusCancelled, uname, &at, at
	return t, s.db.Tx(ctx, func(ctx context.Context) error {
		if err := s.replaceIf(ctx, t, models.StatusDraft); err != nil {
			return err
		}
		return s.audit.Record(ctx, "inventory.transfer.cancel", "transfer", t.ID.Hex(), before, t)
	})
}

// DispatchTransfer takes the stock out of the source branch at its current average cost.
func (s *Service) DispatchTransfer(ctx context.Context, id bson.ObjectID) (models.Transfer, error) {
	t, err := s.draft(ctx, id)
	if err != nil {
		return t, err
	}
	// Products may have been archived since the draft was saved.
	ids := make([]string, len(t.Lines))
	for i, l := range t.Lines {
		ids[i] = l.ProductID.Hex()
	}
	if _, err := s.products(ctx, "lines", ids, nil); err != nil {
		return t, err
	}
	before := t
	_, uname := who(ctx)
	err = s.db.Tx(ctx, func(ctx context.Context) error {
		moves := make([]move, len(t.Lines))
		for i, l := range t.Lines {
			moves[i] = move{ProductID: l.ProductID, Qty: -l.Qty}
		}
		dest, err := s.branchLabel(ctx, t.ToBranchID)
		if err != nil {
			return err
		}
		costs, err := s.post(ctx, t.FromBranchID, ref{Type: models.MoveTransferOut, ID: t.ID.Hex(), No: t.Number, Note: "To " + dest}, moves)
		if err != nil {
			return err
		}
		at := now()
		t.Value = 0
		for i := range t.Lines {
			t.Lines[i].UnitCost = costs[i]
			t.Value += units.Value(t.Lines[i].Qty, costs[i])
		}
		t.Status, t.DispatchedBy, t.DispatchedAt, t.UpdatedAt = models.StatusDispatched, uname, &at, at
		if err := s.replaceIf(ctx, t, models.StatusDraft); err != nil {
			return err
		}
		if err := s.bus.Publish(ctx, contract.EventTransferDispatched, contract.TransferDispatched{TransferID: t.ID.Hex(), Number: t.Number,
			FromBranchID: t.FromBranchID.Hex(), ToBranchID: t.ToBranchID.Hex(), Lines: len(t.Lines), Value: t.Value}); err != nil {
			return err
		}
		return s.audit.Record(ctx, "inventory.transfer.dispatch", "transfer", t.ID.Hex(), before, t)
	})
	return t, err
}

// ReceiveTransfer puts what arrived into the destination branch at the cost it left with.
// Differences from what was sent are recorded on the transfer and need a note.
func (s *Service) ReceiveTransfer(ctx context.Context, id bson.ObjectID, in dto.Receive) (models.Transfer, error) {
	t, err := s.Transfer(ctx, id)
	if err != nil {
		return t, err
	}
	if t.ToBranchID != branchOf(ctx) {
		return t, apperror.Forbidden("Only the receiving branch can receive this transfer.")
	}
	if t.Status != models.StatusDispatched {
		return t, apperror.Conflict("NOT_IN_TRANSIT", "This transfer is "+statusText(t.Status)+", not in transit.")
	}
	if len(in.Lines) != len(t.Lines) {
		return t, apperror.Field("lines", "Enter the quantity received for every line.")
	}
	ids, qtys := make([]string, len(t.Lines)), make([]int64, len(t.Lines))
	for i, l := range t.Lines {
		ids[i], qtys[i] = l.ProductID.Hex(), in.Lines[i].Received
	}
	// Whole-unit check only; an archived product still has to be received.
	products, err := s.catalog.Products(ctx, ids)
	if err != nil {
		return t, err
	}
	fractional := map[string]bool{}
	for _, p := range products {
		fractional[p.ID] = p.Fractional
	}
	fields := map[string]string{}
	before := t
	t.Discrepancies, t.Shortage = 0, 0
	var moves []move
	for i := range t.Lines {
		l := &t.Lines[i]
		got := qtys[i]
		if !fractional[ids[i]] && got%units.QtyScale != 0 {
			fields[fmt.Sprintf("lines[%d].received", i)] = l.Name + " is counted in whole units."
		}
		l.Received = &got
		if got != l.Qty {
			t.Discrepancies++
			t.Shortage += units.Value(l.Qty-got, l.UnitCost)
		}
		if got > 0 {
			cost := l.UnitCost
			moves = append(moves, move{ProductID: l.ProductID, Qty: got, Cost: &cost})
		}
	}
	t.ReceiveNote = strings.TrimSpace(in.Note)
	if t.Discrepancies > 0 && t.ReceiveNote == "" {
		fields["note"] = "Explain why the quantities differ from what was sent."
	}
	if len(fields) > 0 {
		return before, apperror.Validation(fields)
	}
	_, uname := who(ctx)
	err = s.db.Tx(ctx, func(ctx context.Context) error {
		src, err := s.branchLabel(ctx, t.FromBranchID)
		if err != nil {
			return err
		}
		if _, err := s.post(ctx, t.ToBranchID, ref{Type: models.MoveTransferIn, ID: t.ID.Hex(), No: t.Number, Note: "From " + src}, moves); err != nil {
			return err
		}
		at := now()
		t.Status, t.ReceivedBy, t.ReceivedAt, t.UpdatedAt = models.StatusReceived, uname, &at, at
		if err := s.replaceIf(ctx, t, models.StatusDispatched); err != nil {
			return err
		}
		if err := s.bus.Publish(ctx, contract.EventTransferReceived, contract.TransferReceived{TransferID: t.ID.Hex(), Number: t.Number,
			FromBranchID: t.FromBranchID.Hex(), ToBranchID: t.ToBranchID.Hex(), Discrepancies: t.Discrepancies, Shortage: t.Shortage}); err != nil {
			return err
		}
		return s.audit.Record(ctx, "inventory.transfer.receive", "transfer", t.ID.Hex(), before, t)
	})
	return t, err
}

func statusText(status string) string {
	if status == models.StatusDispatched {
		return "in transit"
	}
	return status
}

// branchLabel is "Name (CODE)" for ledger notes and documents.
func (s *Service) branchLabel(ctx context.Context, id bson.ObjectID) (string, error) {
	bs, err := s.org.Branches(ctx, []string{id.Hex()})
	if err != nil || len(bs) == 0 {
		return id.Hex(), err
	}
	return bs[0].Name + " (" + bs[0].Code + ")", nil
}

// TransferTable is the transfer slip: what left, and once received, what arrived.
func (s *Service) TransferTable(ctx context.Context, id bson.ObjectID) (export.Table, error) {
	tr, err := s.Transfer(ctx, id)
	if err != nil {
		return export.Table{}, err
	}
	t, err := s.docTable(ctx, "Transfer slip "+tr.Number, tr.FromBranchID)
	if err != nil {
		return t, err
	}
	from, err := s.branchLabel(ctx, tr.FromBranchID)
	if err != nil {
		return t, err
	}
	to, err := s.branchLabel(ctx, tr.ToBranchID)
	if err != nil {
		return t, err
	}
	t.Filters = []string{"From: " + from, "To: " + to, "Status: " + statusText(tr.Status)}
	if tr.DispatchedAt != nil {
		t.Filters = append(t.Filters, "Dispatched: "+t.Time(*tr.DispatchedAt)+" by "+tr.DispatchedBy)
	}
	if tr.ReceivedAt != nil {
		t.Filters = append(t.Filters, "Received: "+t.Time(*tr.ReceivedAt)+" by "+tr.ReceivedBy)
	}
	if tr.Note != "" {
		t.Filters = append(t.Filters, "Note: "+tr.Note)
	}
	received := tr.Status == models.StatusReceived
	t.Columns = []export.Column{{Header: "#"}, {Header: "SKU", Width: 2}, {Header: "Product", Width: 5}, {Header: "Unit"},
		{Header: "Sent", Right: true, Width: 2}, {Header: "Received", Right: true, Width: 2}, {Header: "Unit cost", Right: true, Width: 2}}
	for i, l := range tr.Lines {
		got := ""
		if l.Received != nil {
			got = units.FormatQty(*l.Received)
		}
		cost := ""
		if tr.Status != models.StatusDraft {
			cost = units.FormatMoney(l.UnitCost)
		}
		t.Rows = append(t.Rows, []string{itoa(i + 1), l.SKU, l.Name, l.Unit, units.FormatQty(l.Qty), got, cost})
	}
	if tr.Status != models.StatusDraft {
		t.Notes = []string{"Value sent: " + units.FormatMoney(tr.Value)}
	}
	if received && tr.Discrepancies > 0 {
		t.Notes = append(t.Notes, fmt.Sprintf("%d line(s) differ from what was sent; value short: %s", tr.Discrepancies, units.FormatMoney(tr.Shortage)))
		if tr.ReceiveNote != "" {
			t.Notes = append(t.Notes, "Receiving note: "+tr.ReceiveNote)
		}
	}
	t.Signatures = []string{"Released by", "Delivered by", "Received by"}
	return t, nil
}
