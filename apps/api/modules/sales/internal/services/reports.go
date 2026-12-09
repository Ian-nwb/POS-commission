package services

import (
	"context"
	"fmt"
	"time"

	"go.mongodb.org/mongo-driver/v2/bson"

	"pos/api/internal/core/auth"
	"pos/api/internal/utils/apperror"
	"pos/api/internal/utils/export"
	"pos/api/internal/utils/report"
	"pos/api/modules/sales/internal/models"
)

// Cash reports. Shifts and cash movements are sales records, so these read them directly.
var cashReports = map[string]func(s *Service, ctx context.Context, q report.Query) (export.Table, error){
	"shifts":         (*Service).shiftsReport,
	"over-short":     (*Service).overShortReport,
	"cash-movements": (*Service).cashMovementsReport,
}

func (s *Service) Report(ctx context.Context, key string, q report.Query) (export.Table, error) {
	fn, ok := cashReports[key]
	if !ok {
		return export.Table{}, apperror.NotFound("Report")
	}
	return fn(s, ctx, q)
}

// reportScope builds the branch and time filter on field and starts the table. Dates are read in
// the branch's timezone, or the company's when the report covers several branches.
func (s *Service) reportScope(ctx context.Context, title, field string, q report.Query) (bson.M, export.Table, error) {
	f := bson.M{}
	if err := report.BranchFilter(ctx, f, "branch_id", q.Branch); err != nil {
		return nil, export.Table{}, err
	}
	c, err := s.org.Company(ctx)
	if err != nil {
		return nil, export.Table{}, err
	}
	loc, err := time.LoadLocation(c.Timezone)
	if err != nil {
		loc = time.UTC
	}
	branch := "Branches: all you can access"
	if id, err := bson.ObjectIDFromHex(q.Branch); err == nil {
		loc = s.branchZone(ctx, id)
		if bs, err := s.org.Branches(ctx, []string{q.Branch}); err == nil && len(bs) == 1 {
			branch = "Branch: " + bs[0].Name + " (" + bs[0].Code + ")"
		}
	}
	from, to, err := q.Range(loc)
	if err != nil {
		return nil, export.Table{}, err
	}
	f[field] = bson.M{"$gte": from, "$lt": to}
	if q.Register != "" {
		id, err := bson.ObjectIDFromHex(q.Register)
		if err != nil {
			return nil, export.Table{}, apperror.Field("register", "Unknown register.")
		}
		f["register_id"] = id
	}
	p, _ := auth.FromContext(ctx)
	t := export.Table{Title: title, Company: c.Name, Timezone: loc.String(), GeneratedBy: p.Name,
		Filters: []string{"Period: " + from.Format("02 Jan 2006") + " to " + to.AddDate(0, 0, -1).Format("02 Jan 2006"), branch}}
	return f, t, nil
}

func (s *Service) registerNames(ctx context.Context, ids []bson.ObjectID) map[bson.ObjectID]string {
	hex := make([]string, len(ids))
	for i, id := range ids {
		hex[i] = id.Hex()
	}
	out := map[bson.ObjectID]string{}
	if rs, err := s.org.Registers(ctx, hex); err == nil {
		for _, r := range rs {
			id, _ := bson.ObjectIDFromHex(r.ID)
			out[id] = r.Name + " (" + r.Code + ")"
		}
	}
	return out
}

// shiftReadings loads the shifts opened in the period with their readings.
func (s *Service) shiftReadings(ctx context.Context, q report.Query, title string) ([]models.Shift, map[string]int64, export.Table, error) {
	f, t, err := s.reportScope(ctx, title, "opened_at", q)
	if err != nil {
		return nil, nil, t, err
	}
	if q.Cashier != "" {
		f["cashier.id"] = q.Cashier
	}
	shifts, err := s.repo.Shifts.All(ctx, f, bson.D{{Key: "opened_at", Value: 1}})
	if err != nil {
		return nil, nil, t, err
	}
	expected := map[string]int64{}
	for _, sh := range shifts {
		r, err := s.reading(ctx, sh)
		if err != nil {
			return nil, nil, t, err
		}
		expected[sh.ID] = r.ExpectedCash
	}
	return shifts, expected, t, nil
}

func (s *Service) shiftsReport(ctx context.Context, q report.Query) (export.Table, error) {
	shifts, expected, t, err := s.shiftReadings(ctx, q, "Shift history")
	if err != nil {
		return t, err
	}
	ids := make([]bson.ObjectID, len(shifts))
	for i, sh := range shifts {
		ids[i] = sh.RegisterID
	}
	regs := s.registerNames(ctx, ids)
	t.Columns = []export.Column{{Header: "Opened", Width: 2}, {Header: "Closed", Width: 2}, {Header: "Register", Width: 2}, {Header: "Cashier", Width: 2},
		{Header: "Float", Right: true, Width: 2}, {Header: "Expected cash", Right: true, Width: 2}, {Header: "Counted", Right: true, Width: 2},
		{Header: "Over/short", Right: true, Width: 2}, {Header: "Signed off by", Width: 2}}
	for _, sh := range shifts {
		closed, counted, diff, by := "Open", "", "", ""
		if sh.Close != nil {
			closed, counted, diff = t.Time(sh.Close.At), money(sh.Close.CountedCash), money(sh.Close.CountedCash-expected[sh.ID])
			if sh.Close.ApprovedBy != nil {
				by = sh.Close.ApprovedBy.Name
			}
		}
		t.Rows = append(t.Rows, []string{t.Time(sh.OpenedAt), closed, regs[sh.RegisterID], sh.Cashier.Name, money(sh.OpeningFloat), money(expected[sh.ID]), counted, diff, by})
	}
	t.Notes = []string{"Expected cash is the float plus cash sales, cash in, less cash refunds, cash out and drops. Over/short is counted minus expected."}
	return t, nil
}

func (s *Service) overShortReport(ctx context.Context, q report.Query) (export.Table, error) {
	shifts, expected, t, err := s.shiftReadings(ctx, q, "Cash over/short by cashier")
	if err != nil {
		return t, err
	}
	type acc struct {
		name                     string
		shifts, overN, shortN    int64
		over, short, largestDiff int64
	}
	var order []string
	by := map[string]*acc{}
	for _, sh := range shifts {
		if sh.Close == nil {
			continue
		}
		a := by[sh.Cashier.ID]
		if a == nil {
			a = &acc{name: sh.Cashier.Name}
			by[sh.Cashier.ID] = a
			order = append(order, sh.Cashier.ID)
		}
		d := sh.Close.CountedCash - expected[sh.ID]
		a.shifts++
		switch {
		case d > 0:
			a.overN++
			a.over += d
		case d < 0:
			a.shortN++
			a.short += d
		}
		if abs(d) > abs(a.largestDiff) {
			a.largestDiff = d
		}
	}
	t.Columns = []export.Column{{Header: "Cashier", Width: 3}, {Header: "Closed shifts", Right: true}, {Header: "Over", Right: true},
		{Header: "Total over", Right: true, Width: 2}, {Header: "Short", Right: true}, {Header: "Total short", Right: true, Width: 2},
		{Header: "Net", Right: true, Width: 2}, {Header: "Largest difference", Right: true, Width: 2}}
	for _, id := range order {
		a := by[id]
		t.Rows = append(t.Rows, []string{a.name, fmt.Sprint(a.shifts), fmt.Sprint(a.overN), money(a.over), fmt.Sprint(a.shortN), money(a.short), money(a.over + a.short), money(a.largestDiff)})
	}
	t.Notes = []string{"Closed shifts opened in the period. A difference of zero counts as neither over nor short."}
	return t, nil
}

var movementLabel = map[string]string{models.CashIn: "Cash in", models.CashOut: "Cash out", models.CashDrop: "Drop"}

func (s *Service) cashMovementsReport(ctx context.Context, q report.Query) (export.Table, error) {
	f, t, err := s.reportScope(ctx, "Cash in, out and drops", "at", q)
	if err != nil {
		return t, err
	}
	if q.Cashier != "" {
		f["by.id"] = q.Cashier
	}
	moves, err := s.repo.CashMovements.All(ctx, f, bson.D{{Key: "at", Value: 1}})
	if err != nil {
		return t, err
	}
	ids := make([]bson.ObjectID, len(moves))
	for i, m := range moves {
		ids[i] = m.RegisterID
	}
	regs := s.registerNames(ctx, ids)
	t.Columns = []export.Column{{Header: "Date", Width: 2}, {Header: "Register", Width: 2}, {Header: "Type", Width: 1}, {Header: "By", Width: 2},
		{Header: "Reason", Width: 4}, {Header: "Amount", Right: true, Width: 2}}
	sums := map[string]int64{}
	for _, m := range moves {
		sums[m.Type] += m.Amount
		t.Rows = append(t.Rows, []string{t.Time(m.At), regs[m.RegisterID], movementLabel[m.Type], m.By.Name, m.Reason, money(m.Amount)})
	}
	t.Notes = []string{fmt.Sprintf("Cash in %s · Cash out %s · Drops %s", money(sums[models.CashIn]), money(sums[models.CashOut]), money(sums[models.CashDrop]))}
	return t, nil
}
