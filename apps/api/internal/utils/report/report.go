// Package report holds what every report shares: the filter query, the date range and the
// branches a report may cover.
package report

import (
	"context"
	"slices"
	"time"

	"go.mongodb.org/mongo-driver/v2/bson"

	"pos/api/internal/core/auth"
	"pos/api/internal/utils/apperror"
)

const dateLayout = "2006-01-02"

// MaxDays is the longest date range one report covers.
const MaxDays = 366

// Query is the filter set reports accept. Dates are local calendar dates (YYYY-MM-DD), inclusive.
// Empty Branch means every branch the user can access.
type Query struct {
	From, To string
	Branch   string
	Register string
	Cashier  string
	Category string
	Group    string // how to group, where a report offers a choice
	Days     int    // look-back window, where a report has one
}

// Range checks the dates and returns them as day bounds in loc: [from 00:00, the day after to 00:00).
func (q Query) Range(loc *time.Location) (time.Time, time.Time, error) {
	from, err := time.ParseInLocation(dateLayout, q.From, loc)
	if err != nil {
		return from, from, apperror.Field("from", "Enter a start date.")
	}
	to, err := time.ParseInLocation(dateLayout, q.To, loc)
	if err != nil {
		return from, from, apperror.Field("to", "Enter an end date.")
	}
	if to.Before(from) {
		return from, to, apperror.Field("to", "The end date is before the start date.")
	}
	if to.Sub(from) > MaxDays*24*time.Hour {
		return from, to, apperror.Field("to", "A report covers at most a year.")
	}
	return from, to.AddDate(0, 0, 1), nil
}

// Previous is the period of the same length just before this one.
func (q Query) Previous() Query {
	from, _ := time.Parse(dateLayout, q.From)
	to, _ := time.Parse(dateLayout, q.To)
	days := int(to.Sub(from).Hours()/24) + 1
	p := q
	p.From, p.To = from.AddDate(0, 0, -days).Format(dateLayout), from.AddDate(0, 0, -1).Format(dateLayout)
	return p
}

// Date formats a time as the local calendar date reports group by.
func Date(t time.Time, loc *time.Location) string { return t.In(loc).Format(dateLayout) }

// Branches resolves the branches a report covers. A requested branch must be one the caller may
// access. With no branch requested, all is true for users who see every branch; otherwise ids
// lists their branches.
func Branches(ctx context.Context, requested string) (ids []bson.ObjectID, all bool, err error) {
	p, _ := auth.FromContext(ctx)
	if requested != "" {
		id, err := bson.ObjectIDFromHex(requested)
		if err != nil || !p.CanAccessBranch(requested) {
			return nil, false, apperror.Forbidden("You don't have access to this branch.")
		}
		return []bson.ObjectID{id}, false, nil
	}
	if p.AllBranches {
		return nil, true, nil
	}
	for _, b := range p.BranchIDs {
		if id, err := bson.ObjectIDFromHex(b); err == nil {
			ids = append(ids, id)
		}
	}
	return ids, false, nil
}

// BranchFilter adds the branch condition to f under field.
func BranchFilter(ctx context.Context, f bson.M, field, requested string) error {
	ids, all, err := Branches(ctx, requested)
	if err != nil || all {
		return err
	}
	if ids == nil {
		ids = []bson.ObjectID{}
	}
	f[field] = bson.M{"$in": ids}
	return nil
}

// Percent formats part/whole as a percentage with one decimal, or "" when whole is 0.
func Percent(part, whole int64) string {
	if whole == 0 {
		return ""
	}
	bp := part * 10000 / whole // basis points, truncated toward zero
	sign := ""
	if bp < 0 {
		sign, bp = "-", -bp
	}
	return sign + itoa(bp/100) + "." + itoa(bp%100/10) + "%"
}

func itoa(n int64) string {
	if n == 0 {
		return "0"
	}
	var b []byte
	for ; n > 0; n /= 10 {
		b = append(b, byte('0'+n%10))
	}
	slices.Reverse(b)
	return string(b)
}
