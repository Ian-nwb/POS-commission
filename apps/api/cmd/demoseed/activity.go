package main

// Sample history for an installation that demoseed has filled: promos, a transfer, adjustments,
// a stock count, restocking, reorder levels, and weeks of register shifts with sales, voids,
// returns and safe drops. Sales go through the register sync API exactly as a counter PC sends
// them, priced by the shared engine, so stock, cash and reports all reconcile.

import (
	crand "crypto/rand"
	"fmt"
	"log"
	mrand "math/rand/v2"
	"net/url"
	"sort"
	"strings"
	"sync"
	"time"

	"pos/posengine"
)

type fProduct struct {
	ID, SKU, Name, Unit string
	CategoryID          string `json:"category_id"`
	TaxRateID           string `json:"tax_rate_id"`
	Fractional, Active  bool
	Price               int64
}

type fPromo struct {
	posengine.Promo
	StartsAt, EndsAt time.Time
	Active           bool
}

type branchFeed struct {
	taxInclusive      bool
	products          []fProduct
	promos            []fPromo
	rates             map[string]int64
	stock             map[string]int64
	cash, gcash, card string
	account           string // the charge-to-account method
	customers         []fCustomer
	users             map[string]string // username -> id
}

type fCustomer struct {
	ID          string `json:"id"`
	Name        string `json:"name"`
	TaxID       string `json:"tax_id"`
	Address     string `json:"address"`
	CreditLimit int64  `json:"credit_limit"`
}

type saleCustomer struct {
	ID      string `json:"id"`
	Name    string `json:"name"`
	TaxID   string `json:"tax_id"`
	Address string `json:"address"`
}

// owed tracks what the history has charged to each account, so charges stay within the limits.
var owed = map[string]int64{}

func (c client) feed() branchFeed {
	f := branchFeed{rates: map[string]int64{}, stock: map[string]int64{}, users: map[string]string{}}
	cursor := ""
	for {
		var page struct {
			Cursor string
			More   bool
			Setup  struct {
				Company struct {
					TaxInclusive bool `json:"tax_inclusive"`
				}
				TaxRates []struct {
					ID     string
					RateBP int64 `json:"rate_bp"`
				} `json:"tax_rates"`
				PaymentMethods []struct {
					ID, Name, Kind string
					Active         bool
				} `json:"payment_methods"`
				Users     []struct{ ID, Username string }
				Customers []fCustomer
			}
			Products []fProduct
			Promos   []struct {
				ID, Method  string
				Value       int64
				ProductIDs  []string  `json:"product_ids"`
				CategoryIDs []string  `json:"category_ids"`
				StartsAt    time.Time `json:"starts_at"`
				EndsAt      time.Time `json:"ends_at"`
				Active      bool
			}
			Stock []struct {
				ProductID string `json:"product_id"`
				Qty       int64
			}
		}
		must(c.do("GET", "/possync/changes?cursor="+url.QueryEscape(cursor), nil, &page))
		f.taxInclusive = page.Setup.Company.TaxInclusive
		for _, r := range page.Setup.TaxRates {
			f.rates[r.ID] = r.RateBP
		}
		for _, m := range page.Setup.PaymentMethods {
			switch {
			case !m.Active:
			case m.Kind == "cash":
				f.cash = m.ID
			case m.Kind == "account":
				f.account = m.ID
			case m.Name == "GCash":
				f.gcash = m.ID
			case m.Name == "Card":
				f.card = m.ID
			}
		}
		f.customers = page.Setup.Customers
		for _, u := range page.Setup.Users {
			f.users[u.Username] = u.ID
		}
		for _, p := range page.Products {
			if p.Active && p.Price > 0 {
				f.products = append(f.products, p)
			}
		}
		for _, m := range page.Promos {
			f.promos = append(f.promos, fPromo{Promo: posengine.Promo{ID: m.ID, Method: m.Method, Value: m.Value, ProductIDs: m.ProductIDs, CategoryIDs: m.CategoryIDs},
				StartsAt: m.StartsAt, EndsAt: m.EndsAt, Active: m.Active})
		}
		for _, s := range page.Stock {
			f.stock[s.ProductID] = s.Qty
		}
		cursor = page.Cursor
		if !page.More {
			return f
		}
	}
}

func uuid() string {
	b := make([]byte, 16)
	_, _ = crand.Read(b)
	b[6], b[8] = b[6]&0x0f|0x40, b[8]&0x3f|0x80
	return fmt.Sprintf("%x-%x-%x-%x-%x", b[0:4], b[4:6], b[6:8], b[8:10], b[10:])
}

type record struct {
	ID      string `json:"id"`
	Type    string `json:"type"`
	Payload any    `json:"payload"`
}

type saleLine struct {
	ProductID  string               `json:"product_id"`
	SKU        string               `json:"sku"`
	Name       string               `json:"name"`
	Unit       string               `json:"unit"`
	CategoryID string               `json:"category_id"`
	Qty        int64                `json:"qty"`
	Price      int64                `json:"price"`
	TaxRateBP  int64                `json:"tax_rate_bp"`
	Result     posengine.LineResult `json:"result"`
}

type payment struct {
	MethodID  string `json:"method_id"`
	Amount    int64  `json:"amount"`
	Reference string `json:"reference,omitempty"`
}

type sale struct {
	Number    string     `json:"number"`
	ShiftID   string     `json:"shift_id"`
	CashierID string     `json:"cashier_id"`
	At        time.Time  `json:"at"`
	Lines     []saleLine `json:"lines"`
	Totals    struct {
		Subtotal int64 `json:"subtotal"`
		Exempted int64 `json:"exempted"`
		Discount int64 `json:"discount"`
		Tax      int64 `json:"tax"`
		Rounding int64 `json:"rounding"`
		Total    int64 `json:"total"`
	} `json:"totals"`
	Payments []payment     `json:"payments"`
	Change   int64         `json:"change"`
	Customer *saleCustomer `json:"customer,omitempty"`
}

// popularity weights by SKU; unlisted products get 3.
var popularity = map[string]int{
	"FS-001": 9, "FS-002": 6, "FS-003": 7, "EL-001": 8, "EL-002": 9, "EL-005": 8, "PL-002": 9, "PL-003": 8,
	"BM-001": 9, "BM-003": 5, "PA-004": 6, "PL-001": 6, "PT-001": 1, "PT-002": 1, "PT-003": 1,
}

func pickQty(p fProduct) int64 {
	switch {
	case p.Unit == "kg":
		return int64(2+mrand.IntN(11)) * 250 // 0.5 to 3 kg
	case p.Unit == "m":
		return int64(2+mrand.IntN(24)) * 1000
	case p.Unit == "l":
		return int64(1+mrand.IntN(4)) * 1000
	case p.SKU == "BM-001":
		return int64(2+mrand.IntN(9)) * 1000
	case p.SKU == "PL-002" || p.SKU == "BM-003":
		return int64(2+mrand.IntN(7)) * 1000
	case strings.HasPrefix(p.SKU, "PT-") || strings.HasPrefix(p.SKU, "PA-00") && p.SKU != "PA-004":
		return 1000
	}
	return int64(1+mrand.IntN(3)) * 1000
}

func ringSale(f branchFeed, at time.Time) sale {
	var pool []fProduct
	for _, p := range f.products {
		w, ok := popularity[p.SKU]
		if !ok {
			w = 3
		}
		for range w {
			pool = append(pool, p)
		}
	}
	n := 1
	if r := mrand.IntN(10); r >= 4 {
		n = 2 + mrand.IntN(3)
	}
	in := posengine.Input{TaxInclusive: f.taxInclusive}
	for _, m := range f.promos {
		if m.Active && !at.Before(m.StartsAt) && at.Before(m.EndsAt) {
			in.Promos = append(in.Promos, m.Promo)
		}
	}
	var s sale
	seen := map[string]bool{}
	for len(s.Lines) < n {
		p := pool[mrand.IntN(len(pool))]
		if seen[p.ID] {
			continue
		}
		seen[p.ID] = true
		qty := pickQty(p)
		in.Lines = append(in.Lines, posengine.Line{ProductID: p.ID, CategoryID: p.CategoryID, Qty: qty, Price: p.Price, TaxRateBP: f.rates[p.TaxRateID]})
		s.Lines = append(s.Lines, saleLine{ProductID: p.ID, SKU: p.SKU, Name: p.Name, Unit: p.Unit, CategoryID: p.CategoryID, Qty: qty, Price: p.Price, TaxRateBP: f.rates[p.TaxRateID]})
	}
	r, err := posengine.Compute(in)
	must(err)
	for i := range s.Lines {
		s.Lines[i].Result = r.Lines[i]
	}
	s.At = at
	s.Totals.Subtotal, s.Totals.Exempted, s.Totals.Discount, s.Totals.Tax, s.Totals.Rounding, s.Totals.Total = r.Subtotal, r.Exempted, r.Discount, r.Tax, r.Rounding, r.Total
	var charge *fCustomer
	if len(f.customers) > 0 && f.account != "" && mrand.IntN(100) < 4 {
		if c := f.customers[mrand.IntN(len(f.customers))]; owed[c.ID]+r.Total <= c.CreditLimit {
			charge = &c
		}
	}
	switch x := mrand.IntN(100); {
	case charge != nil:
		owed[charge.ID] += r.Total
		s.Payments = []payment{{MethodID: f.account, Amount: r.Total}}
		s.Customer = &saleCustomer{charge.ID, charge.Name, charge.TaxID, charge.Address}
	case x < 22 && f.gcash != "":
		s.Payments = []payment{{f.gcash, r.Total, fmt.Sprintf("%013d", mrand.Int64N(1e13))}}
	case x < 34 && f.card != "" && r.Total >= 100000:
		s.Payments = []payment{{f.card, r.Total, fmt.Sprintf("%06d", mrand.IntN(1e6))}}
	default:
		step := int64(10000) // pay with the next 100 pesos up, or the next 500 for bigger sales
		if r.Total > 200000 {
			step = 50000
		}
		paid := (r.Total/step + 1) * step
		if mrand.IntN(4) == 0 {
			paid = r.Total
		}
		s.Payments = []payment{{MethodID: f.cash, Amount: paid}}
		s.Change, err = posengine.Tender(r.Total, []posengine.Payment{{Amount: paid, Cash: true}})
		must(err)
	}
	return s
}

func isCash(s sale, f branchFeed) bool { return s.Payments[0].MethodID == f.cash }

// shift builds one register shift. close is the end of trading; for today it is just before now.
// Sales before cutoff use before: the prices the server had then (branch prices set by demoseed
// only exist from the moment it ran, and the server flags a sale priced otherwise).
func shift(f, before branchFeed, cutoff time.Time, prefix string, seq *int, cashier, manager string, open, close time.Time, perDay int, sold map[string]int64) []record {
	const float = int64(300000)
	shiftID := uuid()
	recs := []record{{shiftID, "shift_open", map[string]any{"cashier_id": cashier, "opened_at": open, "opening_float": float}}}
	n := perDay * int(close.Sub(open)) / int(12*time.Hour)
	times := make([]time.Time, n)
	span := close.Sub(open) - 20*time.Minute
	for i := range times {
		times[i] = open.Add(10*time.Minute + time.Duration(mrand.Int64N(int64(span))))
	}
	sort.Slice(times, func(i, j int) bool { return times[i].Before(times[j]) })
	cash := float
	dropped := false
	for _, at := range times {
		if !dropped && cash-float > 1500000 { // more than 15,000 pesos in the drawer: drop 10,000
			recs = append(recs, record{uuid(), "cash_movement", map[string]any{"shift_id": shiftID, "type": "drop", "amount": 1000000, "reason": "Safe drop", "by": cashier, "at": at.Add(-time.Minute)}})
			cash -= 1000000
			dropped = true
		}
		ff := f
		if at.Before(cutoff) {
			ff = before
		}
		s := ringSale(ff, at)
		*seq++
		s.Number, s.ShiftID, s.CashierID = fmt.Sprintf("%s-%06d", prefix, *seq), shiftID, cashier
		id := uuid()
		recs = append(recs, record{id, "sale", s})
		for _, l := range s.Lines {
			sold[l.ProductID] += l.Qty
		}
		if isCash(s, f) {
			cash += s.Totals.Total
		}
		switch x := mrand.IntN(1000); {
		case x < 15 && isCash(s, f): // void
			recs = append(recs, record{uuid(), "void", map[string]any{"sale_id": id, "at": at.Add(time.Duration(2+mrand.IntN(8)) * time.Minute), "by": cashier, "approved_by": manager,
				"reason": []string{"Customer cancelled", "Wrong item rung up", "Price check, re-rung"}[mrand.IntN(3)]}})
			for _, l := range s.Lines {
				sold[l.ProductID] -= l.Qty
			}
			cash -= s.Totals.Total
		case x < 27 && at.Add(time.Hour).Before(close): // return of one unit of the first line, refunded in cash
			l := s.Lines[0]
			qty := l.Qty
			if frac := l.Unit == "kg" || l.Unit == "m" || l.Unit == "l"; !frac && qty > 1000 {
				qty = 1000
			}
			refund, err := posengine.RefundShare(l.Result.Total, l.Qty, 0, qty)
			must(err)
			defective := mrand.IntN(3) == 0
			reason := "Customer changed mind"
			if defective {
				reason = "Defective item"
			}
			back := payment{MethodID: f.cash, Amount: refund}
			if s.Customer != nil { // a charged sale is credited back to the account
				back.MethodID = f.account
				owed[s.Customer.ID] -= refund
			} else {
				cash -= refund
			}
			recs = append(recs, record{uuid(), "return", map[string]any{"number": fmt.Sprintf("%s-RT%04d", prefix, *seq), "shift_id": shiftID, "sale_id": id,
				"cashier_id": cashier, "approved_by": manager, "reason": reason, "at": at.Add(time.Duration(30+mrand.IntN(30)) * time.Minute),
				"lines": []map[string]any{{"line": 0, "qty": qty, "refund": refund, "restock": !defective}}, "refund_total": refund,
				"refunds": []payment{back}}})
			if !defective {
				sold[l.ProductID] -= qty
			}
		}
	}
	closeRec := map[string]any{"shift_id": shiftID, "closed_at": close, "closed_by": cashier, "counted_cash": cash, "records": len(recs) - 1}
	if mrand.IntN(12) == 0 { // a small shortage, signed off by the manager
		closeRec["counted_cash"] = cash - int64(1+mrand.IntN(5))*1000
		closeRec["approved_by"] = manager
		closeRec["note"] = "Short, recounted twice"
	}
	return append(recs, record{uuid(), "shift_close", closeRec})
}

func (c client) push(recs []record) map[string]int {
	tally := map[string]int{}
	pending := recs
	for round := 0; len(pending) > 0; round++ {
		if round == 20 {
			log.Fatalf("FAIL: %d records still waiting after 20 rounds", len(pending))
		}
		var retry []record
		for i := 0; i < len(pending); i += 100 {
			chunk := pending[i:min(i+100, len(pending))]
			var out struct {
				Results []struct{ ID, Status, Message string }
			}
			must(c.do("POST", "/possync/push", map[string]any{"device": map[string]any{"app_version": "sample", "pending": len(chunk)}, "records": chunk}, &out))
			for j, r := range out.Results {
				if r.Status == "retry" {
					retry = append(retry, chunk[j])
					continue
				}
				tally[r.Status]++
				if r.Status != "accepted" && r.Status != "duplicate" {
					log.Printf("%s %s: %s %s", chunk[j].Type, r.ID, r.Status, r.Message)
				}
			}
		}
		pending = retry
	}
	return tally
}

func runActivity(owner client, days int) {
	var branches struct{ Data []struct{ ID, Code string } }
	must(owner.do("GET", "/org/branches?limit=200", nil, &branches))
	ids := map[string]string{}
	for _, b := range branches.Data {
		ids[b.Code] = b.ID
	}
	if ids["QC"] == "" || ids["MKT"] == "" {
		log.Fatal("FAIL: run demoseed without -activity first")
	}
	var existing struct{ Total int }
	must(client{auth: owner.auth, branch: ids["QC"]}.do("GET", "/sales/sales?limit=1", nil, &existing))
	if existing.Total > 0 {
		log.Fatal("FAIL: Quezon City already has sales; history is added only once")
	}
	var company struct{ Timezone string }
	must(owner.do("GET", "/org/company", nil, &company))
	loc, err := time.LoadLocation(company.Timezone)
	must(err)
	now := time.Now().In(loc)

	var prods struct {
		Data []struct {
			ID, SKU    string
			CategoryID string    `json:"category_id"`
			Price      int64     `json:"price"`
			CreatedAt  time.Time `json:"created_at"`
		}
	}
	must(owner.do("GET", "/catalog/products?limit=200", nil, &prods))
	sku := map[string]string{}
	cat := map[string]string{} // product id -> category id
	companyPrice := map[string]int64{}
	var cutoff time.Time // when demoseed created the products and their branch prices
	for _, p := range prods.Data {
		sku[p.SKU], cat[p.ID], companyPrice[p.ID] = p.ID, p.CategoryID, p.Price
		if p.CreatedAt.After(cutoff) {
			cutoff = p.CreatedAt
		}
	}
	var cats struct{ Data []struct{ ID, Name string } }
	must(owner.do("GET", "/catalog/categories?limit=100", nil, &cats))
	catID := map[string]string{}
	for _, c := range cats.Data {
		catID[c.Name] = c.ID
	}
	qc, mkt := client{auth: owner.auth, branch: ids["QC"]}, client{auth: owner.auth, branch: ids["MKT"]}

	// Promos: a paint sale over the past week and the next few days, and a cement price in Quezon City.
	owner.create("/catalog/promos", map[string]any{"name": "Paint week, 10% off", "method": "percent", "value": 1000, "category_ids": []string{catID["Paint"]},
		"starts_at": now.AddDate(0, 0, -7), "ends_at": now.AddDate(0, 0, 5), "active": true})
	owner.create("/catalog/promos", map[string]any{"name": "Cement promo price", "method": "price", "value": 25500, "product_ids": []string{sku["BM-001"]},
		"branch_ids": []string{ids["QC"]}, "starts_at": now.AddDate(0, 0, -days-1), "ends_at": now.AddDate(0, 1, 0), "active": true})

	// A transfer from Quezon City to Makati; two LED bulbs arrive short.
	var tr struct{ ID string }
	must(qc.do("POST", "/inventory/transfers", map[string]any{"to_branch_id": ids["MKT"], "note": "Makati running low on cement and bulbs",
		"lines": []map[string]any{{"product_id": sku["BM-001"], "qty": 20000}, {"product_id": sku["PL-001"], "qty": 10000}, {"product_id": sku["EL-002"], "qty": 24000}}}, &tr))
	must(qc.do("POST", "/inventory/transfers/"+tr.ID+"/dispatch", nil, nil))
	must(mkt.do("POST", "/inventory/transfers/"+tr.ID+"/receive", map[string]any{"note": "Two bulbs missing from the carton",
		"lines": []map[string]any{{"received": 20000}, {"received": 10000}, {"received": 22000}}}, nil))

	// Adjustments, approved where they need it.
	adjust := func(c client, reason, note string, lines map[string]int64) {
		var a struct{ ID, Status string }
		var ls []map[string]any
		for s, q := range lines {
			ls = append(ls, map[string]any{"product_id": sku[s], "qty": q})
		}
		must(c.do("POST", "/inventory/adjustments", map[string]any{"reason": reason, "note": note, "lines": ls}, &a))
		if a.Status == "pending" {
			must(c.do("POST", "/inventory/adjustments/"+a.ID+"/approve", nil, nil))
		}
	}
	adjust(qc, "damaged", "Dropped while shelving", map[string]int64{"EL-002": -2000, "PA-001": -1000})
	adjust(mkt, "internal_use", "Used for repainting the store front", map[string]int64{"PA-004": -2000, "PA-003": -1000})

	// A paint count in Makati: one tin of enamel missing.
	var count struct {
		ID    string
		Lines []struct {
			ProductID string `json:"product_id"`
			Expected  int64
		}
	}
	must(mkt.do("POST", "/inventory/counts", map[string]any{"scope": "category", "category_id": catID["Paint"], "note": "Monthly paint count"}, &count))
	var entries []map[string]any
	for _, l := range count.Lines {
		counted := l.Expected
		if l.ProductID == sku["PA-002"] && counted >= 1000 {
			counted -= 1000
		}
		entries = append(entries, map[string]any{"product_id": l.ProductID, "counted": counted})
	}
	must(mkt.do("PUT", "/inventory/counts/"+count.ID+"/lines", map[string]any{"lines": entries}, nil))
	must(mkt.do("POST", "/inventory/counts/"+count.ID+"/post", nil, nil))

	// Registers: a device per register, then the shifts for each day.
	type plan struct {
		at    client
		dev   client
		devID string
		recs  []record
		label string
	}
	var plans []*plan
	soldBy := map[string]map[string]int64{}
	feeds := map[string]branchFeed{}
	staff := map[string][2]string{"QC": {"qc.cashier", "qc.manager"}, "MKT": {"mkt.cashier", "mkt.manager"}}
	base := map[string]int{"QC": 30, "MKT": 22}
	for _, code := range []string{"QC", "MKT"} {
		at := client{auth: owner.auth, branch: ids[code]}
		var regs struct {
			Data []struct {
				Register struct{ ID, Code string }
				Device   *struct{ ID string }
			}
		}
		must(at.do("GET", "/possync/registers", nil, &regs))
		sold := map[string]int64{}
		soldBy[code] = sold
		for _, r := range regs.Data {
			if r.Device != nil {
				log.Fatalf("FAIL: register %s %s already has a device", code, r.Register.Code)
			}
			var dev struct {
				Token  string
				Device struct{ ID string }
			}
			must(at.do("POST", "/possync/devices", map[string]string{"register_id": r.Register.ID, "name": "Sample history"}, &dev))
			p := &plan{at: at, dev: client{auth: "Device " + dev.Token}, devID: dev.Device.ID, label: code + " " + r.Register.Code}
			f := p.dev.feed()
			feeds[code] = f
			cashier, manager := f.users[staff[code][0]], f.users[staff[code][1]]
			if cashier == "" || manager == "" || f.cash == "" {
				log.Fatal("FAIL: register feed is missing the branch staff or the cash method")
			}
			before := f
			before.products = make([]fProduct, len(f.products))
			for i, p := range f.products {
				p.Price = companyPrice[p.ID]
				before.products[i] = p
			}
			seq := 0
			for d := days; d >= 0; d-- {
				day := now.AddDate(0, 0, -d)
				weekend := day.Weekday() == time.Saturday || day.Weekday() == time.Sunday
				if r.Register.Code != "R1" && !weekend && mrand.IntN(2) == 0 {
					continue // Counter 2 opens on weekends and busier weekdays
				}
				who := cashier
				if r.Register.Code != "R1" {
					who = manager
				}
				open := time.Date(day.Year(), day.Month(), day.Day(), 8, mrand.IntN(15), 0, 0, loc)
				close := time.Date(day.Year(), day.Month(), day.Day(), 20, mrand.IntN(10), 0, 0, loc)
				if d == 0 {
					close = now.Add(-5 * time.Minute)
					if close.Sub(open) < time.Hour {
						continue
					}
				}
				perDay := base[code]
				if weekend {
					perDay = perDay * 14 / 10
				}
				perDay = perDay * (70 + mrand.IntN(61)) / 100
				p.recs = append(p.recs, shift(f, before, cutoff.Add(time.Second), code+"-"+r.Register.Code, &seq, who, manager, open, close, perDay, sold)...)
			}
			plans = append(plans, p)
		}
	}

	// Restock so every product ends at a healthy level, except a few that land under their
	// reorder point; then set reorder points from the sales rate and give shelves locations.
	supplierOf := map[string]string{}
	var sups struct{ Data []struct{ ID, Name string } }
	must(owner.do("GET", "/inventory/suppliers?limit=100", nil, &sups))
	for _, s := range sups.Data {
		supplierOf[s.Name] = s.ID
	}
	supplierFor := map[string]string{"Hand tools": "Pacific Tools Trading", "Power tools": "Pacific Tools Trading", "Fasteners": "Pacific Tools Trading",
		"Electrical": "Luzon Electrical and Plumbing Supply", "Plumbing": "Luzon Electrical and Plumbing Supply",
		"Paint": "Metro Building Materials", "Building materials": "Metro Building Materials"}
	costOf := map[string]int64{}
	catName := map[string]string{}
	shelf := map[string]rune{} // category -> aisle letter, in catalog order
	for _, it := range catalog {
		costOf[sku[it.sku]] = it.cost
		catName[sku[it.sku]] = it.cat
		if _, ok := shelf[it.cat]; !ok {
			shelf[it.cat] = 'A' + rune(len(shelf))
		}
	}
	for _, code := range []string{"QC", "MKT"} {
		at := client{auth: owner.auth, branch: ids[code]}
		f, sold := feeds[code], soldBy[code]
		low := map[string]bool{}
		for len(low) < 4 {
			low[f.products[mrand.IntN(len(f.products))].ID] = true
		}
		lines := map[string][]map[string]any{}
		for i, p := range f.products {
			step := int64(1000)
			daily := sold[p.ID] / int64(days+1)
			rp := max(daily*7/step*step, 2*step)
			target := rp * int64(15+mrand.IntN(16)) / 10 / step * step
			if low[p.ID] {
				target = max(rp/2/step*step, step)
			}
			if need := sold[p.ID] + target - f.stock[p.ID]; need > 0 {
				s := supplierOf[supplierFor[catName[p.ID]]]
				lines[s] = append(lines[s], map[string]any{"product_id": p.ID, "qty": need, "unit_cost": costOf[p.ID]})
			}
			must(at.do("PUT", "/inventory/stock/"+p.ID, map[string]any{"reorder_point": rp, "reorder_qty": 2 * rp,
				"location": fmt.Sprintf("%c-%02d", shelf[catName[p.ID]], i%12+1)}, nil))
		}
		n := 0
		for s, ls := range lines {
			n++
			at.create("/inventory/stock-ins", map[string]any{"supplier_id": s, "reference": fmt.Sprintf("DR-%s-%03d", code, 100+n), "note": "Restock", "lines": ls})
		}
	}

	// Push every register's records in parallel, then free the registers for real counter PCs.
	var wg sync.WaitGroup
	var mu sync.Mutex
	total := map[string]int{}
	for _, p := range plans {
		wg.Go(func() {
			t := p.dev.push(p.recs)
			must(p.at.do("POST", "/possync/devices/"+p.devID+"/revoke", nil, nil))
			mu.Lock()
			defer mu.Unlock()
			log.Printf("%s: %d records %v", p.label, len(p.recs), t)
			for k, v := range t {
				total[k] += v
			}
		})
	}
	wg.Wait()

	// Each account paid about half of what it owes, at the Quezon City counter.
	n := 0
	for _, c := range feeds["QC"].customers {
		if half := owed[c.ID] / 2 / 10000 * 10000; half > 0 {
			n++
			qc.create("/customers/"+c.ID+"/payments", map[string]any{"amount": half, "method_id": feeds["QC"].cash, "reference": fmt.Sprintf("OR-%04d", 2100+n), "note": "Partial payment"})
		}
	}
	fmt.Printf("Sample history added: %d days on 4 registers, %v, %d account payments.\n", days, total, n)
}
