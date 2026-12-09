# Roadmap

Integrated POS + Inventory for a multi-branch retail company. One website: a back office (online) and a POS that keeps selling offline and syncs when the connection returns.

Durations assume **one full-time developer**. They're ranges, not promises; re-estimate at the end of every phase.

## At a glance

| Phase | Goal | Weeks | Cumulative | Milestone / client demo |
|-------|------|-------|------------|-------------------------|
| 0 | Foundations | 2–3 | wk 3 | **M1** Sign in, set up company, branches, users, roles, settings |
| 1 | Catalog + Inventory | 3 | wk 6 | **M2** Products loaded, stock received, adjusted and counted, labels printed |
| 2 | Sales backend + sync API | 3 | wk 9 | **M3** Sales ingested from a simulated register; stock updates automatically |
| 3 | Offline-first POS | 4–5 | wk 14 | **M4** Full cashier shift with the internet cut halfway; everything syncs |
| 4 | Multi-branch operations | 2 | wk 16 | **M5** Transfers between branches; a new branch onboarded through settings |
| 5 | Reporting | 2–3 | wk 19 | **M6** Dashboard and every report, CSV and PDF, reconciled |
| 6 | Hardening, pilot, rollout | 4+ | wk 23 | **M7** Pilot branch signed off; remaining branches rolled out one by one |

```
Week   1   3   5   7   9   11  13  15  17  19  21  23
P0     ███
P1        ███
P2           ███
P3              █████
P4                   ██
P5                     ███
P6                        ██ ██  (hardening · pilot)  → rollout per branch
```

**Early value:** after M2 the client can start loading the real product list, prices and suppliers, and practise stock-ins and counts, while the POS is still being built. Go-live then starts from clean data.

---

## Phase 0: Foundations (weeks 1–3)

**Goal:** the skeleton everything else plugs into, plus sign-in and company setup.

**Build order**
1. Week 1: repository layout, Docker Compose (MongoDB replica set + API), config, logging, error format, pagination, money/quantity types, CI pipeline.
2. Week 2: module system, event bus with transactional outbox, architecture boundary test, audit log, CSV/PDF export service.
3. Week 3: users, roles, permissions, PINs, login/refresh; company, branches, registers, payment methods, tax rates, discount types, receipt settings; back office shell, branch switcher, settings screens.

**Demo (M1):** the owner signs in, creates two branches with registers and users, and a cashier can't see the other branch. The users list exports to CSV and PDF.

**Exit criteria:** branch scoping enforced on every request; a disabled module disappears from API and UI; CI green.

**Watch for:** over-building the platform layer. Only what Phase 1 needs.

---

## Phase 1: Catalog + Inventory (weeks 4–6)

**Goal:** a complete back office for products and stock.

**Build order**
1. Week 4: products, categories, units, barcodes, branch prices, promos, price history, CSV import/export.
2. Week 5: stock levels and ledger, opening stock import, suppliers, stock in with moving average cost, adjustments with approval threshold.
3. Week 6: stock counts (count sheets, variance review, posting), reorder list, barcode/shelf labels, stock card; PDF documents.

**Demo (M2):** import products, receive stock at two branches at different costs, adjust, run a count, print labels and a count sheet.

**Exit criteria:** every on-hand quantity traces exactly to ledger entries.

**Watch for:** messy client data in CSV imports. Build a clear import error report.

---

## Phase 2: Sales backend + sync API (weeks 7–9)

**Goal:** the server side of selling, ready for registers to sync into.

**Build order**
1. Week 7: shared pricing engine (prices, promos, discounts, tax, totals, rounding) with a full test suite and a WebAssembly build.
2. Week 8: sales, payments, voids, returns/exchanges, shifts, cash movements, X/Z readings, end-of-day summary.
3. Week 9: register sync API (device registration, idempotent push, change feeds, full resync, emergency file upload), stock deduction via events, sync exceptions queue, back-office sales and register status screens.

**Demo (M3):** a scripted register pushes 1,000 sales, out of order and twice over: no duplicates, exact stock. A tampered price shows up as a sync exception.

**Exit criteria:** server recalculation matches the engine on every sale.

**Watch for:** rounding rules and tax-exempt discounts. Confirm them with the client before week 7.

---

## Phase 3: Offline-first POS (weeks 10–14)

**Goal:** the cashier screen, working with or without internet.

**Build order**
1. Week 10, first two days: **spike** on a real Windows PC with Edge: SQLite in the browser at 20k products, persistent storage, silent receipt printing, offline start, deferred updates. Adjust the plan from the results.
2. Week 10–11: local database, outbox, sync client, device registration; cart, scan/search, quick-pick grid, discounts, promos, payments.
3. Week 12: shifts and cash (float, cash in/out/drop, blind close, X/Z print), receipts, reprint, voids, returns/exchanges, held orders.
4. Week 13: offline sign-in, manager approvals offline, offline data warning popup and banner, "Leave site?" guard, emergency export, shift-aware updates.
5. Week 14: automated end-to-end test with the network cut mid-shift; polish keyboard flow and speed at the counter.

**Demo (M4):** a full shift on a Windows PC, network unplugged for half of it, browser closed and reopened offline, then reconnected: everything syncs once, and cash and stock reconcile.

**Exit criteria:** no data loss in any offline scenario listed in the plan; updates only apply after shift close.

**Watch for:** spike results. If silent printing or storage behaves badly, decide early (fallbacks are documented).

---

## Phase 4: Multi-branch operations (weeks 15–16)

**Goal:** run several branches as one company.

**Build order**
1. Week 15: transfers (draft → dispatched → received, discrepancies, transfer slip PDF); stock across branches on the product page.
2. Week 16: company-wide valuation; notifications (low stock, incoming transfer, register not syncing, sync exceptions); branch onboarding checklist.

**Demo (M5):** move stock from branch A to B with a short delivery; onboard a third branch using settings and the setup guide only.

**Exit criteria:** both branch ledgers and the in-transit figure are correct.

---

## Phase 5: Reporting (weeks 17–19)

**Goal:** the numbers owners and managers run the business on.

**Build order**
1. Week 17: report data built from sale, stock and shift events, plus a rebuild command; dashboard.
2. Week 18: sales, profit, cash and loss-prevention reports.
3. Week 19: inventory reports (valuation, slow movers, reorder, supplier costs), promo usage; CSV and PDF for all.

**Demo (M6):** a seeded month across two branches, including late-synced offline sales; report totals match the raw data.

**Exit criteria:** every report reconciles, with branch and consolidated views.

---

## Phase 6: Hardening, pilot, rollout (weeks 20–23+)

**Goal:** go live safely.

**Build order**
1. Weeks 20–21: integration tests for critical flows, seed/training data, backups with a tested restore, monitoring and alerting, user guides and the counter PC setup guide, production deployment.
2. Weeks 22–23: **pilot at one branch.** Remote training, opening stock import, stock count right after go-live, daily check-ins, fix issues fast.
3. After sign-off: **roll out remaining branches one at a time** (roughly a few days to a week each, mostly data preparation and training).

**Demo (M7):** pilot branch completes a full cycle, including a real offline period, with stock and cash reconciled.

**Exit criteria:** client sign-off on the pilot.

---

## After launch (candidates, not committed)
- Purchase orders and supplier returns
- Product variants; lot/expiry tracking (depends on what the client sells)
- Customers and loyalty
- Excel exports, scheduled emailed reports
- Desktop POS app, only if browser limits become a real problem
