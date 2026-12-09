package services

import (
	"context"
	"time"

	"go.mongodb.org/mongo-driver/v2/bson"

	"pos/api/internal/utils/report"
	"pos/api/modules/reporting/internal/dto"
	"pos/api/modules/reporting/internal/repositories"
)

func figures(t totals) dto.Figures {
	f := dto.Figures{Sales: t.Sales, Net: t.Net, Total: t.Total, Profit: t.Net - t.Cost}
	if t.Sales > 0 {
		f.Avg = (t.Total - t.Refunds) / t.Sales
	}
	return f
}

// Dashboard is today at a glance: sales against yesterday, per branch, the last 14 days and
// the shifts open now. "Today" is the date in the branch's timezone, or the company's for all branches.
func (s *Service) Dashboard(ctx context.Context, branch string) (dto.Dashboard, error) {
	c, err := s.org.Company(ctx)
	if err != nil {
		return dto.Dashboard{}, err
	}
	loc, _ := time.LoadLocation(c.Timezone)
	if loc == nil {
		loc = time.UTC
	}
	if id, err := bson.ObjectIDFromHex(branch); err == nil {
		if loc, err = s.zone(ctx, id); err != nil {
			return dto.Dashboard{}, err
		}
	}
	now := time.Now().In(loc)
	today, yesterday, first := report.Date(now, loc), report.Date(now.AddDate(0, 0, -1), loc), report.Date(now.AddDate(0, 0, -13), loc)
	f := bson.M{"date": bson.M{"$gte": first, "$lte": today}, "voided": false}
	if err := report.BranchFilter(ctx, f, "branch_id", branch); err != nil {
		return dto.Dashboard{}, err
	}
	d := dto.Dashboard{Date: today, Branches: []dto.BranchDay{}, Days: []dto.Day{}, OpenShifts: []dto.OpenShift{}}
	days, err := s.sum(ctx, false, f, group("$date", nil, nil, false), nil)
	if err != nil {
		return d, err
	}
	byDate := map[string]totals{}
	for _, r := range days {
		byDate[r.key()] = r
	}
	for i := 13; i >= 0; i-- {
		date := report.Date(now.AddDate(0, 0, -i), loc)
		d.Days = append(d.Days, dto.Day{Date: date, Figures: figures(byDate[date])})
	}
	d.Today, d.Yesterday = figures(byDate[today]), figures(byDate[yesterday])

	f["date"] = today
	rows, err := s.sum(ctx, false, f, group("$branch_id", nil, nil, false), bson.D{{Key: "net", Value: -1}})
	if err != nil {
		return d, err
	}
	ids := make([]bson.ObjectID, len(rows))
	for i, r := range rows {
		ids[i] = r.Key.ObjectID()
	}
	names := s.branchNames(ctx, ids)
	for _, r := range rows {
		d.Branches = append(d.Branches, dto.BranchDay{BranchID: r.Key.ObjectID().Hex(), Branch: names[r.Key.ObjectID()], Figures: figures(r)})
	}

	bids, all, err := report.Branches(ctx, branch)
	if err != nil {
		return d, err
	}
	var hex []string
	if !all {
		hex = make([]string, len(bids))
		for i, id := range bids {
			hex[i] = id.Hex()
		}
	}
	shifts, err := s.sales.OpenShiftsIn(ctx, hex)
	if err != nil {
		return d, err
	}
	regIDs := make([]string, len(shifts))
	brIDs := make([]bson.ObjectID, len(shifts))
	for i, sh := range shifts {
		regIDs[i] = sh.RegisterID
		brIDs[i], _ = bson.ObjectIDFromHex(sh.BranchID)
	}
	regs, err := s.org.Registers(ctx, regIDs)
	if err != nil {
		return d, err
	}
	regName := map[string]string{}
	for _, r := range regs {
		regName[r.ID] = r.Name + " (" + r.Code + ")"
	}
	brName := s.branchNames(ctx, brIDs)
	for i, sh := range shifts {
		d.OpenShifts = append(d.OpenShifts, dto.OpenShift{Branch: brName[brIDs[i]], Register: regName[sh.RegisterID], Cashier: sh.CashierName, OpenedAt: sh.OpenedAt})
	}
	return d, nil
}

// Cashiers lists the people who have sales or returns in the reports, for the cashier filter.
func (s *Service) Cashiers(ctx context.Context, branch string) ([]dto.Cashier, error) {
	f := bson.M{}
	if err := report.BranchFilter(ctx, f, "branch_id", branch); err != nil {
		return nil, err
	}
	return repositories.Aggregate[dto.Cashier](ctx, s.repo.Docs.C, bson.A{bson.M{"$match": f},
		bson.M{"$group": bson.M{"_id": "$cashier.id", "name": bson.M{"$last": "$cashier.name"}}}, bson.M{"$sort": bson.M{"name": 1}}})
}
