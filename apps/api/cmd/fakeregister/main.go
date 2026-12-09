// Command fakeregister is a load and consistency check for register sync. It sets up a device on a
// register, rings up sales with the pricing engine from the change feed, pushes every record
// twice, concurrently and out of order, then checks the server stored each record exactly once,
// moved stock exactly, and flagged only the sale it tampered with.
package main

import (
	"bytes"
	"crypto/rand"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"log"
	mrand "math/rand/v2"
	"net/http"
	"net/url"
	"os"
	"sync"
	"time"

	"pos/posengine"
)

var (
	base     = flag.String("url", "http://localhost:8080/api/v1", "API base URL")
	username = flag.String("user", "owner", "back-office user who sets up the device and rings up the sales")
	password = flag.String("pass", os.Getenv("BOOTSTRAP_OWNER_PASSWORD"), "password of -user")
	branchCd = flag.String("branch", "QC", "branch code")
	count    = flag.Int("n", 1000, "number of sales")
	batch    = flag.Int("batch", 200, "records per push")
)

func main() {
	flag.Parse()
	if err := run(); err != nil {
		log.Fatal("FAIL: ", err)
	}
	log.Print("PASS")
}

// ---- HTTP ----

type client struct{ auth, branch string }

func (c client) do(method, path string, body, out any) error {
	var r io.Reader
	if body != nil {
		b, _ := json.Marshal(body)
		r = bytes.NewReader(b)
	}
	req, _ := http.NewRequest(method, *base+path, r)
	req.Header.Set("Content-Type", "application/json")
	if c.auth != "" {
		req.Header.Set("Authorization", c.auth)
	}
	if c.branch != "" {
		req.Header.Set("X-Branch-ID", c.branch)
	}
	res, err := http.DefaultClient.Do(req)
	if err != nil {
		return err
	}
	defer res.Body.Close()
	b, _ := io.ReadAll(res.Body)
	if res.StatusCode >= 300 {
		return fmt.Errorf("%s %s: %d %s", method, path, res.StatusCode, b)
	}
	if out != nil {
		return json.Unmarshal(b, out)
	}
	return nil
}

func uuid() string {
	b := make([]byte, 16)
	_, _ = rand.Read(b)
	b[6], b[8] = b[6]&0x0f|0x40, b[8]&0x3f|0x80
	return fmt.Sprintf("%x-%x-%x-%x-%x", b[0:4], b[4:6], b[6:8], b[8:10], b[10:])
}

// ---- Feed ----

type product struct {
	ID, SKU, Name, CategoryID, Unit, TaxRateID string
	Fractional, TrackStock, Active             bool
	Price                                      int64
}

type promo struct {
	posengine.Promo
	StartsAt, EndsAt time.Time
	Active           bool
}

type feed struct {
	taxInclusive bool
	products     map[string]product
	promos       map[string]promo
	rates        map[string]int64
	stock        map[string]int64
	cashID       string
	userID       string
}

func (c client) sync() (feed, error) {
	f := feed{products: map[string]product{}, promos: map[string]promo{}, rates: map[string]int64{}, stock: map[string]int64{}}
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
					ID, Kind string
					Active   bool
				} `json:"payment_methods"`
				Users []struct{ ID, Username string }
			}
			Products []struct {
				product
				CategoryID string `json:"category_id"`
				TaxRateID  string `json:"tax_rate_id"`
				TrackStock bool   `json:"track_stock"`
			}
			Promos []struct {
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
		if err := c.do("GET", "/possync/changes?cursor="+url.QueryEscape(cursor), nil, &page); err != nil {
			return f, err
		}
		f.taxInclusive = page.Setup.Company.TaxInclusive
		for _, r := range page.Setup.TaxRates {
			f.rates[r.ID] = r.RateBP
		}
		for _, m := range page.Setup.PaymentMethods {
			if m.Kind == "cash" && m.Active {
				f.cashID = m.ID
			}
		}
		for _, u := range page.Setup.Users {
			if u.Username == *username {
				f.userID = u.ID
			}
		}
		for _, p := range page.Products {
			p.product.CategoryID, p.product.TaxRateID, p.product.TrackStock = p.CategoryID, p.TaxRateID, p.TrackStock
			f.products[p.ID] = p.product
		}
		for _, m := range page.Promos {
			f.promos[m.ID] = promo{Promo: posengine.Promo{ID: m.ID, Method: m.Method, Value: m.Value, ProductIDs: m.ProductIDs, CategoryIDs: m.CategoryIDs},
				StartsAt: m.StartsAt, EndsAt: m.EndsAt, Active: m.Active}
		}
		for _, l := range page.Stock {
			f.stock[l.ProductID] = l.Qty
		}
		cursor = page.Cursor
		if !page.More {
			return f, nil
		}
	}
}

// ---- Register ----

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
	MethodID string `json:"method_id"`
	Amount   int64  `json:"amount"`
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
	Payments []payment `json:"payments"`
	Change   int64     `json:"change"`
}

// ring computes a sale the way a register does. tamper adds to the first line's price.
func ring(f feed, items []product, at time.Time, tamper int64) (sale, error) {
	in := posengine.Input{TaxInclusive: f.taxInclusive}
	for _, m := range f.promos {
		if m.Active && !at.Before(m.StartsAt) && at.Before(m.EndsAt) {
			in.Promos = append(in.Promos, m.Promo)
		}
	}
	var s sale
	for i, p := range items {
		qty := int64(1+mrand.IntN(3)) * posengine.QtyScale
		if p.Fractional {
			qty = int64(250 + mrand.IntN(1500))
		}
		price := p.Price
		if i == 0 {
			price += tamper
		}
		in.Lines = append(in.Lines, posengine.Line{ProductID: p.ID, CategoryID: p.CategoryID, Qty: qty, Price: price, TaxRateBP: f.rates[p.TaxRateID]})
		s.Lines = append(s.Lines, saleLine{ProductID: p.ID, SKU: p.SKU, Name: p.Name, Unit: p.Unit, CategoryID: p.CategoryID, Qty: qty, Price: price, TaxRateBP: f.rates[p.TaxRateID]})
	}
	r, err := posengine.Compute(in)
	if err != nil {
		return s, err
	}
	for i := range s.Lines {
		s.Lines[i].Result = r.Lines[i]
	}
	s.At = at
	s.Totals.Subtotal, s.Totals.Exempted, s.Totals.Discount, s.Totals.Tax, s.Totals.Rounding, s.Totals.Total = r.Subtotal, r.Exempted, r.Discount, r.Tax, r.Rounding, r.Total
	paid := (r.Total/10000 + 1) * 10000 // next 100.00 up
	s.Payments = []payment{{MethodID: f.cashID, Amount: paid}}
	s.Change, err = posengine.Tender(r.Total, []posengine.Payment{{Amount: paid, Cash: true}})
	return s, err
}

func run() error {
	start := time.Now().UTC()
	runID := fmt.Sprintf("T%s", start.Format("150405"))

	var login struct {
		AccessToken string `json:"access_token"`
	}
	if err := (client{}).do("POST", "/iam/auth/login", map[string]string{"username": *username, "password": *password}, &login); err != nil {
		return err
	}
	back := client{auth: "Bearer " + login.AccessToken}
	var branches struct{ Data []struct{ ID, Code string } }
	if err := back.do("GET", "/org/branches?limit=100", nil, &branches); err != nil {
		return err
	}
	for _, b := range branches.Data {
		if b.Code == *branchCd {
			back.branch = b.ID
		}
	}
	if back.branch == "" {
		return fmt.Errorf("no branch %q", *branchCd)
	}

	// Set up the device on the branch's first register, revoking whatever device it had.
	var regs struct {
		Data []struct {
			Register struct{ ID, Code string }
			Device   *struct{ ID string }
		}
	}
	if err := back.do("GET", "/possync/registers", nil, &regs); err != nil {
		return err
	}
	if len(regs.Data) == 0 {
		return errors.New("the branch has no register")
	}
	reg := regs.Data[0]
	if reg.Device != nil {
		if err := back.do("POST", "/possync/devices/"+reg.Device.ID+"/revoke", nil, nil); err != nil {
			return err
		}
	}
	var dev struct{ Token string }
	if err := back.do("POST", "/possync/devices", map[string]string{"register_id": reg.Register.ID, "name": "Load test " + runID}, &dev); err != nil {
		return err
	}
	device := client{auth: "Device " + dev.Token}

	f, err := device.sync()
	if err != nil {
		return err
	}
	var items []product
	for _, p := range f.products {
		if p.Active && p.Price > 0 {
			items = append(items, p)
		}
	}
	if len(items) == 0 || f.cashID == "" || f.userID == "" {
		return errors.New("the feed has no sellable product, no cash method, or not the user")
	}
	log.Printf("register %s, %d products, %d promos, stock rows %d", reg.Register.Code, len(items), len(f.promos), len(f.stock))

	// Ring up the shift.
	shiftID := uuid()
	float := int64(500000)
	recs := []record{{shiftID, "shift_open", map[string]any{"cashier_id": f.userID, "opened_at": start.Add(-2 * time.Hour), "opening_float": float}}}
	want := map[string]int64{} // expected stock change per tracked product
	cash := float
	tampered := *count / 2
	var sales []sale
	var saleIDs []string
	for i := range *count {
		n := 1 + mrand.IntN(4)
		picked := make([]product, n)
		for j := range picked {
			picked[j] = items[mrand.IntN(len(items))]
		}
		at := start.Add(-time.Duration(*count-i) * 5 * time.Second)
		var tamper int64
		if i == tampered {
			tamper = 1000
		}
		s, err := ring(f, picked, at, tamper)
		if err != nil {
			return err
		}
		s.Number, s.ShiftID, s.CashierID = fmt.Sprintf("%s-%06d", runID, i+1), shiftID, f.userID
		id := uuid()
		sales, saleIDs = append(sales, s), append(saleIDs, id)
		recs = append(recs, record{id, "sale", s})
		for _, l := range s.Lines {
			want[l.ProductID] -= l.Qty
		}
		cash += s.Totals.Total
	}
	// Void sale 10 and return part of the first line of sale 20.
	v := sales[9]
	recs = append(recs, record{uuid(), "void", map[string]any{"sale_id": saleIDs[9], "at": v.At.Add(time.Minute), "by": f.userID, "approved_by": f.userID, "reason": "Load test void"}})
	for _, l := range v.Lines {
		want[l.ProductID] += l.Qty
	}
	cash -= v.Totals.Total
	r := sales[19].Lines[0]
	retQty := r.Qty / 2 / 1000 * 1000 // whole pieces: half of a piece line rounds down
	if retQty == 0 {
		retQty = r.Qty
	}
	refund, err := posengine.RefundShare(r.Result.Total, r.Qty, 0, retQty)
	if err != nil {
		return err
	}
	recs = append(recs, record{uuid(), "return", map[string]any{"number": runID + "-RT1", "shift_id": shiftID, "sale_id": saleIDs[19],
		"cashier_id": f.userID, "approved_by": f.userID, "reason": "Load test return", "at": sales[19].At.Add(time.Minute),
		"lines": []map[string]any{{"line": 0, "qty": retQty, "refund": refund, "restock": true}}, "refund_total": refund,
		"refunds": []payment{{MethodID: f.cashID, Amount: refund}}}})
	want[r.ProductID] += retQty
	cash -= refund
	recs = append(recs, record{uuid(), "cash_movement", map[string]any{"shift_id": shiftID, "type": "drop", "amount": 100000, "reason": "Safe drop", "by": f.userID, "at": start.Add(-time.Minute)}})
	cash -= 100000
	recs = append(recs, record{uuid(), "shift_close", map[string]any{"shift_id": shiftID, "closed_at": start, "closed_by": f.userID, "counted_cash": cash, "records": len(recs) - 1}})

	// Push everything twice, concurrently, each copy in its own random order.
	var mu sync.Mutex
	tally := map[string]int{}
	retry := map[string]record{}
	push := func(rs []record) error {
		for i := 0; i < len(rs); i += *batch {
			var out struct {
				Results []struct{ ID, Status, Message string }
			}
			chunk := rs[i:min(i+*batch, len(rs))]
			if err := device.do("POST", "/possync/push", map[string]any{"device": map[string]any{"app_version": "loadtest", "pending": len(chunk)}, "records": chunk}, &out); err != nil {
				return err
			}
			mu.Lock()
			for j, res := range out.Results {
				tally[res.Status]++
				if res.Status == "retry" {
					retry[res.ID] = chunk[j]
				} else {
					delete(retry, res.ID)
				}
			}
			mu.Unlock()
		}
		return nil
	}
	t0 := time.Now()
	var wg sync.WaitGroup
	errs := make([]error, 2)
	for k := range 2 {
		cp := append([]record(nil), recs...)
		mrand.Shuffle(len(cp), func(i, j int) { cp[i], cp[j] = cp[j], cp[i] })
		wg.Go(func() { errs[k] = push(cp) })
	}
	wg.Wait()
	if err := errors.Join(errs...); err != nil {
		return err
	}
	for round := 0; len(retry) > 0; round++ {
		if round == 10 {
			for _, r := range retry {
				log.Printf("waiting: %s %s", r.Type, r.ID)
			}
			return fmt.Errorf("%d records still waiting on others after 10 rounds", len(retry))
		}
		var rs []record
		for _, r := range retry {
			rs = append(rs, r)
		}
		if err := push(rs); err != nil {
			return err
		}
	}
	log.Printf("pushed %d records twice in %s: %v", len(recs), time.Since(t0).Round(time.Millisecond), tally)
	if tally["accepted"] != len(recs) {
		return fmt.Errorf("accepted %d records, want exactly %d", tally["accepted"], len(recs))
	}

	// Every sale stored once.
	var list struct{ Total int }
	if err := back.do("GET", "/sales/sales?limit=1&q="+runID, nil, &list); err != nil {
		return err
	}
	if list.Total != *count {
		return fmt.Errorf("server has %d sales of this run, want %d", list.Total, *count)
	}

	// Only the tampered sale raised an exception, and only a price mismatch.
	var exs struct {
		Data []struct {
			Code      string    `json:"code"`
			RecordNo  string    `json:"record_no"`
			CreatedAt time.Time `json:"created_at"`
		}
	}
	if err := back.do("GET", "/sales/exceptions?limit=100&status=open", nil, &exs); err != nil {
		return err
	}
	var mine []string
	for _, e := range exs.Data {
		if !e.CreatedAt.Before(start) {
			mine = append(mine, e.Code+" "+e.RecordNo)
		}
	}
	wantEx := fmt.Sprintf("price_mismatch %s-%06d", runID, tampered+1)
	if len(mine) != 1 || mine[0] != wantEx {
		return fmt.Errorf("exceptions raised: %v, want only %q", mine, wantEx)
	}

	// Stock moved exactly. Consumers run from the outbox, so give them a moment.
	var diff []string
	for range 60 {
		after, err := device.sync()
		if err != nil {
			return err
		}
		diff = diff[:0]
		for id, d := range want {
			if p := f.products[id]; p.TrackStock && after.stock[id]-f.stock[id] != d {
				diff = append(diff, fmt.Sprintf("%s moved %d, want %d", p.SKU, after.stock[id]-f.stock[id], d))
			}
		}
		if len(diff) == 0 {
			break
		}
		time.Sleep(500 * time.Millisecond)
	}
	if len(diff) > 0 {
		return fmt.Errorf("stock: %v", diff)
	}

	// The Z-reading balances.
	var shift struct {
		Reading struct {
			Kind      string
			NetSales  int64  `json:"net_sales"`
			OverShort *int64 `json:"over_short"`
		}
	}
	if err := back.do("GET", "/sales/shifts/"+shiftID, nil, &shift); err != nil {
		return err
	}
	if shift.Reading.Kind != "Z" || shift.Reading.OverShort == nil || *shift.Reading.OverShort != 0 {
		return fmt.Errorf("Z-reading doesn't balance: %+v", shift.Reading)
	}
	log.Printf("%d sales stored once, 1 exception (%s), stock exact for %d products, Z-reading balanced", *count, wantEx, len(want))
	return nil
}
