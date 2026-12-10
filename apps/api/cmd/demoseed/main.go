// Command demoseed fills an empty installation with sample data for demos and trials: company
// details, two branches with registers, staff users, a hardware catalog, suppliers and opening
// stock. It goes through the API, so every record is validated and stock moves through the ledger.
// It refuses to run twice (it checks for its branch codes). Run it again with -activity to add weeks
// of sample history (see activity.go).
package main

import (
	"bytes"
	"crypto/rand"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"log"
	"math/big"
	"net/http"
	"os"
	"sync"
	"time"
)

var (
	base     = flag.String("url", "http://localhost:8080/api/v1", "API base URL, e.g. https://pos-web-xxxx.onrender.com/api/v1")
	username = flag.String("user", "owner", "Owner username")
	password = flag.String("pass", os.Getenv("BOOTSTRAP_OWNER_PASSWORD"), "Owner password")
	activity = flag.Bool("activity", false, "add sample history (shifts, sales, voids, returns, promos, transfer, count, restock) to data this command added before")
	days     = flag.Int("days", 21, "days of sales history for -activity")
)

// client.auth is ownerAuth for the owner, whose session is renewed when it expires: a history
// run against a remote database outlasts an access token.
type client struct{ auth, branch string }

const ownerAuth = "owner"

var session struct {
	sync.Mutex
	token string
}

func signIn() {
	var login struct {
		AccessToken string `json:"access_token"`
	}
	must(client{}.do("POST", "/iam/auth/login", map[string]string{"username": *username, "password": *password}, &login))
	session.Lock()
	session.token = login.AccessToken
	session.Unlock()
}

func (c client) do(method, path string, body, out any) error {
	var payload []byte
	if body != nil {
		payload, _ = json.Marshal(body)
	}
	for attempt := 0; ; attempt++ {
		req, _ := http.NewRequest(method, *base+path, bytes.NewReader(payload))
		req.Header.Set("Content-Type", "application/json")
		auth := c.auth
		if auth == ownerAuth {
			session.Lock()
			auth = "Bearer " + session.token
			session.Unlock()
		}
		if auth != "" {
			req.Header.Set("Authorization", auth)
		}
		if c.branch != "" {
			req.Header.Set("X-Branch-ID", c.branch)
		}
		// Free hosting plans sleep; the first request can take a minute while the service wakes.
		res, err := (&http.Client{Timeout: 3 * time.Minute}).Do(req)
		if err != nil {
			return err
		}
		b, _ := io.ReadAll(res.Body)
		res.Body.Close()
		if res.StatusCode == http.StatusUnauthorized && c.auth == ownerAuth && attempt == 0 {
			signIn()
			continue
		}
		if res.StatusCode >= 300 {
			return fmt.Errorf("%s %s: %d %s", method, path, res.StatusCode, b)
		}
		if out != nil {
			return json.Unmarshal(b, out)
		}
		return nil
	}
}

// create posts body and returns the new record's id.
func (c client) create(path string, body any) string {
	var v struct{ ID string }
	must(c.do("POST", path, body, &v))
	return v.ID
}

func must(err error) {
	if err != nil {
		log.Fatal("FAIL: ", err)
	}
}

// secret returns n random characters from a set without look-alikes.
func secret(n int, set string) string {
	b := make([]byte, n)
	for i := range b {
		x, _ := rand.Int(rand.Reader, big.NewInt(int64(len(set))))
		b[i] = set[x.Int64()]
	}
	return string(b)
}

type item struct {
	sku, name, cat, unit, barcode string
	price, cost                   int64 // centavos
	qty                           int64 // opening stock per branch, in whole units
}

// Prices in centavos; quantities in whole units (converted to milli-units when posted).
var catalog = []item{
	{"HT-001", "Claw hammer 16 oz", "Hand tools", "pc", "4800100000011", 38500, 24000, 24},
	{"HT-002", "Screwdriver set 6 pcs", "Hand tools", "pc", "4800100000028", 29900, 17500, 30},
	{"HT-003", "Measuring tape 5 m", "Hand tools", "pc", "4800100000035", 18500, 10500, 40},
	{"HT-004", "Combination pliers 8 in", "Hand tools", "pc", "4800100000042", 26500, 15800, 20},
	{"HT-005", "Hacksaw frame with blade", "Hand tools", "pc", "4800100000059", 32000, 19500, 15},
	{"PT-001", "Cordless drill 12 V", "Power tools", "pc", "4800100000066", 289900, 205000, 6},
	{"PT-002", "Angle grinder 4 in", "Power tools", "pc", "4800100000073", 199500, 138000, 8},
	{"PT-003", "Jigsaw 450 W", "Power tools", "pc", "4800100000080", 245000, 172000, 4},
	{"FS-001", "Common wire nails 2 in", "Fasteners", "kg", "4800100000097", 9500, 6200, 50},
	{"FS-002", "Concrete nails 3 in", "Fasteners", "kg", "4800100000103", 12500, 8100, 30},
	{"FS-003", "Wood screws 1 in, box of 100", "Fasteners", "box", "4800100000110", 8500, 4900, 40},
	{"FS-004", "Anchor bolts 3/8 in, pack of 10", "Fasteners", "pack", "4800100000127", 14500, 8800, 25},
	{"EL-001", "THHN wire 2.0 mm", "Electrical", "m", "4800100000134", 2800, 1700, 300},
	{"EL-002", "LED bulb 9 W daylight", "Electrical", "pc", "4800100000141", 9900, 5600, 60},
	{"EL-003", "Convenience outlet, duplex", "Electrical", "pc", "4800100000158", 8500, 4700, 40},
	{"EL-004", "One-gang switch", "Electrical", "pc", "4800100000165", 6500, 3500, 40},
	{"EL-005", "Electrical tape 19 mm", "Electrical", "pc", "4800100000172", 3500, 1800, 80},
	{"PL-001", "PVC pipe 1/2 in x 3 m", "Plumbing", "pc", "4800100000189", 11500, 7200, 50},
	{"PL-002", "PVC elbow 1/2 in", "Plumbing", "pc", "4800100000196", 1500, 700, 120},
	{"PL-003", "Teflon tape", "Plumbing", "pc", "4800100000202", 2500, 1100, 100},
	{"PL-004", "Faucet, chrome", "Plumbing", "pc", "4800100000219", 34500, 21000, 12},
	{"PL-005", "PVC solvent cement 100 ml", "Plumbing", "pc", "4800100000226", 9500, 5800, 30},
	{"PA-001", "Latex paint white 4 L", "Paint", "pc", "4800100000233", 78500, 54000, 18},
	{"PA-002", "Enamel paint black 1 L", "Paint", "pc", "4800100000240", 32500, 21500, 20},
	{"PA-003", "Paint thinner", "Paint", "l", "4800100000257", 12000, 7600, 40},
	{"PA-004", "Paint brush 2 in", "Paint", "pc", "4800100000264", 6500, 3300, 50},
	{"PA-005", "Paint roller 7 in with tray", "Paint", "pc", "4800100000271", 21500, 12800, 15},
	{"BM-001", "Portland cement 40 kg", "Building materials", "pc", "4800100000288", 26500, 23000, 80},
	{"BM-002", "Plywood 1/4 in, 4 x 8 ft", "Building materials", "pc", "4800100000295", 49500, 39000, 25},
	{"BM-003", "Deformed bar 10 mm x 6 m", "Building materials", "pc", "4800100000301", 21500, 18200, 60},
}

func main() {
	flag.Parse()
	signIn()
	owner := client{auth: ownerAuth}
	if *activity {
		runActivity(owner, *days)
		return
	}

	var existing struct{ Data []struct{ Code string } }
	must(owner.do("GET", "/org/branches?limit=200", nil, &existing))
	for _, b := range existing.Data {
		if b.Code == "QC" || b.Code == "MKT" {
			log.Fatal("FAIL: sample data is already here (branch ", b.Code, " exists)")
		}
	}

	// Company, tax and payment methods.
	var company map[string]any
	must(owner.do("GET", "/org/company", nil, &company))
	company["name"] = "Northgate Hardware Supply"
	company["legal_name"] = "Northgate Hardware Supply Inc."
	company["address"] = "128 Mabini Street, Quezon City, Metro Manila"
	company["phone"] = "(02) 8123 4567"
	company["tax_inclusive"] = true
	must(owner.do("PUT", "/org/company", company, nil))
	owner.create("/org/tax-rates", map[string]any{"name": "VAT 12%", "rate_bp": 1200, "is_default": true, "active": true})
	owner.create("/org/payment-methods", map[string]any{"name": "GCash", "requires_reference": true, "sort_order": 1, "active": true})
	owner.create("/org/payment-methods", map[string]any{"name": "Card", "requires_reference": true, "sort_order": 2, "active": true})
	owner.create("/org/payment-methods", map[string]any{"name": "Charge account", "kind": "account", "sort_order": 3, "active": true})

	// Branches and registers.
	tz, _ := company["timezone"].(string)
	branches := []struct{ code, name, address string }{
		{"QC", "Quezon City", "128 Mabini Street, Quezon City"},
		{"MKT", "Makati", "45 Jupiter Street, Makati City"},
	}
	ids := map[string]string{}
	for _, b := range branches {
		ids[b.code] = owner.create("/org/branches", map[string]any{"code": b.code, "name": b.name, "address": b.address, "timezone": tz})
		at := client{auth: owner.auth, branch: ids[b.code]}
		at.create("/org/registers", map[string]any{"code": "R1", "name": "Counter 1"})
		at.create("/org/registers", map[string]any{"code": "R2", "name": "Counter 2"})
	}

	// Staff. One shared demo password; each counter user gets a PIN.
	var roles struct{ Data []struct{ ID, Key string } }
	must(owner.do("GET", "/iam/roles?limit=100", nil, &roles))
	role := map[string]string{}
	for _, r := range roles.Data {
		role[r.Key] = r.ID
	}
	pass := secret(14, "abcdefghjkmnpqrstuvwxyzABCDEFGHJKLMNPQRSTUVWXYZ23456789")
	type staff struct{ username, name, role, branch, pin string }
	users := []staff{
		{"qc.manager", "Lorna Dizon", "branch_manager", "QC", secret(4, "0123456789")},
		{"qc.cashier", "Paolo Reyes", "cashier", "QC", secret(4, "0123456789")},
		{"mkt.manager", "Ramon Villanueva", "branch_manager", "MKT", secret(4, "0123456789")},
		{"mkt.cashier", "Jenny Bautista", "cashier", "MKT", secret(4, "0123456789")},
		{"stock.clerk", "Carlo Mendoza", "inventory_clerk", "", ""},
		{"auditor", "Teresa Lim", "viewer", "", ""},
	}
	for _, u := range users {
		if role[u.role] == "" {
			log.Fatal("FAIL: no built-in role ", u.role)
		}
		body := map[string]any{"username": u.username, "name": u.name, "password": pass, "role_id": role[u.role], "pin": u.pin}
		if u.branch == "" {
			body["all_branches"] = true
		} else {
			body["branch_ids"] = []string{ids[u.branch]}
		}
		owner.create("/iam/users", body)
	}

	// Catalog. Makati prices are 5% higher, rounded to the peso.
	cats := map[string]string{}
	for _, it := range catalog {
		if cats[it.cat] == "" {
			cats[it.cat] = owner.create("/catalog/categories", map[string]any{"name": it.cat, "active": true})
		}
	}
	products := make([]string, len(catalog))
	for i, it := range catalog {
		products[i] = owner.create("/catalog/products", map[string]any{
			"sku": it.sku, "name": it.name, "category_id": cats[it.cat], "unit": it.unit, "barcodes": []string{it.barcode},
			"price": it.price, "branch_prices": []map[string]any{{"branch_id": ids["MKT"], "price": (it.price*105/100 + 50) / 100 * 100}},
			"track_stock": true, "status": "active",
		})
	}

	// Suppliers and opening stock, received through stock-ins so the ledger and average cost are right.
	suppliers := []string{
		owner.create("/inventory/suppliers", map[string]any{"name": "Pacific Tools Trading", "contact_person": "Arnel Cruz", "phone": "0917 555 0142", "active": true}),
		owner.create("/inventory/suppliers", map[string]any{"name": "Luzon Electrical and Plumbing Supply", "contact_person": "Grace Tan", "phone": "0918 555 0187", "active": true}),
		owner.create("/inventory/suppliers", map[string]any{"name": "Metro Building Materials", "contact_person": "Dennis Ocampo", "phone": "0919 555 0123", "active": true}),
	}
	supplierFor := map[string]int{"Hand tools": 0, "Power tools": 0, "Fasteners": 0, "Electrical": 1, "Plumbing": 1, "Paint": 2, "Building materials": 2}
	for _, b := range branches {
		at := client{auth: owner.auth, branch: ids[b.code]}
		for s, sid := range suppliers {
			var lines []map[string]any
			for i, it := range catalog {
				if supplierFor[it.cat] == s {
					qty := it.qty
					if b.code == "MKT" {
						qty = qty * 2 / 3
					}
					lines = append(lines, map[string]any{"product_id": products[i], "qty": qty * 1000, "unit_cost": it.cost})
				}
			}
			at.create("/inventory/stock-ins", map[string]any{"supplier_id": sid, "reference": fmt.Sprintf("DR-%s-%03d", b.code, s+1), "note": "Opening stock", "lines": lines})
		}
	}

	// Contractor accounts that registers can charge, an order part received, a draft order and a return.
	accounts := []map[string]any{
		{"name": "Reyes Construction", "phone": "0917 555 0311", "tax_id": "214-552-781-000", "address": "22 Kalayaan Avenue, Quezon City", "credit_limit": 50000000, "note": "Pays every 15th and 30th", "active": true},
		{"name": "Santos Builders Corp.", "phone": "0918 555 0276", "tax_id": "305-118-642-000", "address": "8 Pasong Tamo, Makati City", "credit_limit": 20000000, "active": true},
		{"name": "Dela Cruz Electrical Services", "phone": "0919 555 0458", "address": "14 Sampaguita Street, Quezon City", "credit_limit": 8000000, "active": true},
	}
	for _, a := range accounts {
		owner.create("/customers", a)
	}
	first := func(cat string, n int) (lines []map[string]any) {
		for i, it := range catalog {
			if it.cat == cat && len(lines) < n {
				lines = append(lines, map[string]any{"product_id": products[i], "qty": int64(it.qty) * 1000, "unit_cost": it.cost})
			}
		}
		return lines
	}
	qc, mkt := client{auth: owner.auth, branch: ids["QC"]}, client{auth: owner.auth, branch: ids["MKT"]}
	order := first("Hand tools", 2)
	po := qc.create("/inventory/purchase-orders", map[string]any{"supplier_id": suppliers[0], "note": "Monthly hand tools order", "lines": order})
	must(qc.do("POST", "/inventory/purchase-orders/"+po+"/order", nil, nil))
	qc.create("/inventory/stock-ins", map[string]any{"supplier_id": suppliers[0], "purchase_order_id": po, "reference": "DR-QC-050", "note": "First delivery", "lines": order[:1]})
	mkt.create("/inventory/purchase-orders", map[string]any{"supplier_id": suppliers[2], "note": "Paint for the rainy season", "lines": first("Paint", 3)})
	back := first("Electrical", 1)
	back[0]["qty"] = int64(2000)
	delete(back[0], "unit_cost")
	qc.create("/inventory/supplier-returns", map[string]any{"supplier_id": suppliers[1], "reference": "RMA-0412", "note": "Defective on arrival", "lines": back})

	fmt.Printf("Sample data added: 2 branches (QC, MKT) with 2 registers each, %d products, %d suppliers, %d customer accounts.\n", len(catalog), len(suppliers), len(accounts))
	fmt.Printf("Staff password for every user below: %s\n", pass)
	for _, u := range users {
		line := fmt.Sprintf("  %-12s %-17s %-15s", u.username, u.name, u.role)
		if u.pin != "" {
			line += "  PIN " + u.pin
		}
		fmt.Println(line)
	}
}
