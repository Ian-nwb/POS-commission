package services

import (
	"context"
	"fmt"
	"strings"
	"time"

	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo/options"

	"pos/api/internal/core/audit"
	"pos/api/internal/core/auth"
	"pos/api/internal/core/events"
	"pos/api/internal/database"
	"pos/api/internal/utils/apperror"
	"pos/api/internal/utils/export"
	"pos/api/internal/utils/units"
	catc "pos/api/modules/catalog/contract"
	"pos/api/modules/inventory/contract"
	"pos/api/modules/inventory/internal/dto"
	"pos/api/modules/inventory/internal/models"
	"pos/api/modules/inventory/internal/repositories"
	orgc "pos/api/modules/org/contract"
)

const EventStockReceived = "inventory.stock_received"

type Service struct {
	db      *database.DB
	repo    *repositories.Repositories
	audit   *audit.Recorder
	bus     *events.Bus
	catalog catc.Reader
	org     orgc.Reader
}

func New(db *database.DB, repo *repositories.Repositories, a *audit.Recorder, bus *events.Bus, cat catc.Reader, org orgc.Reader) *Service {
	return &Service{db: db, repo: repo, audit: a, bus: bus, catalog: cat, org: org}
}

func now() time.Time { return time.Now().UTC() }

func branchOf(ctx context.Context) bson.ObjectID {
	id, _ := bson.ObjectIDFromHex(auth.BranchFrom(ctx)) // set and checked by the BranchScope middleware
	return id
}

func who(ctx context.Context) (id, name string) {
	p, _ := auth.FromContext(ctx)
	return p.UserID, p.Name
}

func (s *Service) Seed(ctx context.Context) error {
	if err := s.repo.EnsureSettings(ctx, models.Settings{ID: models.SettingsID, AdjustmentApprovalThreshold: 50000, UpdatedAt: now()}); err != nil {
		return err
	}
	return s.backfillLastSold(ctx)
}

// backfillLastSold fills last_sold_at from the ledger on stock rows written before the field
// existed. Afterwards every row has the field, so this finds nothing to do.
func (s *Service) backfillLastSold(ctx context.Context) error {
	n, err := s.repo.Stock.C.CountDocuments(ctx, bson.M{"last_sold_at": bson.M{"$exists": false}})
	if err != nil || n == 0 {
		return err
	}
	sold, err := s.lastSold(ctx, bson.M{})
	if err != nil {
		return err
	}
	for k, at := range sold {
		if _, err := s.repo.Stock.C.UpdateOne(ctx, bson.M{"branch_id": k[0], "product_id": k[1], "last_sold_at": bson.M{"$exists": false}},
			bson.M{"$set": bson.M{"last_sold_at": at}}); err != nil {
			return err
		}
	}
	_, err = s.repo.Stock.C.UpdateMany(ctx, bson.M{"last_sold_at": bson.M{"$exists": false}}, bson.M{"$set": bson.M{"last_sold_at": nil}})
	return err
}

// nextNumber returns the next document number for this branch, e.g. SI-000042. Call it inside the transaction.
func (s *Service) nextNumber(ctx context.Context, prefix string, branch bson.ObjectID) (string, error) {
	n, err := database.NextSeq(ctx, s.repo.Counters, prefix+":"+branch.Hex())
	return fmt.Sprintf("%s-%06d", prefix, n), err
}

// move is one stock change. Cost is set for incoming stock with a known cost (stock in, opening)
// and updates the moving average; otherwise the current average cost is used.
type move struct {
	ProductID bson.ObjectID
	Qty       int64
	Cost      *int64
}

type ref struct {
	Type string
	ID   string // the source document: an ObjectID hex, or a sale/return UUID from a register
	No   string
	Note string
}

// post applies moves to a branch's stock and writes the ledger. It must run inside a transaction:
// concurrent changes to the same stock row then conflict and are retried by the driver.
// It returns the unit cost used for each move.
func (s *Service) post(ctx context.Context, branch bson.ObjectID, r ref, moves []move) ([]int64, error) {
	uid, uname := who(ctx)
	t := now()
	costs := make([]int64, len(moves))
	var low []models.Stock
	for i, m := range moves {
		cur, err := s.repo.Stock.Get(ctx, bson.M{"branch_id": branch, "product_id": m.ProductID})
		if err != nil && !database.IsNotFound(err) {
			return nil, err
		}
		qty, avg := cur.Qty+m.Qty, cur.AvgCost
		cost := avg
		if m.Cost != nil {
			cost = *m.Cost
			if m.Qty > 0 {
				avg = units.AvgCost(cur.Qty, cur.AvgCost, m.Qty, cost)
			}
		}
		costs[i] = cost
		if rp := cur.ReorderPoint; rp > 0 && cur.Qty > rp && qty <= rp {
			low = append(low, models.Stock{ProductID: m.ProductID, Qty: qty, ReorderPoint: rp})
		}
		set := bson.M{"qty": qty, "avg_cost": avg, "updated_at": t}
		onInsert := bson.M{"_id": bson.NewObjectID(), "reorder_point": 0, "reorder_qty": 0, "location": ""}
		if r.Type == models.MoveSale {
			set["last_sold_at"] = t
		} else {
			onInsert["last_sold_at"] = nil
		}
		if _, err := s.repo.Stock.C.UpdateOne(ctx, bson.M{"branch_id": branch, "product_id": m.ProductID},
			bson.M{"$set": set, "$setOnInsert": onInsert}, options.UpdateOne().SetUpsert(true)); err != nil {
			return nil, err
		}
		if err := s.repo.Ledger.Insert(ctx, models.Movement{ID: bson.NewObjectID(), BranchID: branch, ProductID: m.ProductID,
			Type: r.Type, Qty: m.Qty, QtyAfter: qty, UnitCost: cost, AvgAfter: avg, RefID: r.ID, RefNo: r.No, Note: r.Note,
			UserID: uid, UserName: uname, At: t}); err != nil {
			return nil, err
		}
	}
	return costs, s.stockLow(ctx, branch, low)
}

// stockLow raises an event for each product that just dropped to its reorder point.
func (s *Service) stockLow(ctx context.Context, branch bson.ObjectID, low []models.Stock) error {
	if len(low) == 0 {
		return nil
	}
	ids := make([]string, len(low))
	for i, l := range low {
		ids[i] = l.ProductID.Hex()
	}
	ps, err := s.catalog.Products(ctx, ids)
	if err != nil {
		return err
	}
	byID := map[string]catc.Product{}
	for _, p := range ps {
		byID[p.ID] = p
	}
	for _, l := range low {
		p := byID[l.ProductID.Hex()]
		if err := s.bus.Publish(ctx, contract.EventStockLow, contract.StockLow{BranchID: branch.Hex(), ProductID: l.ProductID.Hex(),
			SKU: p.SKU, Name: p.Name, Unit: p.Unit, Qty: l.Qty, ReorderPoint: l.ReorderPoint}); err != nil {
			return err
		}
	}
	return nil
}

// products loads catalog products for document lines and checks each is active, tracks stock,
// and (for whole-unit products) has a whole quantity. field is the JSON array name for errors.
func (s *Service) products(ctx context.Context, field string, ids []string, qtys []int64) (map[string]catc.Product, error) {
	ps, err := s.catalog.Products(ctx, ids)
	if err != nil {
		return nil, err
	}
	byID := make(map[string]catc.Product, len(ps))
	for _, p := range ps {
		byID[p.ID] = p
	}
	fields := map[string]string{}
	for i, id := range ids {
		p, ok := byID[id]
		switch {
		case !ok:
			fields[fmt.Sprintf("%s[%d].product_id", field, i)] = "Unknown product."
		case !p.Active:
			fields[fmt.Sprintf("%s[%d].product_id", field, i)] = p.Name + " is archived."
		case !p.TrackStock:
			fields[fmt.Sprintf("%s[%d].product_id", field, i)] = p.Name + " doesn't track stock."
		case qtys != nil && !p.Fractional && qtys[i]%units.QtyScale != 0:
			fields[fmt.Sprintf("%s[%d].qty", field, i)] = p.Name + " is counted in whole units."
		}
	}
	if len(fields) > 0 {
		return nil, apperror.Validation(fields)
	}
	return byID, nil
}

func line(p catc.Product, qty, cost int64) models.Line {
	id, _ := bson.ObjectIDFromHex(p.ID)
	return models.Line{ProductID: id, SKU: p.SKU, Name: p.Name, Unit: p.Unit, Qty: qty, UnitCost: cost}
}

// docTable starts a PDF/CSV table for this branch with the company header filled in.
func (s *Service) docTable(ctx context.Context, title string, branch bson.ObjectID) (export.Table, error) {
	c, err := s.org.Company(ctx)
	if err != nil {
		return export.Table{}, err
	}
	bs, err := s.org.Branches(ctx, []string{branch.Hex()})
	if err != nil {
		return export.Table{}, err
	}
	_, name := who(ctx)
	t := export.Table{Title: title, Company: c.Name, Timezone: c.Timezone, GeneratedBy: name}
	if len(bs) == 1 {
		t.Company += " · " + bs[0].Name + " (" + bs[0].Code + ")"
		if bs[0].Timezone != "" {
			t.Timezone = bs[0].Timezone
		}
	}
	return t, nil
}

// ---- Suppliers ----

func (s *Service) Suppliers(ctx context.Context, q string) ([]models.Supplier, error) {
	return s.repo.Suppliers.All(ctx, database.Search(q, "name", "contact_person"), bson.D{{Key: "name", Value: 1}})
}

func (s *Service) SaveSupplier(ctx context.Context, id *bson.ObjectID, in dto.Supplier) (models.Supplier, error) {
	t := now()
	v := models.Supplier{ID: bson.NewObjectID(), CreatedAt: t}
	var before *models.Supplier
	if id != nil {
		cur, err := s.repo.Suppliers.ByID(ctx, *id)
		if database.IsNotFound(err) {
			return v, apperror.NotFound("Supplier")
		}
		if err != nil {
			return v, err
		}
		before, v = &cur, cur
	}
	v.Name, v.ContactPerson, v.Phone = strings.TrimSpace(in.Name), in.ContactPerson, in.Phone
	v.Email, v.Address, v.TaxID, v.Active, v.UpdatedAt = in.Email, in.Address, in.TaxID, in.Active, t
	action := "inventory.supplier.create"
	if id != nil {
		action = "inventory.supplier.update"
	}
	err := s.db.Tx(ctx, func(ctx context.Context) error {
		if id == nil {
			if err := s.repo.Suppliers.Insert(ctx, v); err != nil {
				return err
			}
		} else if err := s.repo.Suppliers.Replace(ctx, v.ID, v); err != nil {
			return err
		}
		return s.audit.Record(ctx, action, "supplier", v.ID.Hex(), before, v)
	})
	if database.IsDuplicate(err) {
		return v, apperror.Field("name", "A supplier with this name already exists.")
	}
	return v, err
}

// ---- Settings ----

func (s *Service) Settings(ctx context.Context) (models.Settings, error) {
	return s.repo.Settings.Get(ctx, bson.M{"_id": models.SettingsID})
}

func (s *Service) UpdateSettings(ctx context.Context, in dto.Settings) (models.Settings, error) {
	before, err := s.Settings(ctx)
	if err != nil {
		return before, err
	}
	after := before
	after.AdjustmentApprovalThreshold, after.UpdatedAt = in.AdjustmentApprovalThreshold, now()
	return after, s.db.Tx(ctx, func(ctx context.Context) error {
		if err := s.repo.Settings.Replace(ctx, models.SettingsID, after); err != nil {
			return err
		}
		return s.audit.Record(ctx, "inventory.settings.update", "settings", models.SettingsID, before, after)
	})
}
