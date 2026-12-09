// Package services keeps the reporting read models up to date from sales events and answers
// report queries from them.
package services

import (
	"context"
	"errors"
	"log/slog"
	"strconv"
	"strings"
	"sync"
	"time"

	"go.mongodb.org/mongo-driver/v2/bson"

	"pos/api/internal/core/auth"
	"pos/api/internal/core/events"
	"pos/api/internal/database"
	"pos/api/internal/utils/export"
	catc "pos/api/modules/catalog/contract"
	invc "pos/api/modules/inventory/contract"
	orgc "pos/api/modules/org/contract"
	"pos/api/modules/reporting/internal/models"
	"pos/api/modules/reporting/internal/repositories"
	salc "pos/api/modules/sales/contract"
)

type Service struct {
	db        *database.DB
	repo      *repositories.Repositories
	log       *slog.Logger
	sales     salc.Facts
	inventory invc.Reader // nil when the inventory module is disabled
	catalog   catc.Reader
	org       orgc.Reader
	zones     sync.Map // branch id -> *time.Location
}

func New(db *database.DB, repo *repositories.Repositories, log *slog.Logger, sales salc.Facts, inv invc.Reader, cat catc.Reader, org orgc.Reader) *Service {
	return &Service{db: db, repo: repo, log: log, sales: sales, inventory: inv, catalog: cat, org: org}
}

const consumer = "reporting"

// errNotYet makes the outbox retry: the record this event depends on isn't in the reports yet.
var errNotYet = errors.New("the sale isn't in the reports yet")

// Subscribe follows sales into the read models. With inventory on, a sale is reported once its
// cost is known (inventory.sale_costed); without it, straight from sales.sale_completed.
func (s *Service) Subscribe(bus *events.Bus) {
	if s.inventory != nil {
		bus.Subscribe(invc.EventSaleCosted, consumer, decode(func(ctx context.Context, e invc.SaleCosted) error {
			return s.saleCompleted(ctx, e.SaleID, e.Costs)
		}))
	} else {
		bus.Subscribe(salc.EventSaleCompleted, consumer, decode(func(ctx context.Context, e salc.SaleCompleted) error {
			return s.saleCompleted(ctx, e.SaleID, nil)
		}))
	}
	bus.Subscribe(salc.EventSaleVoided, consumer, decode(s.saleVoided))
	bus.Subscribe(salc.EventReturnProcessed, consumer, decode(s.returnProcessed))
}

func decode[T any](fn func(context.Context, T) error) events.Handler {
	return func(ctx context.Context, raw bson.Raw) error {
		var v T
		if err := bson.Unmarshal(raw, &v); err != nil {
			return err
		}
		return fn(ctx, v)
	}
}

// zone is the branch's timezone, which decides the calendar day a record belongs to.
func (s *Service) zone(ctx context.Context, branch bson.ObjectID) (*time.Location, error) {
	if loc, ok := s.zones.Load(branch); ok {
		return loc.(*time.Location), nil
	}
	bs, err := s.org.Branches(ctx, []string{branch.Hex()})
	if err != nil {
		return nil, err
	}
	loc := time.UTC
	if len(bs) == 1 {
		if l, err := time.LoadLocation(bs[0].Timezone); err == nil {
			loc = l
		}
	}
	s.zones.Store(branch, loc)
	return loc, nil
}

func (s *Service) saleCompleted(ctx context.Context, saleID string, costs map[string]int64) error {
	fs, err := s.sales.Sales(ctx, []string{saleID})
	if err != nil || len(fs) == 0 {
		return err
	}
	loc, err := s.zone(ctx, fs[0].BranchID)
	if err != nil {
		return err
	}
	d, lines := projectSale(fs[0], costs, loc)
	return s.repo.Save(ctx, []models.Doc{d}, lines)
}

func (s *Service) saleVoided(ctx context.Context, e salc.SaleVoided) error {
	fs, err := s.sales.Sales(ctx, []string{e.SaleID})
	if err != nil || len(fs) == 0 || fs[0].Void == nil {
		return err
	}
	v := fs[0].Void
	res, err := s.repo.Docs.C.UpdateOne(ctx, bson.M{"_id": e.SaleID}, bson.M{"$set": bson.M{"voided": true,
		"void": models.Void{At: v.At, By: v.By.Name, ApprovedBy: v.ApprovedBy.Name, Reason: v.Reason}}})
	if err != nil {
		return err
	}
	if res.MatchedCount == 0 {
		return errNotYet
	}
	_, err = s.repo.Lines.C.UpdateMany(ctx, bson.M{"doc_id": e.SaleID}, bson.M{"$set": bson.M{"voided": true}})
	return err
}

func (s *Service) returnProcessed(ctx context.Context, e salc.ReturnProcessed) error {
	fs, err := s.sales.Returns(ctx, []string{e.ReturnID})
	if err != nil || len(fs) == 0 {
		return err
	}
	orig, err := s.saleLines(ctx, []string{fs[0].SaleID})
	if err != nil {
		return err
	}
	if orig[fs[0].SaleID] == nil {
		return errNotYet
	}
	loc, err := s.zone(ctx, fs[0].BranchID)
	if err != nil {
		return err
	}
	d, lines := projectReturn(fs[0], orig[fs[0].SaleID], loc)
	return s.repo.Save(ctx, []models.Doc{d}, lines)
}

// saleLines loads reported sale lines by sale id and line index.
func (s *Service) saleLines(ctx context.Context, saleIDs []string) (map[string]map[int]models.Line, error) {
	ls, err := s.repo.Lines.All(ctx, bson.M{"doc_id": bson.M{"$in": saleIDs}, "kind": models.KindSale}, nil)
	out := map[string]map[int]models.Line{}
	for _, l := range ls {
		i, _ := strconv.Atoi(l.ID[strings.LastIndex(l.ID, ":")+1:])
		if out[l.DocID] == nil {
			out[l.DocID] = map[int]models.Line{}
		}
		out[l.DocID][i] = l
	}
	return out, err
}

const rebuildBatch = 500

// Rebuild clears the read models and projects every sale and return again. Safe to run while
// the API runs: every write is an idempotent upsert, so live events and the rebuild agree.
func (s *Service) Rebuild(ctx context.Context) (sales, returns int, err error) {
	if _, err := s.repo.Docs.C.DeleteMany(ctx, bson.M{}); err != nil {
		return 0, 0, err
	}
	if _, err := s.repo.Lines.C.DeleteMany(ctx, bson.M{}); err != nil {
		return 0, 0, err
	}
	for after := ""; ; {
		fs, err := s.sales.SalesAfter(ctx, after, rebuildBatch)
		if err != nil || len(fs) == 0 {
			if err != nil {
				return sales, returns, err
			}
			break
		}
		ids := make([]string, len(fs))
		for i, f := range fs {
			ids[i] = f.ID
		}
		costs := map[string]map[string]int64{}
		if s.inventory != nil {
			if costs, err = s.inventory.SaleCosts(ctx, ids); err != nil {
				return sales, returns, err
			}
		}
		var docs []models.Doc
		var lines []models.Line
		for _, f := range fs {
			loc, err := s.zone(ctx, f.BranchID)
			if err != nil {
				return sales, returns, err
			}
			d, ls := projectSale(f, costs[f.ID], loc)
			docs, lines = append(docs, d), append(lines, ls...)
		}
		if err := s.repo.Save(ctx, docs, lines); err != nil {
			return sales, returns, err
		}
		sales += len(fs)
		after = fs[len(fs)-1].ID
	}
	for after := ""; ; {
		fs, err := s.sales.ReturnsAfter(ctx, after, rebuildBatch)
		if err != nil || len(fs) == 0 {
			return sales, returns, err
		}
		ids := make([]string, len(fs))
		for i, f := range fs {
			ids[i] = f.SaleID
		}
		orig, err := s.saleLines(ctx, ids)
		if err != nil {
			return sales, returns, err
		}
		var docs []models.Doc
		var lines []models.Line
		for _, f := range fs {
			loc, err := s.zone(ctx, f.BranchID)
			if err != nil {
				return sales, returns, err
			}
			d, ls := projectReturn(f, orig[f.SaleID], loc)
			docs, lines = append(docs, d), append(lines, ls...)
		}
		if err := s.repo.Save(ctx, docs, lines); err != nil {
			return sales, returns, err
		}
		returns += len(fs)
		after = fs[len(fs)-1].ID
	}
}

// table starts a report: company, generating user, and the period and branch it covers.
func (s *Service) table(ctx context.Context, title string, filters ...string) (export.Table, error) {
	c, err := s.org.Company(ctx)
	if err != nil {
		return export.Table{}, err
	}
	p, _ := auth.FromContext(ctx)
	return export.Table{Title: title, Company: c.Name, Timezone: c.Timezone, GeneratedBy: p.Name, Filters: filters}, nil
}
