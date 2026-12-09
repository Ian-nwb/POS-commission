package services

import (
	"context"
	"regexp"
	"strconv"
	"strings"

	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"

	"pos/api/internal/database"
	"pos/api/internal/utils/apperror"
	"pos/api/internal/utils/pagination"
	"pos/api/modules/sales/contract"
	"pos/api/modules/sales/internal/dto"
	"pos/api/modules/sales/internal/models"
)

var newest = func(field string) bson.D { return bson.D{{Key: field, Value: -1}, {Key: "_id", Value: -1}} }

// dateFilter turns from/to business dates (inclusive) into a range on field.
func (s *Service) dateFilter(ctx context.Context, f bson.M, field, from, to string) error {
	if from == "" && to == "" {
		return nil
	}
	loc := s.branchZone(ctx, branchOf(ctx))
	r := bson.M{}
	if from != "" {
		start, _, err := dayRange(from, loc)
		if err != nil {
			return apperror.Field("from", "Enter a date as YYYY-MM-DD.")
		}
		r["$gte"] = start
	}
	if to != "" {
		_, end, err := dayRange(to, loc)
		if err != nil {
			return apperror.Field("to", "Enter a date as YYYY-MM-DD.")
		}
		r["$lt"] = end
	}
	f[field] = r
	return nil
}

func oid(field, hex string) (bson.ObjectID, error) {
	id, err := bson.ObjectIDFromHex(hex)
	if err != nil {
		return id, apperror.Field(field, "Unknown "+strings.ReplaceAll(strings.TrimSuffix(field, "_id"), "_", " ")+".")
	}
	return id, nil
}

func (s *Service) saleFilter(ctx context.Context, q string, sq dto.SaleQuery) (bson.M, error) {
	f := database.Search(q, "number", "cashier.name", "lines.sku", "customer.name")
	f["branch_id"] = branchOf(ctx)
	if sq.RegisterID != "" {
		id, err := oid("register_id", sq.RegisterID)
		if err != nil {
			return nil, err
		}
		f["register_id"] = id
	}
	if sq.CashierID != "" {
		f["cashier.id"] = sq.CashierID
	}
	if sq.Status != "" {
		f["status"] = sq.Status
	}
	if sq.Flagged {
		f["exception_codes.0"] = bson.M{"$exists": true}
	}
	return f, s.dateFilter(ctx, f, "at", sq.From, sq.To)
}

var saleSorts = map[string]string{"at": "at", "number": "number", "total": "total"}

func (s *Service) Sales(ctx context.Context, p pagination.Params, sq dto.SaleQuery) (pagination.List[models.Sale], error) {
	f, err := s.saleFilter(ctx, p.Q, sq)
	if err != nil {
		return pagination.List[models.Sale]{}, err
	}
	items, total, err := s.repo.Sales.Page(ctx, f, p, saleSorts, newest("at"))
	return pagination.NewList(items, p, total), err
}

type SaleDetail struct {
	Sale       models.Sale        `json:"sale"`
	Returns    []models.Return    `json:"returns"`
	Exceptions []models.Exception `json:"exceptions"`
}

func (s *Service) Sale(ctx context.Context, id string) (SaleDetail, error) {
	sale, err := s.repo.Sales.Get(ctx, bson.M{"_id": id, "branch_id": branchOf(ctx)})
	if err != nil {
		return SaleDetail{}, apperror.NotFound("Sale")
	}
	rets, err := s.repo.Returns.All(ctx, bson.M{"sale_id": id}, bson.D{{Key: "at", Value: 1}})
	if err != nil {
		return SaleDetail{}, err
	}
	exs, err := s.repo.Exceptions.All(ctx, bson.M{"record_id": id}, bson.D{{Key: "created_at", Value: 1}})
	return SaleDetail{Sale: sale, Returns: rets, Exceptions: exs}, err
}

func (s *Service) Shifts(ctx context.Context, p pagination.Params, status, registerID, from, to string) (pagination.List[models.Shift], error) {
	f := database.Search(p.Q, "cashier.name")
	f["branch_id"] = branchOf(ctx)
	if status != "" {
		f["status"] = status
	}
	if registerID != "" {
		id, err := oid("register_id", registerID)
		if err != nil {
			return pagination.List[models.Shift]{}, err
		}
		f["register_id"] = id
	}
	if err := s.dateFilter(ctx, f, "opened_at", from, to); err != nil {
		return pagination.List[models.Shift]{}, err
	}
	items, total, err := s.repo.Shifts.Page(ctx, f, p, map[string]string{"opened_at": "opened_at"}, newest("opened_at"))
	return pagination.NewList(items, p, total), err
}

func (s *Service) approvalFilter(ctx context.Context, q, action, from, to string) (bson.M, error) {
	f := database.Search(q, "record_no", "approver.name", "cashier.name", "detail")
	f["branch_id"] = branchOf(ctx)
	if action != "" {
		f["action"] = action
	}
	return f, s.dateFilter(ctx, f, "at", from, to)
}

func (s *Service) Approvals(ctx context.Context, p pagination.Params, action, from, to string) (pagination.List[models.Approval], error) {
	f, err := s.approvalFilter(ctx, p.Q, action, from, to)
	if err != nil {
		return pagination.List[models.Approval]{}, err
	}
	items, total, err := s.repo.Approvals.Page(ctx, f, p, map[string]string{"at": "at", "amount": "amount"}, newest("at"))
	return pagination.NewList(items, p, total), err
}

func (s *Service) Exceptions(ctx context.Context, p pagination.Params, status, code string) (pagination.List[models.Exception], error) {
	f := database.Search(p.Q, "record_no", "message", "details")
	f["branch_id"] = branchOf(ctx)
	if status != "" {
		f["status"] = status
	}
	if code != "" {
		f["code"] = code
	}
	items, total, err := s.repo.Exceptions.Page(ctx, f, p, map[string]string{"created_at": "created_at"}, newest("created_at"))
	return pagination.NewList(items, p, total), err
}

func (s *Service) ResolveException(ctx context.Context, id bson.ObjectID, in dto.Resolve) (models.Exception, error) {
	e, err := s.repo.Exceptions.Get(ctx, bson.M{"_id": id, "branch_id": branchOf(ctx)})
	if err != nil {
		return e, apperror.NotFound("Sync exception")
	}
	if e.Status == models.StatusResolved {
		return e, apperror.Conflict("ALREADY_RESOLVED", "This exception was already resolved by "+e.ResolvedBy.Name+".")
	}
	before := e
	t, by := now(), who(ctx)
	e.Status, e.ResolvedBy, e.ResolvedAt, e.Note = models.StatusResolved, &by, &t, strings.TrimSpace(in.Note)
	err = s.db.Tx(ctx, func(ctx context.Context) error {
		res, err := s.repo.Exceptions.C.ReplaceOne(ctx, bson.M{"_id": id, "status": models.StatusOpen}, e)
		if err != nil {
			return err
		}
		if res.MatchedCount == 0 {
			return apperror.Conflict("ALREADY_RESOLVED", "This exception was resolved by someone else just now.")
		}
		before.RawPayload, e.RawPayload = "", ""
		return s.audit.Record(ctx, "sales.exception.resolve", "sync_exception", id.Hex(), before, e)
	})
	return e, err
}

// ---- Contract ----

func (s *Service) Ingester() contract.Ingester { return ingester{s} }

type ingester struct{ *Service }

func (i ingester) OpenShifts(ctx context.Context, registerIDs []string) ([]contract.OpenShift, error) {
	ids, err := database.IDs(registerIDs)
	if err != nil {
		return nil, err
	}
	shifts, err := i.repo.Shifts.All(ctx, bson.M{"register_id": bson.M{"$in": ids}, "status": models.StatusOpen}, newest("opened_at"))
	out := []contract.OpenShift{}
	seen := map[bson.ObjectID]bool{}
	for _, sh := range shifts {
		if !seen[sh.RegisterID] {
			seen[sh.RegisterID] = true
			out = append(out, contract.OpenShift{ID: sh.ID, BranchID: sh.BranchID.Hex(), RegisterID: sh.RegisterID.Hex(), CashierName: sh.Cashier.Name, OpenedAt: sh.OpenedAt})
		}
	}
	return out, err
}

func (i ingester) LastNumbers(ctx context.Context, registerID, salePrefix, returnPrefix string) (int64, int64, error) {
	reg, err := bson.ObjectIDFromHex(registerID)
	if err != nil {
		return 0, 0, err
	}
	last := func(c *mongo.Collection, prefix string) (int64, error) {
		var doc struct {
			Number string `bson:"number"`
		}
		// Sequences are zero-padded, so the greatest string is the greatest number.
		err := c.FindOne(ctx, bson.M{"register_id": reg, "number": bson.M{"$regex": "^" + regexp.QuoteMeta(prefix) + `\d+$`}},
			options.FindOne().SetSort(bson.D{{Key: "number", Value: -1}}).SetProjection(bson.M{"number": 1})).Decode(&doc)
		if err == mongo.ErrNoDocuments {
			return 0, nil
		}
		if err != nil {
			return 0, err
		}
		return strconv.ParseInt(strings.TrimPrefix(doc.Number, prefix), 10, 64)
	}
	sale, err := last(i.repo.Sales.C, salePrefix)
	if err != nil {
		return 0, 0, err
	}
	ret, err := last(i.repo.Returns.C, returnPrefix)
	return sale, ret, err
}

func (i ingester) Settings(ctx context.Context) (contract.Settings, error) {
	st, err := i.Service.Settings(ctx)
	return contract.Settings{OverShortThreshold: st.OverShortThreshold}, err
}
