package services

import (
	"context"
	"slices"
	"time"

	"go.mongodb.org/mongo-driver/v2/bson"

	"pos/api/internal/utils/apperror"
	orgc "pos/api/modules/org/contract"
	"pos/api/modules/sales/internal/dto"
	"pos/api/modules/sales/internal/models"
)

// tally adds amounts per payment method, keeping first-seen order.
type tally []dto.MethodTotal

func (t *tally) add(p models.Payment, amount int64) {
	for i := range *t {
		if (*t)[i].Name == p.Name {
			(*t)[i].Count++
			(*t)[i].Amount += amount
			return
		}
	}
	*t = append(*t, dto.MethodTotal{Name: p.Name, Kind: p.Kind, Count: 1, Amount: amount})
}

func (t *tally) merge(o []dto.MethodTotal) {
	for _, m := range o {
		i := slices.IndexFunc(*t, func(x dto.MethodTotal) bool { return x.Name == m.Name })
		if i < 0 {
			*t = append(*t, m)
			continue
		}
		(*t)[i].Count += m.Count
		(*t)[i].Amount += m.Amount
	}
}

// reading totals a shift from its sales, returns and cash movements.
func (s *Service) reading(ctx context.Context, sh models.Shift) (dto.Reading, error) {
	r := dto.Reading{Kind: "X", OpeningFloat: sh.OpeningFloat, Payments: []dto.MethodTotal{}, Refunds: []dto.MethodTotal{}}
	sales, err := s.repo.Sales.All(ctx, bson.M{"shift_id": sh.ID}, nil)
	if err != nil {
		return r, err
	}
	returns, err := s.repo.Returns.All(ctx, bson.M{"shift_id": sh.ID}, nil)
	if err != nil {
		return r, err
	}
	moves, err := s.repo.CashMovements.All(ctx, bson.M{"shift_id": sh.ID}, nil)
	if err != nil {
		return r, err
	}
	pays, refunds := tally{}, tally{}
	cash := sh.OpeningFloat
	for _, sale := range sales {
		if sale.Status == models.StatusVoided {
			r.VoidCount++
			r.VoidTotal += sale.Total
			continue
		}
		r.SalesCount++
		r.Gross += sale.Subtotal
		r.Exempted += sale.Exempted
		r.Discounts += sale.Discount
		r.Tax += sale.Tax
		r.Rounding += sale.Rounding
		r.NetSales += sale.Total
		change := sale.Change
		for _, p := range sale.Payments {
			amount := p.Amount
			if p.Kind == orgc.PaymentKindCash {
				amount -= change // change comes out of the cash tendered
				change = 0
				cash += amount
			}
			pays.add(p, amount)
		}
	}
	for _, ret := range returns {
		r.ReturnCount++
		r.RefundTotal += ret.RefundTotal
		for _, p := range ret.Refunds {
			refunds.add(p, p.Amount)
			if p.Kind == orgc.PaymentKindCash {
				cash -= p.Amount
			}
		}
	}
	for _, m := range moves {
		switch m.Type {
		case models.CashIn:
			r.CashIn += m.Amount
			cash += m.Amount
		case models.CashOut:
			r.CashOut += m.Amount
			cash -= m.Amount
		case models.CashDrop:
			r.Drops += m.Amount
			cash -= m.Amount
		}
	}
	r.Payments, r.Refunds, r.ExpectedCash = pays, refunds, cash
	if sh.Close != nil {
		r.Kind = "Z"
		counted, diff := sh.Close.CountedCash, sh.Close.CountedCash-cash
		r.CountedCash, r.OverShort = &counted, &diff
	}
	if regs, err := s.org.Registers(ctx, []string{sh.RegisterID.Hex()}); err == nil && len(regs) == 1 {
		r.RegisterName = regs[0].Name + " (" + regs[0].Code + ")"
	}
	return r, nil
}

func (s *Service) shiftInBranch(ctx context.Context, id string) (models.Shift, error) {
	sh, err := s.repo.Shifts.Get(ctx, bson.M{"_id": id, "branch_id": branchOf(ctx)})
	if err != nil {
		return sh, apperror.NotFound("Shift")
	}
	return sh, nil
}

type ShiftDetail struct {
	Shift     models.Shift          `json:"shift"`
	Reading   dto.Reading           `json:"reading"`
	Movements []models.CashMovement `json:"cash_movements"`
}

func (s *Service) Shift(ctx context.Context, id string) (ShiftDetail, error) {
	sh, err := s.shiftInBranch(ctx, id)
	if err != nil {
		return ShiftDetail{}, err
	}
	r, err := s.reading(ctx, sh)
	if err != nil {
		return ShiftDetail{}, err
	}
	moves, err := s.repo.CashMovements.All(ctx, bson.M{"shift_id": sh.ID}, bson.D{{Key: "at", Value: 1}})
	return ShiftDetail{Shift: sh, Reading: r, Movements: moves}, err
}

// dayRange is the UTC range of a YYYY-MM-DD business date in the branch's timezone.
func dayRange(date string, loc *time.Location) (time.Time, time.Time, error) {
	d, err := time.ParseInLocation(time.DateOnly, date, loc)
	if err != nil {
		return d, d, apperror.Field("date", "Enter a date as YYYY-MM-DD.")
	}
	return d.UTC(), d.AddDate(0, 0, 1).UTC(), nil
}

func (s *Service) DaySummary(ctx context.Context, date string) (dto.DaySummary, error) {
	branch := branchOf(ctx)
	from, to, err := dayRange(date, s.branchZone(ctx, branch))
	if err != nil {
		return dto.DaySummary{}, err
	}
	shifts, err := s.repo.Shifts.All(ctx, bson.M{"branch_id": branch, "opened_at": bson.M{"$gte": from, "$lt": to}}, bson.D{{Key: "opened_at", Value: 1}})
	if err != nil {
		return dto.DaySummary{}, err
	}
	out := dto.DaySummary{Date: date, Shifts: []dto.DayShift{}, Payments: []dto.MethodTotal{}}
	pays := tally{}
	for _, sh := range shifts {
		r, err := s.reading(ctx, sh)
		if err != nil {
			return out, err
		}
		ds := dto.DayShift{ShiftID: sh.ID, Register: r.RegisterName, Cashier: sh.Cashier.Name, OpenedAt: sh.OpenedAt, Status: sh.Status,
			NetSales: r.NetSales, ExpectedCash: r.ExpectedCash, CountedCash: r.CountedCash, OverShort: r.OverShort}
		if sh.Close != nil {
			ds.ClosedAt = &sh.Close.At
			out.OverShort += *r.OverShort
		} else {
			out.OpenShifts++
		}
		out.Shifts = append(out.Shifts, ds)
		out.SalesCount += r.SalesCount
		out.NetSales += r.NetSales
		out.Tax += r.Tax
		out.Discounts += r.Discounts
		out.VoidCount += r.VoidCount
		out.VoidTotal += r.VoidTotal
		out.ReturnCount += r.ReturnCount
		out.RefundTotal += r.RefundTotal
		pays.merge(r.Payments)
	}
	out.Payments = pays
	return out, nil
}
