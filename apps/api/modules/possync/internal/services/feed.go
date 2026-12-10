package services

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"slices"
	"time"

	"go.mongodb.org/mongo-driver/v2/bson"

	"pos/api/internal/database"
	"pos/api/internal/utils/apperror"
	catc "pos/api/modules/catalog/contract"
	"pos/api/modules/possync/internal/models"
)

// FeedLimit is the most records of each large source in one page of changes.
const FeedLimit = 500

// FeedOverlap is how far back each new sync re-reads, so a change whose transaction committed
// after a later one was read is still delivered. Registers apply changes as upserts, so the
// repeats are harmless.
const FeedOverlap = 2 * time.Minute

// cursor is a register's position in each large source. Resume means the previous sync finished
// and the next one starts again, stepping back by FeedOverlap.
type cursor struct {
	Products   database.Key `json:"p"`
	Categories database.Key `json:"c"`
	Promos     database.Key `json:"m"`
	Stock      database.Key `json:"s"`
	Resume     bool         `json:"r,omitempty"`
}

func parseCursor(s string) (cursor, error) {
	var c cursor
	if s == "" {
		return c, nil
	}
	b, err := base64.RawURLEncoding.DecodeString(s)
	if err != nil || json.Unmarshal(b, &c) != nil {
		return c, apperror.Field("cursor", "Unknown sync position. Start a full resync.")
	}
	return c, nil
}

func (c cursor) String() string {
	b, _ := json.Marshal(c)
	return base64.RawURLEncoding.EncodeToString(b)
}

// from is where to read a source: just after the last record, or the overlap before it on a new sync.
func (c cursor) from(k database.Key) database.Key {
	if c.Resume && !k.At.IsZero() {
		return database.Key{At: k.At.Add(-FeedOverlap)}
	}
	return k
}

func later(a, b database.Key) database.Key {
	if b.At.After(a.At) || b.At.Equal(a.At) && b.ID > a.ID {
		return b
	}
	return a
}

type Product struct {
	ID         string    `json:"id"`
	SKU        string    `json:"sku"`
	Name       string    `json:"name"`
	CategoryID string    `json:"category_id"`
	Unit       string    `json:"unit"`
	Fractional bool      `json:"fractional"`
	Barcodes   []string  `json:"barcodes"`
	Price      int64     `json:"price"` // this branch's price
	TaxRateID  string    `json:"tax_rate_id"`
	TrackStock bool      `json:"track_stock"`
	Active     bool      `json:"active"`
	UpdatedAt  time.Time `json:"updated_at"`
}

type Category struct {
	ID     string `json:"id"`
	Name   string `json:"name"`
	Active bool   `json:"active"`
}

type Promo struct {
	ID          string    `json:"id"`
	Name        string    `json:"name"`
	Method      string    `json:"method"`
	Value       int64     `json:"value"`
	ProductIDs  []string  `json:"product_ids"`
	CategoryIDs []string  `json:"category_ids"`
	StartsAt    time.Time `json:"starts_at"`
	EndsAt      time.Time `json:"ends_at"`
	Active      bool      `json:"active"` // false when inactive or no longer for this branch
}

type Level struct {
	ProductID string    `json:"product_id"`
	Qty       int64     `json:"qty"`
	UpdatedAt time.Time `json:"updated_at"`
}

type TaxRate struct {
	ID     string `json:"id"`
	Name   string `json:"name"`
	RateBP int64  `json:"rate_bp"`
	Active bool   `json:"active"`
}

type PaymentMethod struct {
	ID                string `json:"id"`
	Name              string `json:"name"`
	Kind              string `json:"kind"`
	RequiresReference bool   `json:"requires_reference"`
	SortOrder         int    `json:"sort_order"`
	Active            bool   `json:"active"` // false when inactive or not offered in this branch
}

type DiscountType struct {
	ID                string `json:"id"`
	Name              string `json:"name"`
	Method            string `json:"method"`
	Value             int64  `json:"value"`
	Scope             string `json:"scope"`
	RequiresReference bool   `json:"requires_reference"`
	ReferenceLabel    string `json:"reference_label"`
	RequiresApproval  bool   `json:"requires_approval"`
	TaxExempt         bool   `json:"tax_exempt"`
	Active            bool   `json:"active"`
}

type User struct {
	ID          string   `json:"id"`
	Username    string   `json:"username"`
	Name        string   `json:"name"`
	Active      bool     `json:"active"`
	Permissions []string `json:"permissions"` // sales.* permissions only; "*" for the owner
	PINHash     string   `json:"pin_hash"`    // bcrypt, for manager approvals offline
}

type Setup struct {
	Company        any             `json:"company"`
	Branch         any             `json:"branch"`
	Register       any             `json:"register"`
	SalesSettings  any             `json:"sales_settings"`
	TaxRates       []TaxRate       `json:"tax_rates"`
	PaymentMethods []PaymentMethod `json:"payment_methods"`
	DiscountTypes  []DiscountType  `json:"discount_types"`
	Users          []User          `json:"users"`
	// shortcut: every account goes out on each sync; page them like products past a few thousand.
	Customers []Customer `json:"customers"` // accounts that can be charged; balances as of this sync
}

type Customer struct {
	ID          string `json:"id"`
	Name        string `json:"name"`
	TaxID       string `json:"tax_id"`
	Address     string `json:"address"`
	CreditLimit int64  `json:"credit_limit"`
	Balance     int64  `json:"balance"`
}

// Changes is one page of the change feed. The small sets in Setup are always sent whole.
type Changes struct {
	Cursor     string     `json:"cursor"`
	More       bool       `json:"more"` // call again with the cursor before treating the sync as done
	ServerTime time.Time  `json:"server_time"`
	Setup      Setup      `json:"setup"`
	Products   []Product  `json:"products"`
	Categories []Category `json:"categories"`
	Promos     []Promo    `json:"promos"`
	Stock      []Level    `json:"stock"`
}

func (s *Service) Changes(ctx context.Context, d models.Device, raw string) (Changes, error) {
	cur, err := parseCursor(raw)
	if err != nil {
		return Changes{}, err
	}
	branch := d.BranchID.Hex()
	out := Changes{ServerTime: now(), Products: []Product{}, Categories: []Category{}, Promos: []Promo{}, Stock: []Level{}}
	if out.Setup, err = s.setup(ctx, d); err != nil {
		return out, err
	}
	next := cursor{Products: cur.Products, Categories: cur.Categories, Promos: cur.Promos, Stock: cur.Stock}

	ps, err := s.catalog.ProductsSince(ctx, cur.from(cur.Products), FeedLimit)
	if err != nil {
		return out, err
	}
	for _, p := range ps {
		out.Products = append(out.Products, Product{ID: p.ID, SKU: p.SKU, Name: p.Name, CategoryID: p.CategoryID, Unit: p.Unit,
			Fractional: p.Fractional, Barcodes: p.Barcodes, Price: p.PriceFor(branch), TaxRateID: p.TaxRateID,
			TrackStock: p.TrackStock, Active: p.Active, UpdatedAt: p.UpdatedAt})
		next.Products = later(next.Products, database.Key{At: p.UpdatedAt, ID: p.ID})
	}
	cs, err := s.catalog.CategoriesSince(ctx, cur.from(cur.Categories), FeedLimit)
	if err != nil {
		return out, err
	}
	for _, c := range cs {
		out.Categories = append(out.Categories, Category{ID: c.ID, Name: c.Name, Active: c.Active})
		next.Categories = later(next.Categories, database.Key{At: c.UpdatedAt, ID: c.ID})
	}
	ms, err := s.catalog.PromosSince(ctx, cur.from(cur.Promos), FeedLimit)
	if err != nil {
		return out, err
	}
	for _, m := range ms {
		out.Promos = append(out.Promos, promoFor(m, branch))
		next.Promos = later(next.Promos, database.Key{At: m.UpdatedAt, ID: m.ID})
	}
	var ls int
	if s.inventory != nil {
		levels, err := s.inventory.StockSince(ctx, branch, cur.from(cur.Stock), FeedLimit)
		if err != nil {
			return out, err
		}
		ls = len(levels)
		for _, l := range levels {
			out.Stock = append(out.Stock, Level{ProductID: l.ProductID, Qty: l.Qty, UpdatedAt: l.UpdatedAt})
			next.Stock = later(next.Stock, database.Key{At: l.UpdatedAt, ID: l.ID})
		}
	}
	out.More = len(ps) == FeedLimit || len(cs) == FeedLimit || len(ms) == FeedLimit || ls == FeedLimit
	next.Resume = !out.More
	out.Cursor = next.String()

	t := now()
	_, err = s.repo.Devices.C.UpdateOne(ctx, bson.M{"_id": d.ID}, bson.M{"$set": bson.M{"last_seen_at": t, "last_pull_at": t, "stale_notified_at": nil}})
	return out, err
}

func promoFor(m catc.Promo, branch string) Promo {
	forBranch := len(m.BranchIDs) == 0 || slices.Contains(m.BranchIDs, branch)
	return Promo{ID: m.ID, Name: m.Name, Method: m.Method, Value: m.Value, ProductIDs: m.ProductIDs, CategoryIDs: m.CategoryIDs,
		StartsAt: m.StartsAt, EndsAt: m.EndsAt, Active: m.Active && forBranch}
}

func (s *Service) setup(ctx context.Context, d models.Device) (Setup, error) {
	var out Setup
	branch := d.BranchID.Hex()
	c, err := s.org.Company(ctx)
	if err != nil {
		return out, err
	}
	out.Company = map[string]any{"name": c.Name, "legal_name": c.LegalName, "tax_id": c.TaxID, "address": c.Address, "phone": c.Phone,
		"email": c.Email, "currency": c.Currency, "tax_inclusive": c.TaxInclusive, "receipt": map[string]any{
			"header": c.Receipt.Header, "footer": c.Receipt.Footer, "paper_width": c.Receipt.PaperWidth, "show_tax_breakdown": c.Receipt.ShowTaxBreakdown}}
	bs, err := s.org.Branches(ctx, []string{branch})
	if err != nil || len(bs) != 1 {
		return out, err
	}
	out.Branch = map[string]any{"id": bs[0].ID, "code": bs[0].Code, "name": bs[0].Name, "timezone": bs[0].Timezone}
	regs, err := s.org.Registers(ctx, []string{d.RegisterID.Hex()})
	if err != nil || len(regs) != 1 {
		return out, err
	}
	prefix := bs[0].Code + "-" + regs[0].Code + "-"
	lastSale, lastReturn, err := s.sales.LastNumbers(ctx, regs[0].ID, prefix, prefix+"R")
	if err != nil {
		return out, err
	}
	out.Register = map[string]any{"id": regs[0].ID, "code": regs[0].Code, "name": regs[0].Name, "device_id": d.ID.Hex(),
		"last_sale_seq": lastSale, "last_return_seq": lastReturn}
	st, err := s.sales.Settings(ctx)
	if err != nil {
		return out, err
	}
	out.SalesSettings = map[string]any{"over_short_threshold": st.OverShortThreshold}
	// Empty lists go out as [] so the register never sees null.
	out.TaxRates, out.PaymentMethods, out.DiscountTypes, out.Users, out.Customers = []TaxRate{}, []PaymentMethod{}, []DiscountType{}, []User{}, []Customer{}

	rates, err := s.org.TaxRates(ctx)
	if err != nil {
		return out, err
	}
	for _, r := range rates {
		out.TaxRates = append(out.TaxRates, TaxRate{ID: r.ID, Name: r.Name, RateBP: r.RateBP, Active: r.Active})
	}
	methods, err := s.org.PaymentMethods(ctx)
	if err != nil {
		return out, err
	}
	for _, m := range methods {
		out.PaymentMethods = append(out.PaymentMethods, PaymentMethod{ID: m.ID, Name: m.Name, Kind: m.Kind, RequiresReference: m.RequiresReference,
			SortOrder: m.SortOrder, Active: m.Active && m.AvailableIn(branch)})
	}
	ds, err := s.org.DiscountTypes(ctx)
	if err != nil {
		return out, err
	}
	for _, t := range ds {
		out.DiscountTypes = append(out.DiscountTypes, DiscountType{ID: t.ID, Name: t.Name, Method: t.Method, Value: t.Value, Scope: t.Scope,
			RequiresReference: t.RequiresReference, ReferenceLabel: t.ReferenceLabel, RequiresApproval: t.RequiresApproval,
			TaxExempt: t.TaxExempt, Active: t.Active})
	}
	users, err := s.iam.BranchUsers(ctx, branch)
	if err != nil {
		return out, err
	}
	for _, u := range users {
		perms := []string{}
		for _, p := range u.Permissions {
			if p == "*" || len(p) > 6 && p[:6] == "sales." {
				perms = append(perms, p)
			}
		}
		out.Users = append(out.Users, User{ID: u.ID, Username: u.Username, Name: u.Name, Active: u.Active, Permissions: perms, PINHash: u.PINHash})
	}
	if s.customers != nil {
		accounts, err := s.customers.Accounts(ctx)
		if err != nil {
			return out, err
		}
		for _, a := range accounts {
			out.Customers = append(out.Customers, Customer{ID: a.ID, Name: a.Name, TaxID: a.TaxID, Address: a.Address, CreditLimit: a.CreditLimit, Balance: a.Balance})
		}
	}
	return out, nil
}
