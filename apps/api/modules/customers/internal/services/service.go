package services

import (
	"context"
	"strings"
	"time"

	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"

	"pos/api/internal/core/audit"
	"pos/api/internal/core/auth"
	"pos/api/internal/core/events"
	"pos/api/internal/database"
	"pos/api/internal/utils/apperror"
	"pos/api/internal/utils/export"
	"pos/api/internal/utils/pagination"
	"pos/api/internal/utils/units"
	"pos/api/modules/customers/contract"
	"pos/api/modules/customers/internal/dto"
	"pos/api/modules/customers/internal/models"
	"pos/api/modules/customers/internal/repositories"
	orgc "pos/api/modules/org/contract"
	salc "pos/api/modules/sales/contract"
)

type Service struct {
	db    *database.DB
	repo  *repositories.Repositories
	audit *audit.Recorder
	org   orgc.Reader
}

func New(db *database.DB, repo *repositories.Repositories, a *audit.Recorder, org orgc.Reader) *Service {
	return &Service{db: db, repo: repo, audit: a, org: org}
}

func now() time.Time { return time.Now().UTC() }

func (s *Service) Customers(ctx context.Context, p pagination.Params, owing bool) (pagination.List[models.Customer], error) {
	f := database.Search(p.Q, "name", "phone", "tax_id")
	if owing {
		f["balance"] = bson.M{"$ne": 0}
	}
	items, total, err := s.repo.Customers.Page(ctx, f, p, map[string]string{"name": "name", "balance": "balance", "credit_limit": "credit_limit"},
		bson.D{{Key: "name", Value: 1}})
	return pagination.NewList(items, p, total), err
}

func (s *Service) Customer(ctx context.Context, id bson.ObjectID) (models.Customer, error) {
	v, err := s.repo.Customers.ByID(ctx, id)
	if database.IsNotFound(err) {
		return v, apperror.NotFound("Customer")
	}
	return v, err
}

// SaveCustomer creates a customer (id nil) or edits one; the balance only changes through entries.
func (s *Service) SaveCustomer(ctx context.Context, id *bson.ObjectID, in dto.Customer) (models.Customer, error) {
	t := now()
	v := models.Customer{ID: bson.NewObjectID(), CreatedAt: t}
	var before *models.Customer
	if id != nil {
		cur, err := s.Customer(ctx, *id)
		if err != nil {
			return v, err
		}
		before, v = &cur, cur
	}
	v.Name, v.Phone, v.Email, v.Address, v.TaxID = strings.TrimSpace(in.Name), strings.TrimSpace(in.Phone), in.Email, strings.TrimSpace(in.Address), strings.TrimSpace(in.TaxID)
	v.CreditLimit, v.Note, v.Active, v.UpdatedAt = in.CreditLimit, strings.TrimSpace(in.Note), in.Active, t
	action := "customers.customer.create"
	if id != nil {
		action = "customers.customer.update"
	}
	err := s.db.Tx(ctx, func(ctx context.Context) error {
		if id == nil {
			if err := s.repo.Customers.Insert(ctx, v); err != nil {
				return err
			}
		} else if _, err := s.repo.Customers.C.UpdateOne(ctx, bson.M{"_id": v.ID}, bson.M{"$set": bson.M{"name": v.Name, "phone": v.Phone,
			"email": v.Email, "address": v.Address, "tax_id": v.TaxID, "credit_limit": v.CreditLimit, "note": v.Note, "active": v.Active,
			"updated_at": t}}); err != nil { // $set, not replace: an entry may be moving the balance at the same time
			return err
		}
		return s.audit.Record(ctx, action, "customer", v.ID.Hex(), before, v)
	})
	if database.IsDuplicate(err) {
		return v, apperror.Field("name", "Another customer already has this name. Add a detail to tell them apart, e.g. the town.")
	}
	return v, err
}

// post adds an entry and moves the customer's balance; it must run inside a transaction.
// A second entry for the same source and type is ignored, so a repeated event posts once.
func (s *Service) post(ctx context.Context, e models.Entry) error {
	if n, err := s.repo.Entries.C.CountDocuments(ctx, bson.M{"type": e.Type, "ref_id": e.RefID}); err != nil || n > 0 {
		return err
	}
	var c models.Customer
	err := s.repo.Customers.C.FindOneAndUpdate(ctx, bson.M{"_id": e.CustomerID}, bson.M{"$inc": bson.M{"balance": e.Amount}, "$set": bson.M{"updated_at": now()}},
		options.FindOneAndUpdate().SetReturnDocument(options.After)).Decode(&c)
	if err != nil {
		return err
	}
	e.ID = bson.NewObjectID()
	return s.repo.Entries.Insert(ctx, e)
}

// Entries lists newest first, each with the balance after it in date order, so a sale synced
// late still lands where it happened (posting order would show balances that jump around).
func (s *Service) Entries(ctx context.Context, id bson.ObjectID, p pagination.Params) (pagination.List[models.Entry], error) {
	items, total, err := s.repo.Entries.Page(ctx, bson.M{"customer_id": id}, p, nil, bson.D{{Key: "at", Value: -1}, {Key: "_id", Value: -1}})
	if err != nil || len(items) == 0 {
		return pagination.NewList(items, p, total), err
	}
	top := items[0]
	cur, err := s.repo.Entries.C.Aggregate(ctx, mongo.Pipeline{
		{{Key: "$match", Value: bson.M{"customer_id": id, "$or": bson.A{bson.M{"at": bson.M{"$lt": top.At}}, bson.M{"at": top.At, "_id": bson.M{"$lte": top.ID}}}}}},
		{{Key: "$group", Value: bson.M{"_id": nil, "sum": bson.M{"$sum": "$amount"}}}},
	})
	if err != nil {
		return pagination.List[models.Entry]{}, err
	}
	var sum []struct {
		Sum int64 `bson:"sum"`
	}
	if err := cur.All(ctx, &sum); err != nil || len(sum) == 0 {
		return pagination.List[models.Entry]{}, err
	}
	bal := sum[0].Sum
	for i := range items {
		items[i].BalanceAfter = bal
		bal -= items[i].Amount
	}
	return pagination.NewList(items, p, total), nil
}

// RecordPayment takes money received from a customer against what they owe, in the request's branch.
func (s *Service) RecordPayment(ctx context.Context, id bson.ObjectID, in dto.Payment) (models.Entry, error) {
	c, err := s.Customer(ctx, id)
	if err != nil {
		return models.Entry{}, err
	}
	methods, err := s.org.PaymentMethods(ctx)
	if err != nil {
		return models.Entry{}, err
	}
	var method *orgc.PaymentMethod
	for i, m := range methods {
		if m.ID == in.MethodID && m.Active && m.Kind != orgc.PaymentKindAccount {
			method = &methods[i]
		}
	}
	if method == nil {
		return models.Entry{}, apperror.Field("method_id", "Choose how the customer paid.")
	}
	if method.RequiresReference && strings.TrimSpace(in.Reference) == "" {
		return models.Entry{}, apperror.Field("reference", "Enter the "+method.Name+" reference number.")
	}
	branch, _ := bson.ObjectIDFromHex(auth.BranchFrom(ctx))
	p, _ := auth.FromContext(ctx)
	e := models.Entry{CustomerID: c.ID, BranchID: branch, Type: models.EntryPayment, Amount: -in.Amount, Method: method.Name,
		Reference: strings.TrimSpace(in.Reference), Note: strings.TrimSpace(in.Note), UserName: p.Name, At: now()}
	e.RefID = bson.NewObjectID().Hex()
	err = s.db.Tx(ctx, func(ctx context.Context) error {
		if err := s.post(ctx, e); err != nil {
			return err
		}
		saved, err := s.repo.Entries.Get(ctx, bson.M{"type": e.Type, "ref_id": e.RefID})
		if err != nil {
			return err
		}
		e = saved
		return s.audit.Record(ctx, "customers.payment.record", "customer", c.ID.Hex(), nil, e)
	})
	return e, err
}

// ---- Events from sales ----

func (s *Service) Subscribe(bus *events.Bus) {
	bus.Subscribe(salc.EventSaleCompleted, "customers", decode(func(ctx context.Context, e salc.SaleCompleted) error {
		return s.fromSale(ctx, e.Account, models.EntryCharge, e.SaleID, e.Number, e.BranchID, 1)
	}))
	bus.Subscribe(salc.EventSaleVoided, "customers", decode(func(ctx context.Context, e salc.SaleVoided) error {
		return s.fromSale(ctx, e.Account, models.EntryVoid, e.SaleID, e.Number, e.BranchID, -1)
	}))
	bus.Subscribe(salc.EventReturnProcessed, "customers", decode(func(ctx context.Context, e salc.ReturnProcessed) error {
		return s.fromSale(ctx, e.Account, models.EntryReturn, e.ReturnID, e.Number, e.BranchID, -1)
	}))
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

// fromSale posts a register's charge (sign 1) or credit (sign -1). Events without an account, or
// for a customer that doesn't exist, change nothing; sales flags those as sync exceptions.
func (s *Service) fromSale(ctx context.Context, a salc.Account, kind, refID, refNo, branchHex string, sign int64) error {
	cid, err := bson.ObjectIDFromHex(a.CustomerID)
	if a.Amount == 0 || err != nil {
		return nil
	}
	if _, err := s.repo.Customers.ByID(ctx, cid); database.IsNotFound(err) {
		return nil
	} else if err != nil {
		return err
	}
	branch, _ := bson.ObjectIDFromHex(branchHex)
	return s.post(ctx, models.Entry{CustomerID: cid, BranchID: branch, Type: kind, Amount: sign * a.Amount, RefID: refID, RefNo: refNo, At: a.At})
}

// ---- Contract ----

type reader struct{ s *Service }

func (s *Service) Reader() contract.Reader { return reader{s} }

func (r reader) Accounts(ctx context.Context) ([]contract.Account, error) {
	cs, err := r.s.repo.Customers.All(ctx, bson.M{"active": true, "credit_limit": bson.M{"$gt": 0}}, bson.D{{Key: "name", Value: 1}})
	out := make([]contract.Account, len(cs))
	for i, c := range cs {
		out[i] = contract.Account{ID: c.ID.Hex(), Name: c.Name, TaxID: c.TaxID, Address: c.Address, CreditLimit: c.CreditLimit, Balance: c.Balance}
	}
	return out, err
}

// ---- Statement ----

var entryLabels = map[string]string{models.EntryCharge: "Charge", models.EntryVoid: "Void", models.EntryReturn: "Return", models.EntryPayment: "Payment"}

// StatementTable lists every entry, oldest first, with the running balance.
// shortcut: the whole history in one document; add a date range when statements run to many pages.
func (s *Service) StatementTable(ctx context.Context, id bson.ObjectID) (export.Table, error) {
	c, err := s.Customer(ctx, id)
	if err != nil {
		return export.Table{}, err
	}
	co, err := s.org.Company(ctx)
	if err != nil {
		return export.Table{}, err
	}
	p, _ := auth.FromContext(ctx)
	t := export.Table{Title: "Statement of account", Company: co.Name, Timezone: co.Timezone, GeneratedBy: p.Name}
	t.Filters = []string{"Customer: " + c.Name}
	if c.Address != "" {
		t.Filters = append(t.Filters, "Address: "+c.Address)
	}
	if c.TaxID != "" {
		t.Filters = append(t.Filters, "Tax ID: "+c.TaxID)
	}
	t.Filters = append(t.Filters, "Credit limit: "+units.FormatMoney(c.CreditLimit))
	es, err := s.repo.Entries.All(ctx, bson.M{"customer_id": c.ID}, bson.D{{Key: "at", Value: 1}, {Key: "_id", Value: 1}})
	if err != nil {
		return t, err
	}
	t.Columns = []export.Column{{Header: "Date", Width: 3}, {Header: "Type", Width: 2}, {Header: "Document", Width: 3}, {Header: "Details", Width: 4},
		{Header: "Charges", Right: true, Width: 2}, {Header: "Payments and credits", Right: true, Width: 3}, {Header: "Balance", Right: true, Width: 2}}
	var bal int64
	for _, e := range es {
		bal += e.Amount // running in date order, which a late-synced sale can change
		charge, credit := "", ""
		if e.Amount > 0 {
			charge = units.FormatMoney(e.Amount)
		} else {
			credit = units.FormatMoney(-e.Amount)
		}
		details := strings.TrimSpace(strings.Join([]string{e.Method, e.Reference, e.Note}, " "))
		t.Rows = append(t.Rows, []string{t.Time(e.At), entryLabels[e.Type], e.RefNo, details, charge, credit, units.FormatMoney(bal)})
	}
	t.Notes = []string{"Balance due: " + units.FormatMoney(c.Balance)}
	return t, nil
}
