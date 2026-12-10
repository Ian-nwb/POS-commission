package services

import (
	"context"
	"errors"
	"fmt"

	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"

	"pos/api/internal/database"
	"pos/api/internal/utils/units"
	"pos/api/modules/sales/contract"
	"pos/api/modules/sales/internal/dto"
	"pos/api/modules/sales/internal/models"
	"pos/posengine"
)

func (s *Service) ingestVoid(ctx context.Context, src contract.Source, rec contract.Record) (contract.Result, error) {
	var in dto.Void
	if err := decode(rec, &in); err != nil {
		return s.unreadable(ctx, src, rec, err)
	}
	sale, err := s.repo.Sales.Get(ctx, bson.M{"_id": in.SaleID})
	if database.IsNotFound(err) {
		return result(rec, contract.Retry, "the sale hasn't been received yet"), nil
	}
	if err != nil {
		return contract.Result{}, err
	}
	if sale.Void != nil && sale.Void.ID == rec.ID {
		return result(rec, contract.Duplicate, ""), nil
	}
	c := newCheck(src, rec.Type, rec.ID, sale.Number)
	users, err := s.people(ctx, in.By, in.ApprovedBy)
	if err != nil {
		return contract.Result{}, err
	}
	by := c.person(users, in.By, "voided by", PermSell)
	approver := c.person(users, in.ApprovedBy, "void approver", PermVoid)

	returned := false
	for _, l := range sale.Lines {
		returned = returned || l.ReturnedQty > 0
	}
	switch {
	case sale.Void != nil:
		c.flag(ExVoidConflict, "The sale was voided twice; the second void was not applied.", fmt.Sprintf("already voided by %s", sale.Void.By.Name))
	case returned:
		c.flag(ExVoidConflict, "The sale has returns, so the void was not applied. Review it with the cashier.", "")
	}
	if c.has(ExVoidConflict) {
		err = s.db.Tx(ctx, func(ctx context.Context) error { return s.saveChecks(ctx, c) })
		return result(rec, contract.Accepted, "stored as a sync exception"), err
	}

	void := models.Void{ID: rec.ID, At: in.At.UTC(), By: by, ApprovedBy: approver, Reason: in.Reason, ReceivedAt: src.ReceivedAt}
	c.approve(models.ApproveVoid, approver, sale.Cashier, sale.Total, in.Reason)
	err = s.db.Tx(ctx, func(ctx context.Context) error {
		res, err := s.repo.Sales.C.UpdateOne(ctx, bson.M{"_id": sale.ID, "void": nil}, bson.M{
			"$set":      bson.M{"void": void, "status": models.StatusVoided, "updated_at": src.ReceivedAt},
			"$addToSet": bson.M{"exception_codes": bson.M{"$each": c.codes()}},
		})
		if err != nil {
			return err
		}
		if res.MatchedCount == 0 {
			return errDuplicate // voided concurrently
		}
		if err := s.saveChecks(ctx, c); err != nil {
			return err
		}
		return s.bus.Publish(ctx, contract.EventSaleVoided, contract.SaleVoided{SaleID: sale.ID, Number: sale.Number,
			BranchID: sale.BranchID.Hex(), Lines: stockLines(sale.Lines, nil), Account: account(sale.Customer, charged(sale.Payments), void.At)})
	})
	if errors.Is(err, errDuplicate) {
		return result(rec, contract.Duplicate, ""), nil
	}
	return result(rec, contract.Accepted, ""), err
}

func (s *Service) ingestReturn(ctx context.Context, src contract.Source, rec contract.Record) (contract.Result, error) {
	if dup, err := exists(ctx, s.repo.Returns.C, rec.ID); err != nil || dup {
		return result(rec, contract.Duplicate, ""), err
	}
	var in dto.Return
	if err := decode(rec, &in); err != nil {
		return s.unreadable(ctx, src, rec, err)
	}
	sale, err := s.repo.Sales.Get(ctx, bson.M{"_id": in.SaleID})
	if database.IsNotFound(err) {
		return result(rec, contract.Retry, "the original sale hasn't been received yet"), nil
	}
	if err != nil {
		return contract.Result{}, err
	}
	c := newCheck(src, rec.Type, rec.ID, in.Number)
	users, err := s.people(ctx, in.CashierID, in.ApprovedBy)
	if err != nil {
		return contract.Result{}, err
	}
	cashier := c.person(users, in.CashierID, "cashier", PermSell)
	approver := c.person(users, in.ApprovedBy, "return approver", PermReturn)
	if sale.Status == models.StatusVoided {
		c.flag(ExOverReturn, "Goods were returned beyond what the sale allows.", "the original sale was voided")
	}

	ret := models.Return{ID: rec.ID, Number: in.Number, BranchID: c.branch, RegisterID: c.register, DeviceID: src.DeviceID,
		ShiftID: in.ShiftID, SaleID: sale.ID, SaleNumber: sale.Number, ExchangeSaleID: in.ExchangeSaleID, Cashier: cashier,
		ApprovedBy: approver, Reason: in.Reason, RefundTotal: in.RefundTotal, At: in.At.UTC(), ReceivedAt: src.ReceivedAt}
	returned := map[int]int64{}
	var lineRefunds int64
	for i, l := range in.Lines {
		where := fmt.Sprintf("Return line %d", i+1)
		lineRefunds += l.Refund
		if l.Line >= len(sale.Lines) {
			c.flag(ExOverReturn, "Goods were returned beyond what the sale allows.", where+": the sale has no such line")
			continue
		}
		sl := sale.Lines[l.Line]
		ret.Lines = append(ret.Lines, models.ReturnLine{Line: l.Line, ProductID: sl.ProductID, SKU: sl.SKU, Name: sl.Name,
			Unit: sl.Unit, Qty: l.Qty, Refund: l.Refund, Restock: l.Restock})
		before := sl.ReturnedQty + returned[l.Line]
		returned[l.Line] += l.Qty
		want, err := posengine.RefundShare(sl.Total, sl.Qty, before, l.Qty)
		if err != nil {
			c.flag(ExOverReturn, "Goods were returned beyond what the sale allows.",
				fmt.Sprintf("%s (%s): returning %s of %s sold, %s already returned", where, sl.SKU, units.FormatQty(l.Qty), units.FormatQty(sl.Qty), units.FormatQty(before)))
			continue
		}
		if want != l.Refund {
			c.flag(ExRefundMismatch, "The refund doesn't match what the server computes from the sale.",
				fmt.Sprintf("%s (%s): refunded %s, expected %s", where, sl.SKU, units.FormatMoney(l.Refund), units.FormatMoney(want)))
		}
	}

	methods, err := s.org.PaymentMethods(ctx)
	if err != nil {
		return contract.Result{}, err
	}
	var refunded int64
	for _, p := range in.Refunds {
		pay := models.Payment{MethodID: p.MethodID, Name: "Unknown method", Amount: p.Amount, Reference: p.Reference}
		for _, m := range methods {
			if m.ID == p.MethodID {
				pay.Name, pay.Kind = m.Name, m.Kind
			}
		}
		refunded += p.Amount
		ret.Refunds = append(ret.Refunds, pay)
	}
	credited := charged(ret.Refunds)
	if credited > 0 && (sale.Customer == nil || sale.Customer.ID == "") {
		c.flag(ExRefundMismatch, "The refund doesn't match what the server computes from the sale.", "refunded to an account, but the sale wasn't charged to one")
	}
	if lineRefunds != in.RefundTotal || (refunded != in.RefundTotal && in.ExchangeSaleID == "") {
		c.flag(ExRefundMismatch, "The refund doesn't match what the server computes from the sale.",
			fmt.Sprintf("lines %s, refund total %s, paid out %s", units.FormatMoney(lineRefunds), units.FormatMoney(in.RefundTotal), units.FormatMoney(refunded)))
	}
	c.approve(models.ApproveReturn, approver, cashier, in.RefundTotal, fmt.Sprintf("Sale %s: %s", sale.Number, in.Reason))
	ret.ExceptionCode = c.codes()

	err = s.db.Tx(ctx, func(ctx context.Context) error {
		ok, err := insertOnce(ctx, s.repo.Returns, ret)
		if err != nil {
			return err
		}
		if !ok {
			return errDuplicate
		}
		inc := bson.M{}
		for line, q := range returned {
			inc[fmt.Sprintf("lines.%d.returned_qty", line)] = q
		}
		if len(inc) > 0 {
			if _, err := s.repo.Sales.C.UpdateOne(ctx, bson.M{"_id": sale.ID}, bson.M{"$inc": inc, "$set": bson.M{"updated_at": src.ReceivedAt}}); err != nil {
				return err
			}
		}
		if err := s.saveChecks(ctx, c); err != nil {
			return err
		}
		var restock []contract.StockLine
		for _, l := range ret.Lines {
			if l.Restock {
				restock = append(restock, contract.StockLine{ProductID: l.ProductID, Qty: l.Qty})
			}
		}
		return s.bus.Publish(ctx, contract.EventReturnProcessed, contract.ReturnProcessed{ReturnID: ret.ID, Number: ret.Number,
			SaleID: sale.ID, BranchID: src.BranchID, Lines: restock, Account: account(sale.Customer, credited, ret.At)})
	})
	if errors.Is(err, errDuplicate) {
		return result(rec, contract.Duplicate, ""), nil
	}
	return result(rec, contract.Accepted, ""), err
}

func (s *Service) ingestShiftOpen(ctx context.Context, src contract.Source, rec contract.Record) (contract.Result, error) {
	if dup, err := exists(ctx, s.repo.Shifts.C, rec.ID); err != nil || dup {
		return result(rec, contract.Duplicate, ""), err
	}
	var in dto.ShiftOpen
	if err := decode(rec, &in); err != nil {
		return s.unreadable(ctx, src, rec, err)
	}
	c := newCheck(src, rec.Type, rec.ID, "")
	users, err := s.people(ctx, in.CashierID)
	if err != nil {
		return contract.Result{}, err
	}
	shift := models.Shift{ID: rec.ID, BranchID: c.branch, RegisterID: c.register, DeviceID: src.DeviceID,
		Cashier: c.person(users, in.CashierID, "cashier", PermSell), OpenedAt: in.OpenedAt.UTC(), OpeningFloat: in.OpeningFloat,
		Status: models.StatusOpen, ReceivedAt: src.ReceivedAt}
	if n, err := s.repo.Shifts.C.CountDocuments(ctx, bson.M{"register_id": c.register, "status": models.StatusOpen}); err != nil {
		return contract.Result{}, err
	} else if n > 0 {
		c.flag(ExShiftConflict, "A shift was opened while another shift on this register was still open.", "")
	}
	err = s.db.Tx(ctx, func(ctx context.Context) error {
		ok, err := insertOnce(ctx, s.repo.Shifts, shift)
		if err != nil {
			return err
		}
		if !ok {
			return errDuplicate
		}
		return s.saveChecks(ctx, c)
	})
	if errors.Is(err, errDuplicate) {
		return result(rec, contract.Duplicate, ""), nil
	}
	return result(rec, contract.Accepted, ""), err
}

func (s *Service) ingestShiftClose(ctx context.Context, src contract.Source, rec contract.Record) (contract.Result, error) {
	var in dto.ShiftClose
	if err := decode(rec, &in); err != nil {
		return s.unreadable(ctx, src, rec, err)
	}
	shift, err := s.repo.Shifts.Get(ctx, bson.M{"_id": in.ShiftID})
	if database.IsNotFound(err) {
		return result(rec, contract.Retry, "the shift hasn't been received yet"), nil
	}
	if err != nil {
		return contract.Result{}, err
	}
	if shift.Close != nil {
		if shift.Close.ID != rec.ID {
			c := newCheck(src, rec.Type, rec.ID, "")
			c.flag(ExShiftConflict, "The shift was closed twice; the second close was not applied.", "")
			err = s.db.Tx(ctx, func(ctx context.Context) error { return s.saveChecks(ctx, c) })
			return result(rec, contract.Accepted, "stored as a sync exception"), err
		}
		return result(rec, contract.Duplicate, ""), nil
	}
	if have, err := s.shiftRecords(ctx, shift.ID); err != nil {
		return contract.Result{}, err
	} else if have < in.Records {
		return result(rec, contract.Retry, fmt.Sprintf("waiting for %d more records of the shift", in.Records-have)), nil
	}
	c := newCheck(src, rec.Type, rec.ID, "")
	ids := []string{in.ClosedBy}
	if in.ApprovedBy != "" {
		ids = append(ids, in.ApprovedBy)
	}
	users, err := s.people(ctx, ids...)
	if err != nil {
		return contract.Result{}, err
	}
	cl := models.ShiftClose{ID: rec.ID, At: in.ClosedAt.UTC(), By: c.person(users, in.ClosedBy, "closed by", PermSell),
		CountedCash: in.CountedCash, Note: in.Note, ReceivedAt: src.ReceivedAt}
	var counted int64
	for _, d := range in.Denominations {
		cl.Denominations = append(cl.Denominations, models.Denomination{Value: d.Value, Count: d.Count})
		counted += d.Value * d.Count
	}
	if len(in.Denominations) > 0 && counted != in.CountedCash {
		c.flag(ExCashCountMismatch, "The counted cash doesn't match the denominations entered.",
			fmt.Sprintf("denominations add up to %s, counted cash %s", units.FormatMoney(counted), units.FormatMoney(in.CountedCash)))
	}
	r, err := s.reading(ctx, shift)
	if err != nil {
		return contract.Result{}, err
	}
	diff := in.CountedCash - r.ExpectedCash
	settings, err := s.Settings(ctx)
	if err != nil {
		return contract.Result{}, err
	}
	if in.ApprovedBy != "" {
		p := c.person(users, in.ApprovedBy, "over/short approver", PermShiftApprove)
		cl.ApprovedBy = &p
		c.approve(models.ApproveOverShort, p, shift.Cashier, diff, in.Note)
	} else if abs(diff) > settings.OverShortThreshold {
		c.flag(ExOverShortUnapproved, "The cash difference at close is above the limit and wasn't signed off by a manager.",
			fmt.Sprintf("expected %s, counted %s", units.FormatMoney(r.ExpectedCash), units.FormatMoney(in.CountedCash)))
	}
	err = s.db.Tx(ctx, func(ctx context.Context) error {
		res, err := s.repo.Shifts.C.UpdateOne(ctx, bson.M{"_id": shift.ID, "close": nil},
			bson.M{"$set": bson.M{"close": cl, "status": models.StatusClosed}})
		if err != nil {
			return err
		}
		if res.MatchedCount == 0 {
			return errDuplicate
		}
		if err := s.saveChecks(ctx, c); err != nil {
			return err
		}
		return s.bus.Publish(ctx, contract.EventShiftClosed, contract.ShiftClosed{ShiftID: shift.ID, BranchID: src.BranchID, RegisterID: src.RegisterID})
	})
	if errors.Is(err, errDuplicate) {
		return result(rec, contract.Duplicate, ""), nil
	}
	return result(rec, contract.Accepted, ""), err
}

func (s *Service) ingestCashMovement(ctx context.Context, src contract.Source, rec contract.Record) (contract.Result, error) {
	if dup, err := exists(ctx, s.repo.CashMovements.C, rec.ID); err != nil || dup {
		return result(rec, contract.Duplicate, ""), err
	}
	var in dto.CashMovement
	if err := decode(rec, &in); err != nil {
		return s.unreadable(ctx, src, rec, err)
	}
	c := newCheck(src, rec.Type, rec.ID, "")
	users, err := s.people(ctx, in.By)
	if err != nil {
		return contract.Result{}, err
	}
	m := models.CashMovement{ID: rec.ID, BranchID: c.branch, RegisterID: c.register, ShiftID: in.ShiftID, Type: in.Type,
		Amount: in.Amount, Reason: in.Reason, By: c.person(users, in.By, "cash movement by", PermSell), At: in.At.UTC(), ReceivedAt: src.ReceivedAt}
	err = s.db.Tx(ctx, func(ctx context.Context) error {
		ok, err := insertOnce(ctx, s.repo.CashMovements, m)
		if err != nil {
			return err
		}
		if !ok {
			return errDuplicate
		}
		return s.saveChecks(ctx, c)
	})
	if errors.Is(err, errDuplicate) {
		return result(rec, contract.Duplicate, ""), nil
	}
	return result(rec, contract.Accepted, ""), err
}

// shiftRecords counts the sales, voids, returns and cash movements of a shift the server has.
func (s *Service) shiftRecords(ctx context.Context, shiftID string) (int64, error) {
	var n int64
	for _, q := range []struct {
		c *mongo.Collection
		f bson.M
	}{
		{s.repo.Sales.C, bson.M{"shift_id": shiftID}},
		{s.repo.Sales.C, bson.M{"shift_id": shiftID, "void": bson.M{"$ne": nil}}},
		{s.repo.Returns.C, bson.M{"shift_id": shiftID}},
		{s.repo.CashMovements.C, bson.M{"shift_id": shiftID}},
	} {
		c, err := q.c.CountDocuments(ctx, q.f)
		if err != nil {
			return 0, err
		}
		n += c
	}
	return n, nil
}

func abs(v int64) int64 {
	if v < 0 {
		return -v
	}
	return v
}
