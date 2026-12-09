package services

import (
	"context"
	"encoding/json"
	"fmt"
	"maps"
	"slices"
	"sort"
	"strings"

	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"

	"pos/api/internal/database"
	"pos/api/internal/utils/apperror"
	"pos/api/internal/utils/httpx"
	iamc "pos/api/modules/iam/contract"
	"pos/api/modules/sales/contract"
	"pos/api/modules/sales/internal/models"
)

// Exception codes.
const (
	ExInvalidRecord        = "invalid_record"
	ExUnknownProduct       = "unknown_product"
	ExPriceMismatch        = "price_mismatch"
	ExTaxMismatch          = "tax_mismatch"
	ExDiscountMismatch     = "discount_mismatch"
	ExTotalMismatch        = "total_mismatch"
	ExPaymentMismatch      = "payment_mismatch"
	ExUnknownUser          = "unknown_user"
	ExUnauthorizedApproval = "unauthorized_approval"
	ExClockSkew            = "clock_skew"
	ExDuplicateNumber      = "duplicate_number"
	ExVoidConflict         = "void_conflict"
	ExOverReturn           = "over_return"
	ExRefundMismatch       = "refund_mismatch"
	ExShiftConflict        = "shift_conflict"
	ExCashCountMismatch    = "cash_count_mismatch"
	ExOverShortUnapproved  = "over_short_unapproved"
)

// Ingest stores one record from a register. See contract.Ingester.
func (s *Service) Ingest(ctx context.Context, src contract.Source, rec contract.Record) (contract.Result, error) {
	switch rec.Type {
	case contract.RecordSale:
		return s.ingestSale(ctx, src, rec)
	case contract.RecordVoid:
		return s.ingestVoid(ctx, src, rec)
	case contract.RecordReturn:
		return s.ingestReturn(ctx, src, rec)
	case contract.RecordShiftOpen:
		return s.ingestShiftOpen(ctx, src, rec)
	case contract.RecordShiftClose:
		return s.ingestShiftClose(ctx, src, rec)
	case contract.RecordCashMovement:
		return s.ingestCashMovement(ctx, src, rec)
	}
	return s.unreadable(ctx, src, rec, fmt.Errorf("unknown record type %q", rec.Type))
}

func result(rec contract.Record, status, msg string) contract.Result {
	return contract.Result{ID: rec.ID, Status: status, Message: msg}
}

// exists reports whether a record with this id is already stored in c.
func exists(ctx context.Context, c *mongo.Collection, id string) (bool, error) {
	n, err := c.CountDocuments(ctx, bson.M{"_id": id})
	return n > 0, err
}

// decode reads and validates a payload; the error describes what was wrong.
func decode(rec contract.Record, v any) error {
	if err := json.Unmarshal(rec.Payload, v); err != nil {
		return err
	}
	if err := httpx.Validate(v); err != nil {
		var ae *apperror.Error
		if ok := asAppError(err, &ae); ok && len(ae.Fields) > 0 {
			parts := make([]string, 0, len(ae.Fields))
			for _, f := range slices.Sorted(maps.Keys(ae.Fields)) {
				parts = append(parts, f+": "+ae.Fields[f])
			}
			return fmt.Errorf("%s", strings.Join(parts, "; "))
		}
		return err
	}
	return nil
}

func asAppError(err error, target **apperror.Error) bool {
	ae, ok := err.(*apperror.Error)
	if ok {
		*target = ae
	}
	return ok
}

// unreadable keeps a record the server can't read as an exception with its raw payload,
// so nothing a register sent is lost, and tells the register it was accepted.
func (s *Service) unreadable(ctx context.Context, src contract.Source, rec contract.Record, cause error) (contract.Result, error) {
	n, err := s.repo.Exceptions.C.CountDocuments(ctx, bson.M{"record_id": rec.ID, "code": ExInvalidRecord})
	if err != nil || n > 0 {
		return result(rec, contract.Duplicate, ""), err
	}
	c := newCheck(src, rec.Type, rec.ID, "")
	c.flag(ExInvalidRecord, "The register sent a record the server couldn't read. It is kept here as sent.", cause.Error())
	c.list[0].RawPayload = string(rec.Payload)
	err = s.db.Tx(ctx, func(ctx context.Context) error { return s.saveChecks(ctx, c) })
	return result(rec, contract.Accepted, "stored as a sync exception: "+cause.Error()), err
}

// check collects what didn't check out on one record, and the approvals it carries.
type check struct {
	src       contract.Source
	branch    bson.ObjectID
	register  bson.ObjectID
	recType   string
	recID     string
	recNo     string
	list      []models.Exception
	approvals []models.Approval
}

func newCheck(src contract.Source, recType, recID, recNo string) *check {
	b, _ := bson.ObjectIDFromHex(src.BranchID)
	r, _ := bson.ObjectIDFromHex(src.RegisterID)
	return &check{src: src, branch: b, register: r, recType: recType, recID: recID, recNo: recNo}
}

// flag records an exception; details for the same code are merged into one exception.
func (c *check) flag(code, message string, details ...string) {
	details = slices.DeleteFunc(details, func(d string) bool { return d == "" })
	for i := range c.list {
		if c.list[i].Code == code {
			c.list[i].Details = append(c.list[i].Details, details...)
			return
		}
	}
	c.list = append(c.list, models.Exception{ID: bson.NewObjectID(), BranchID: c.branch, RegisterID: c.register, DeviceID: c.src.DeviceID,
		RecordType: c.recType, RecordID: c.recID, RecordNo: c.recNo, Code: code, Message: message, Details: details,
		Status: models.StatusOpen, CreatedAt: c.src.ReceivedAt})
}

func (c *check) has(codes ...string) bool {
	return slices.ContainsFunc(c.list, func(e models.Exception) bool { return slices.Contains(codes, e.Code) })
}

func (c *check) codes() []string {
	out := []string{}
	for _, e := range c.list {
		out = append(out, e.Code)
	}
	sort.Strings(out)
	return out
}

func (c *check) approve(action string, approver, cashier models.Person, amount int64, detail string) {
	c.approvals = append(c.approvals, models.Approval{ID: bson.NewObjectID(), BranchID: c.branch, RegisterID: c.register,
		Action: action, Approver: approver, Cashier: cashier, RecordType: c.recType, RecordID: c.recID, RecordNo: c.recNo,
		Amount: amount, Detail: detail, At: c.src.ReceivedAt})
}

// saveChecks stores the exceptions and approvals; call it inside the record's transaction.
func (s *Service) saveChecks(ctx context.Context, c *check) error {
	for _, e := range c.list {
		if err := s.repo.Exceptions.Insert(ctx, e); err != nil {
			return err
		}
		if err := s.bus.Publish(ctx, contract.EventSyncException, contract.SyncException{ExceptionID: e.ID.Hex(),
			BranchID: e.BranchID.Hex(), Code: e.Code, Message: e.Message}); err != nil {
			return err
		}
	}
	for _, a := range c.approvals {
		if err := s.repo.Approvals.Insert(ctx, a); err != nil {
			return err
		}
	}
	return nil
}

// people loads the users a record mentions.
func (s *Service) people(ctx context.Context, ids ...string) (map[string]iamc.User, error) {
	valid := []string{}
	for _, id := range ids {
		if _, err := bson.ObjectIDFromHex(id); err == nil && !slices.Contains(valid, id) {
			valid = append(valid, id)
		}
	}
	us, err := s.iam.Users(ctx, valid)
	out := make(map[string]iamc.User, len(us))
	for _, u := range us {
		out[u.ID] = u
	}
	return out, err
}

// person resolves a user named on a record and checks they may do what the record says.
// role is how the record refers to them, e.g. "cashier" or "approver of the void".
func (c *check) person(users map[string]iamc.User, id, role, perm string) models.Person {
	u, ok := users[id]
	if !ok {
		c.flag(ExUnknownUser, "The record names a user the server doesn't know.", fmt.Sprintf("%s: user %s not found", role, id))
		return models.Person{ID: id, Name: "Unknown user"}
	}
	p := models.Person{ID: u.ID, Name: u.Name}
	switch {
	case !u.InBranch(c.src.BranchID):
		c.flag(ExUnknownUser, "The record names a user who isn't assigned to this branch.", fmt.Sprintf("%s: %s", role, u.Name))
	case perm != "" && !u.Has(perm):
		c.flag(ExUnauthorizedApproval, "A user acted without the permission for it.", fmt.Sprintf("%s: %s doesn't have %s", role, u.Name, perm))
	}
	return p
}

// insertOnce inserts a document keyed by the record id; a duplicate key means it was stored before.
func insertOnce[T any](ctx context.Context, r database.Repo[T], v T) (bool, error) {
	err := r.Insert(ctx, v)
	if database.IsDuplicate(err) {
		return false, nil
	}
	return err == nil, err
}

// errDuplicate aborts a transaction when the record turns out to be stored already.
var errDuplicate = fmt.Errorf("record already stored")
