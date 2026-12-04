# POS-commission
# POS + Inventory System — Hardware Supplies Store

> Custom system built for a single client (one owner, one store to start). Not a SaaS.

> Simple, modular, decoupled. Ship a small core now; add features as plug-in modules later.
> Target host: **Render** (PaaS). Prices checked Dec 2026, USD; PHP at ~₱58/USD (approx.).

---

## 1. Goals

- Fast counter checkout for walk-in buyers **and** contractors.
- Handle hardware realities: items sold by **piece, box, meter, kilo, sack, length**; thousands of small SKUs; sizes; frequent price changes (steel, cement, wire).
- Accurate stock: every sale, return, delivery, and adjustment moves stock.
- Each feature is its own module → new features are added, not wired in.
- Cheap on day one; scales by changing the Render plan, not the code.

---

## 2. Hardware-Specific Needs (what makes this different from a generic POS)

| Need | Example | How the system handles it |
|---|---|---|
| Multiple units per item | Screws bought per **box of 100**, sold per **piece** or per box | Base unit + unit conversions (`1 BOX = 100 PC`), each sellable unit has its own price |
| Fractional quantities | 2.5 m electrical wire, 1.75 kg nails | Decimal quantity (`Decimal(12,3)`) everywhere |
| Cut-from-roll / length items | Wire, chain, hose, rope sold by meter from a 150 m roll | Stock kept in meters; roll is a purchase unit |
| Sizes / specs | PVC pipe ½", ¾", 1"; plywood ¼", ½" | Product variants (or one SKU per size in MVP) |
| Price tiers | Retail vs contractor/wholesale price | Price level per customer type |
| Quotations | Contractor asks for estimate of a materials list | Quotation → convert to sale |
| Frequent price changes | Cement, rebar, GI sheets | Bulk price update by category / % with price history |
| Big catalog, small items | 3,000+ SKUs | Fast search by name/SKU/barcode/alias, shelf/bin location |
| Items without barcodes | Loose bolts, nails per kilo | Quick-pick buttons / short codes |
| Delivery | Cement, hollow blocks, lumber | Delivery receipt + status (Phase 2) |
| Charge accounts | Regular contractors pay weekly | Customer credit/AR (Phase 2) |
| Warranty / serials | Power tools, generators | Serial number capture on sale (Phase 2) |

---

## 3. Architecture — Modular Monolith

```
apps/
  web/                  React + Vite (POS screen + admin)  → Render Static Site
  api/                  Express + TypeScript               → Render Web Service
    src/
      core/             config, db (Prisma), logger, auth middleware, event bus, error handler
      modules/
        auth/           users, roles
        catalog/        products, categories, units, unit conversions, price levels
        inventory/      stock levels, movements, receiving, adjustments
        sales/          cart, checkout, receipts, voids
        quotations/     quotes, convert-to-sale
        reports/        read-only queries (listens to events)
      app.ts            registers modules
packages/
  shared/               DTO types + zod schemas shared by web and api
```

Each module: `controller → service → repository`, `dto`, `validators`.

### Decoupling rules

| Rule | Why |
|---|---|
| Modules never import another module's service/repository | No hidden coupling |
| Cross-module talk = **events** (`sale.completed`, `stock.low`, `price.changed`) or a small **public interface** (`catalog.resolveUnit(productId, unitId)`) | Swap/extend without touching callers |
| Each module owns its tables | Clear data ownership |
| Module self-registers: `registerModule(app, bus)` | Turn features on/off as the client buys add-ons |
| All stock math in **base unit** | Conversions happen only at the edges (UI / sale line) |

### Event flow — checkout

```
POST /sales/checkout
  sales.service → saves Sale + SaleItems (qty + unit + baseQty)     [1 transaction]
               → emits sale.completed { saleId, items[{productId, baseQty}] }
inventory      → StockMovement(OUT, baseQty) per item
               → if stock <= reorderLevel → emits stock.low
reports        → updates daily summary
```

MVP uses an in-process typed event bus. Later swap `core/event-bus` to Redis/Valkey or BullMQ — modules don't change. Use an outbox table once the bus goes async so stock deduction is never lost.

---

## 4. Features

### Phase 1 — MVP (launch)

**Auth & Users**
- Login (JWT, httpOnly cookie)
- Roles: `ADMIN`, `CASHIER`, `STOCKMAN`
- Change password

**Catalog**
- Products: SKU, barcode (optional), name, aliases (e.g. "yero" = GI sheet), category, brand, size/spec, shelf/bin location, active flag
- **Units of measure**: base unit + alternate units with conversion (`BOX → 100 PC`, `ROLL → 150 M`, `SACK → 40 KG`)
- Price per sellable unit
- **Two price levels**: Retail, Contractor/Wholesale
- Categories (Electrical, Plumbing, Construction, Paint, Tools, Fasteners, Lumber…)
- **Bulk price update**: by category or selection, set amount or ± %
- Price history (who changed, old → new)
- Search by name / alias / SKU / barcode / size

**Inventory**
- Current stock in base unit, shown in any unit (`1,250 PC = 12 BOX + 50 PC`)
- **Receiving / stock-in** with supplier name, cost per unit, reference (DR/invoice no.)
- Manual adjustment with reason (damaged, lost, count correction, used in-house)
- Movement ledger (IN / OUT / ADJUST — who, when, why, reference)
- Reorder level + low-stock list
- Stock count sheet (printable by shelf/category)

**POS / Sales**
- Cart: search, barcode scan (USB scanner = keyboard), or quick-pick for loose items
- Pick unit per line (PC / BOX / M / KG), decimal quantity
- Price level toggle (Retail / Contractor) per sale
- Line discount, whole-sale discount (admin approval above a limit)
- Payment: cash with change, GCash/Maya/card/bank transfer recorded as reference (no gateway yet)
- Customer name/contact (optional, free text in MVP)
- Receipt: browser print, 58/80mm thermal or A4/half-letter
- Void sale (admin, restores stock)
- Sales history filter by date / cashier / payment

**Quotations**
- Build a quote from catalog (same cart UI), customer name, validity date
- Print/PDF quote
- Convert quote to sale (re-checks current price and stock)

**Reports**
- Daily/weekly sales, transactions, by payment method
- Top-selling items and categories
- Inventory value (qty × cost), by category
- Low stock / out of stock
- Gross profit per item (sell − cost)
- CSV export

**System**
- Audit log: voids, adjustments, price changes, discounts above limit
- Store settings: name, address, TIN, receipt footer, discount limit

### Phase 2 — Add-on modules

| Module | Features |
|---|---|
| `customers` | Customer records, type (walk-in/contractor), default price level, purchase history |
| `credit` | Charge accounts (utang), credit limit, statement of account, partial payments, aging |
| `suppliers` | Supplier list, purchase orders, receive against PO, supplier price list |
| `deliveries` | Delivery receipt, address, schedule, status (pending/out/delivered), delivery fee |
| `returns` | Partial returns/exchanges tied to original receipt, restock or mark defective |
| `shifts` | Cash drawer open/close, starting cash, X/Z reading, over/short |
| `variants` | Parent product with size/color variants and per-variant stock |
| `serials` | Serial no. + warranty end date for power tools/equipment |
| `tax` | VAT-inclusive/exclusive, VAT-exempt, senior/PWD discount rules |
| `notifications` | Low-stock and credit due alerts (email/Telegram), listens to events |

### Phase 3 — Scale-up

- Multi-branch / warehouse: stock per location, transfers
- Offline POS (PWA + IndexedDB queue, sync when back online) — useful for brownouts
- Payment gateway (PayMongo / Xendit) for GCash/Maya/cards
- Materials estimator (e.g. sqm wall → hollow blocks, cement, sand)
- Reorder suggestions based on sales velocity
- Dashboard charts
- Hardware: cash drawer kick, ESC/POS direct printing, label/barcode printing for shelf items

> BIR note: if the store needs official receipts/sales invoices from this system, BIR CAS/POS accreditation and permit rules apply. Until handled, print **"This is not an official receipt"** and keep the store's manual/registered invoices.

---

## 5. Data Model (MVP)

```
User            (id, name, email, passwordHash, role, active, createdAt)
Category        (id, name)
Unit            (id, code, name)                         -- PC, BOX, M, KG, SACK, ROLL, FT, GAL
Product         (id, sku, barcode?, name, aliases[], categoryId, brand?, spec?,
                 baseUnitId, location?, reorderLevel, avgCost, active,
                 createdAt, updatedAt)
ProductUnit     (id, productId, unitId, factor,          -- factor = base units per this unit
                 barcode?, isDefaultSale)
ProductPrice    (id, productUnitId, level[RETAIL|CONTRACTOR], price)
PriceHistory    (id, productUnitId, level, oldPrice, newPrice, userId, createdAt)
StockLevel      (productId PK, quantity)                 -- base unit, Decimal(12,3)
StockMovement   (id, productId, type[IN|OUT|ADJUST], baseQty, unitCost?, reason?,
                 refType?[SALE|VOID|RECEIVE|ADJUST], refId?, refNo?, supplier?,
                 userId, createdAt)
Sale            (id, receiptNo, cashierId, customerName?, priceLevel, subtotal,
                 discount, total, paymentMethod, paymentRef?, amountTendered,
                 change, status[COMPLETED|VOIDED], createdAt)
SaleItem        (id, saleId, productId, productUnitId, nameSnapshot, unitSnapshot,
                 qty, factor, baseQty, priceSnapshot, costSnapshot, discount, lineTotal)
Quotation       (id, quoteNo, customerName, contact?, priceLevel, validUntil, total,
                 status[OPEN|CONVERTED|EXPIRED], saleId?, userId, createdAt)
QuotationItem   (id, quotationId, productId, productUnitId, qty, price, lineTotal)
AuditLog        (id, userId, action, entity, entityId, data JSON, createdAt)
Setting         (key PK, value)
```

- Money `Decimal(12,2)`; quantities `Decimal(12,3)`. Never floats.
- `baseQty = qty × factor` stored on every sale line → stock math is one unit only.
- Snapshots (name, unit, price, cost) keep old receipts and profit reports correct after price edits.
- `StockLevel` updated in the same transaction as each `StockMovement`; ledger is the source of truth.

---

## 6. Tech Stack

| Layer | Choice |
|---|---|
| Frontend | React + Vite + TypeScript, TanStack Query, Tailwind |
| Backend | Node.js + Express + TypeScript |
| Validation | zod (shared package) |
| ORM / DB | Prisma + PostgreSQL (`pg_trgm` for fuzzy product search) |
| Money/qty math | `decimal.js` / Prisma `Decimal` |
| Cache / bus (later) | Render Key Value (Redis-compatible) |
| Container | Dockerfile for api (Render builds it) |

---

## 7. Render Deployment

```yaml
# render.yaml
services:
  - type: web
    name: hw-pos-api
    runtime: docker
    dockerfilePath: ./apps/api/Dockerfile
    plan: starter            # 0.5 CPU / 512 MB
    healthCheckPath: /health
    preDeployCommand: npx prisma migrate deploy
    envVars:
      - key: DATABASE_URL
        fromDatabase: { name: hw-pos-db, property: connectionString }
      - key: JWT_SECRET
        generateValue: true
      - key: CORS_ORIGIN
        sync: false

  - type: web
    name: hw-pos-web
    runtime: static
    rootDir: apps/web
    buildCommand: npm ci && npm run build
    staticPublishPath: dist
    routes:
      - type: rewrite
        source: /*
        destination: /index.html
    envVars:
      - key: VITE_API_URL
        sync: false

databases:
  - name: hw-pos-db
    plan: basic-256mb
```

> Render renamed compute plans in Aug 2026 — confirm plan IDs in the dashboard before first deploy.

---

## 8. Hosting Cost (Render)

Render prices used:
- Workspace: Hobby $0 (5 GB bandwidth), Pro $25/mo (25 GB); extra bandwidth $0.15/GB
- Web service: Free $0 · 0.5 CPU/512 MB **$7** · 1 CPU/2 GB **$25**
- Postgres: Free (1 GB, **expires after 30 days**) · 256 MB **$6** · 1 GB RAM **$19** · 2 GB **$40**; storage $0.30/GB
- Key Value: 256 MB **$10**
- Static site: $0

| Tier | Setup | USD / mo | ≈ PHP / mo |
|---|---|---|---|
| **Dev / Demo** | Free web + Free Postgres + static | $0 | ₱0 |
| **Launch (1 store)** | Hobby, 512 MB web ($7), PG 256 MB ($6) + 5 GB ($1.50) | **~$15** | **~₱870** |
| **Recommended (3k+ SKUs, 3–5 users)** | Hobby, 2 GB web ($25), PG 1 GB ($19) + 10 GB ($3) | **~$47** | **~₱2,700** |
| **Multi-branch (later)** | Hobby, 2 GB web ($25), PG 2 GB ($40) + 20 GB ($6), KV ($10) | **~$81** | **~₱4,700** |

Notes:
- Free web services sleep when idle → slow first load. Not for a live counter; use ≥ $7 plan.
- Free Postgres expires after 30 days → demo only.
- Cloud POS needs internet at the counter; keep a mobile hotspot backup until offline mode (Phase 3).
- Custom domain ~₱700–1,000/yr separate.

---

## 9. Pricing to Client (suggested, PHP)

One-time build + monthly care. The client owns the system; you host and maintain it.

| Package | Scope | Build Fee | Monthly (hosting + maintenance) |
|---|---|---|---|
| **Basic** | Phase 1 MVP (units, price levels, quotations), 1 store, up to 3 users | ₱45,000 – ₱65,000 | ₱2,000 |
| **Standard** | MVP + customers, credit (utang), suppliers/PO, returns | ₱90,000 – ₱120,000 | ₱3,500 |
| **Plus** | Standard + deliveries + multi-branch + offline POS | ₱160,000+ | ₱6,000+ |

- Extra Phase 2 module: **₱8,000 – ₱18,000** each (credit and deliveries on the higher end)
- **Product data encoding/import** (from their Excel/price list): ₱3,000–₱8,000 depending on SKU count, or free if they give a clean template
- Includes: deployment, 30-day bug warranty, staff training (1 session)
- Monthly covers: Render cost, backup checks, minor fixes, monitoring

**Ownership / handover (put in the contract)**
- Render account and domain registered under the **client's** name/email (client pays Render directly, or you bill it at cost inside the monthly fee)
- Source code: delivered to client on full payment, or licensed — state which
- If maintenance stops: you hand over repo access, DB backup, and deploy notes

> Starting points, not quotes — adjust to local rates and client size.

---

## 10. Milestones (MVP)

| Week | Deliverable |
|---|---|
| 1 | Repo, Docker, Prisma schema, auth, Render pipeline |
| 2 | Catalog: units/conversions, price levels, bulk price update, product import (CSV) |
| 3 | Inventory: receiving, adjustments, ledger, low stock, count sheet |
| 4 | POS screen, unit picker, decimal qty, checkout, receipts, void |
| 5 | Quotations, reports, audit log, settings |
| 6 | Data import of client catalog, UAT at the store, fixes, go-live |

---

## 11. Adding a Feature Later (checklist)

1. Create `modules/<name>/` (controller, service, repository, dto, validators).
2. Add its tables to Prisma; migrate.
3. Subscribe to events it needs (`sale.completed`, `stock.low`, `price.changed`).
4. Emit its own events if others might care (e.g. `credit.payment.received`).
5. Register in `app.ts` behind a feature flag in `Setting`.
6. Add the page in `web` behind role + feature check.

No changes to existing modules required.

---

## 12. Questions to Ask the Store Owner

- How many SKUs roughly? Do they have an existing list (Excel/price list)?
- Which items are sold in multiple units (box/piece, roll/meter, sack/kilo)?
- Do they give contractor/wholesale prices? How many price levels?
- Do they allow utang/charge accounts now? How do they track it?
- Do they deliver? Own truck or third-party?
- How many cashiers/terminals? Barcode scanner and thermal printer already?
- Stable internet at the store?
- Do they need BIR-accredited receipts from this system?
