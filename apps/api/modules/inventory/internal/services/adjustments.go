package services

import (
	"context"
	"strconv"
	"strings"

	"go.mongodb.org/mongo-driver/v2/bson"

	"pos/api/internal/core/auth"
	"pos/api/internal/database"
	"pos/api/internal/utils/apperror"
	"pos/api/internal/utils/export"
	"pos/api/internal/utils/pagination"
	"pos/api/internal/utils/units"
	"pos/api/modules/inventory/internal/dto"
	"pos/api/modules/inventory/internal/models"
)

// PermApprove lets a user post adjustments above the threshold and approve others' adjustments.
const PermApprove = "inventory.adjustments.approve"

func itoa(i int) string { return strconv.Itoa(i) }

func (s *Service) Adjustments(ctx context.Context, p pagination.Params, status string) (pagination.List[models.Adjustment], error) {
	f := database.Search(p.Q, "number", "note", "created_by")
	f["branch_id"] = branchOf(ctx)
	if status != "" {
		f["status"] = status
	}
	items, total, err := s.repo.Adjustments.Page(ctx, f, p, map[string]string{"created_at": "created_at", "value": "value", "number": "number"}, newestFirst)
	return pagination.NewList(items, p, total), err
}

func (s *Service) Adjustment(ctx context.Context, id bson.ObjectID) (models.Adjustment, error) {
	v, err := s.repo.Adjustments.Get(ctx, bson.M{"_id": id, "branch_id": branchOf(ctx)})
	if database.IsNotFound(err) {
		return v, apperror.NotFound("Adjustment")
	}
	return v, err
}

// CreateAdjustment posts the adjustment, or leaves it pending when its value is above the
// approval threshold and the user can't approve.
func (s *Service) CreateAdjustment(ctx context.Context, in dto.Adjustment) (models.Adjustment, error) {
	ids, qtys := make([]string, len(in.Lines)), make([]int64, len(in.Lines))
	pids := make([]bson.ObjectID, len(in.Lines))
	for i, l := range in.Lines {
		ids[i], qtys[i] = l.ProductID, l.Qty
		pids[i], _ = bson.ObjectIDFromHex(l.ProductID)
	}
	products, err := s.products(ctx, "lines", ids, qtys)
	if err != nil {
		return models.Adjustment{}, err
	}
	branch := branchOf(ctx)
	stock, err := s.repo.StockFor(ctx, branch, pids)
	if err != nil {
		return models.Adjustment{}, err
	}
	settings, err := s.Settings(ctx)
	if err != nil {
		return models.Adjustment{}, err
	}
	uid, uname := who(ctx)
	a := models.Adjustment{ID: bson.NewObjectID(), BranchID: branch, Reason: in.Reason, Note: strings.TrimSpace(in.Note),
		Status: models.StatusPending, CreatedByID: uid, CreatedBy: uname, CreatedAt: now()}
	for _, l := range in.Lines {
		ln := line(products[l.ProductID], l.Qty, 0)
		ln.UnitCost = stock[ln.ProductID].AvgCost // estimate; final cost is taken when posted
		a.Lines = append(a.Lines, ln)
	}
	a.Value = adjustmentValue(a.Lines)
	p, _ := auth.FromContext(ctx)
	autoPost := a.Value <= settings.AdjustmentApprovalThreshold && settings.AdjustmentApprovalThreshold > 0 || p.Has(PermApprove)
	return a, s.db.Tx(ctx, func(ctx context.Context) error {
		no, err := s.nextNumber(ctx, "ADJ", branch)
		if err != nil {
			return err
		}
		a.Number = no
		if autoPost {
			if err := s.postAdjustment(ctx, &a, uid, uname); err != nil {
				return err
			}
		}
		if err := s.repo.Adjustments.Insert(ctx, a); err != nil {
			return err
		}
		return s.audit.Record(ctx, "inventory.adjustment.create", "adjustment", a.ID.Hex(), nil, a)
	})
}

func adjustmentValue(lines []models.Line) int64 {
	var v int64
	for _, l := range lines {
		v += abs(units.Value(l.Qty, l.UnitCost))
	}
	return v
}

func abs(v int64) int64 {
	if v < 0 {
		return -v
	}
	return v
}

// postAdjustment moves stock and marks a as posted with final costs. Call it inside a transaction.
func (s *Service) postAdjustment(ctx context.Context, a *models.Adjustment, uid, uname string) error {
	moves := make([]move, len(a.Lines))
	for i, l := range a.Lines {
		moves[i] = move{ProductID: l.ProductID, Qty: l.Qty}
	}
	costs, err := s.post(ctx, a.BranchID, ref{Type: models.MoveAdjustment, ID: a.ID.Hex(), No: a.Number, Note: a.Reason}, moves)
	if err != nil {
		return err
	}
	for i := range a.Lines {
		a.Lines[i].UnitCost = costs[i]
	}
	t := now()
	a.Value, a.Status, a.DecidedByID, a.DecidedBy, a.DecidedAt = adjustmentValue(a.Lines), models.StatusPosted, uid, uname, &t
	return nil
}

// Decide approves (posts) or rejects a pending adjustment.
func (s *Service) Decide(ctx context.Context, id bson.ObjectID, approve bool, reason string) (models.Adjustment, error) {
	a, err := s.Adjustment(ctx, id)
	if err != nil {
		return a, err
	}
	if a.Status != models.StatusPending {
		return a, apperror.Conflict("NOT_PENDING", "This adjustment was already "+a.Status+".")
	}
	before := a
	uid, uname := who(ctx)
	err = s.db.Tx(ctx, func(ctx context.Context) error {
		if approve {
			if err := s.postAdjustment(ctx, &a, uid, uname); err != nil {
				return err
			}
		} else {
			t := now()
			a.Status, a.DecidedByID, a.DecidedBy, a.DecidedAt, a.RejectReason = models.StatusRejected, uid, uname, &t, strings.TrimSpace(reason)
		}
		// The status condition makes a second, concurrent decision fail instead of posting twice.
		res, err := s.repo.Adjustments.C.ReplaceOne(ctx, bson.M{"_id": a.ID, "status": models.StatusPending}, a)
		if err != nil {
			return err
		}
		if res.MatchedCount == 0 {
			return apperror.Conflict("NOT_PENDING", "This adjustment was already decided.")
		}
		action := "inventory.adjustment.reject"
		if approve {
			action = "inventory.adjustment.approve"
		}
		return s.audit.Record(ctx, action, "adjustment", a.ID.Hex(), before, a)
	})
	return a, err
}

var reasonLabels = map[string]string{"damaged": "Damaged", "expired": "Expired", "lost": "Lost or stolen", "found": "Found",
	"correction": "Correction", "internal_use": "Internal use"}

func (s *Service) AdjustmentTable(ctx context.Context, id bson.ObjectID) (export.Table, error) {
	a, err := s.Adjustment(ctx, id)
	if err != nil {
		return export.Table{}, err
	}
	t, err := s.docTable(ctx, "Stock adjustment "+a.Number, a.BranchID)
	if err != nil {
		return t, err
	}
	t.Filters = []string{"Reason: " + reasonLabels[a.Reason], "Status: " + strings.ToUpper(a.Status[:1]) + a.Status[1:],
		"Prepared: " + t.Time(a.CreatedAt) + " by " + a.CreatedBy}
	if a.DecidedAt != nil && a.Status == models.StatusPosted {
		t.Filters = append(t.Filters, "Posted: "+t.Time(*a.DecidedAt)+" by "+a.DecidedBy)
	}
	if a.Status == models.StatusRejected {
		t.Filters = append(t.Filters, "Rejected by "+a.DecidedBy+": "+a.RejectReason)
	}
	if a.Note != "" {
		t.Filters = append(t.Filters, "Note: "+a.Note)
	}
	t.Columns = lineColumns("Unit cost", "Value")
	for i, l := range a.Lines {
		qty := units.FormatQty(l.Qty)
		if l.Qty > 0 {
			qty = "+" + qty
		}
		t.Rows = append(t.Rows, lineRow(i, l, qty, units.Value(l.Qty, l.UnitCost)))
	}
	t.Notes = []string{"Total value: " + units.FormatMoney(a.Value)}
	t.Signatures = []string{"Prepared by", "Approved by"}
	return t, nil
}
