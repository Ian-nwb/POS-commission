# Account roles and credentials

Sample accounts for the trial installation (Render + MongoDB Atlas, database `posapp`, reseeded 10 Dec 2026).
**This file holds the passwords of the trial installation. Change them before the system holds real data.**

Sign in at the **pos-web** address on Render (`https://pos-web-xxxx.onrender.com`), never the pos-api one.

## Credentials

| Username | Password | PIN | Name | Role | Branches |
|---|---|---|---|---|---|
| `owner` | `kVz3QhThYqKnzDSxODoe` | none | Owner | Owner | All |
| `qc.manager` | `8JZwRz4Hq6L3qM` | `6335` | Lorna Dizon | Branch Manager | Quezon City (QC) |
| `qc.cashier` | `8JZwRz4Hq6L3qM` | `9635` | Paolo Reyes | Cashier | Quezon City (QC) |
| `mkt.manager` | `8JZwRz4Hq6L3qM` | `4460` | Ramon Villanueva | Branch Manager | Makati (MKT) |
| `mkt.cashier` | `8JZwRz4Hq6L3qM` | `5300` | Jenny Bautista | Cashier | Makati (MKT) |
| `stock.clerk` | `8JZwRz4Hq6L3qM` | none | Carlo Mendoza | Inventory Clerk | All |
| `auditor` | `8JZwRz4Hq6L3qM` | none | Teresa Lim | Viewer | All |

- The **password** signs in to the back office and is used once to set up a counter PC.
- The **PIN** is used at the register: cashiers sign in to the POS with it, and managers enter theirs to approve voids, returns, discounts and price overrides.
- Source files: owner login in `apps/api/.env.render`, staff list in `apps/api/.env.demo-users`.
- Change the owner password after the first sign-in (account menu, top right). The owner can reset any other user's password or PIN under Access, Users.

## What each role can and cannot do

Everyone except the Owner only sees the branches assigned to them. Data from other branches is hidden, and requests for them are refused.

### Owner
Everything, in every branch. This is the only role that can:
- Edit company, tax, payment method and discount settings
- Create and edit branches
- Create and edit roles
- Create, edit and import products, categories and prices
- Create and edit promos
- Edit sales settings (for example approval limits)

### Branch Manager (`qc.manager`, `mkt.manager`)
Runs their own branch.

**Can:**
- Sell on the POS, and approve voids, returns, manager discounts, price overrides and cash over/short at shift close (with their PIN)
- View sales, shifts, X/Z readings, end-of-day summaries and the approvals log
- Review and resolve sync exceptions
- View customer accounts and statements, add customers and set credit limits, and record customer payments
- View the dashboard and all sales, profit and loss-prevention reports for their branch
- View inventory reports (shrinkage, count variances, movement, slow and fast movers, supplier costs)
- Create purchase orders, receive stock against them, and return stock to suppliers
- Receive stock, create adjustments and approve adjustments above the limit
- Start stock counts, enter counts and post them
- Create, dispatch and receive transfers
- Create and edit suppliers; edit reorder levels, shelf locations, opening stock and inventory settings
- Create and edit registers; set up and revoke counter PCs; import emergency exports
- View, create and edit users in their branch, and reset their passwords and PINs. They can't give anyone a permission they don't have themselves, and can't touch the Owner.

**Cannot:**
- Change products, categories, prices or promos
- Change company, tax, payment or discount settings, or sales settings
- Create or edit branches or roles
- See other branches

### Cashier (`qc.cashier`, `mkt.cashier`)
Point of sale only.

**Can:**
- Open and close shifts (blind cash count), ring up sales, take payments, hold and recall orders
- Cash in, cash out and cash drop
- Start a void, return, discount or price override, which a manager then approves with their PIN
- Charge a sale to a customer account, up to the customer's remaining credit

**Cannot:**
- Approve their own voids, returns, manager discounts or price overrides
- Use the back office beyond their own account (no sales history, reports, stock, products or users)
- See other branches

### Inventory Clerk (`stock.clerk`)
Stock work, in all branches.

**Can:**
- Create purchase orders, receive stock (stock in) and return stock to suppliers
- Create stock adjustments (above the approval limit they wait for a manager)
- Start stock counts and enter counted quantities
- Create, dispatch and receive transfers
- Create and edit suppliers
- View inventory reports

**Cannot:**
- Post stock counts (apply variances to stock), or approve adjustments
- Sell, or see sales, the dashboard or sales reports
- Edit reorder levels, shelf locations, opening stock or inventory settings
- Change products, prices, users or any settings

### Viewer (`auditor`)
Read-only, in all branches.

**Can:**
- View sales, shifts, readings, end-of-day summaries and the approvals log
- View the dashboard and all sales, profit and loss-prevention reports
- View inventory reports
- View customer accounts and statements
- Export reports to CSV and PDF

**Cannot:**
- Change anything: no selling, stock work, products, users or settings

## Sample data in this installation

- Company: Northgate Hardware Supply (sample name), VAT 12% (prices include VAT), payments Cash, GCash, Card and Charge account (sells on credit to customer accounts)
- Branches: Quezon City (QC) and Makati (MKT), each with registers R1 "Counter 1" and R2 "Counter 2"
- 30 hardware products in 7 categories; Makati prices are 5% higher
- 3 suppliers; opening stock received at both branches
- Purchase orders: PO-000001 in Quezon City, partly received; PO-000001 in Makati, a draft. Supplier return SR-000001 in Quezon City (two defective items)
- 3 customer accounts: Reyes Construction (limit 500,000), Santos Builders Corp. (200,000) and Dela Cruz Electrical Services (80,000), each with about 30 charged sales and one payment
- Three weeks of history up to today on all 4 registers: about 2,050 sales with cash, GCash, card and account payments, voids, returns (some defective, not restocked), safe drops and a few small cash shortages signed off by the manager
- Promos: "Paint week, 10% off" (all branches) and a cement promo price in Quezon City
- A transfer from Quezon City to Makati that arrived two bulbs short, a paint count in Makati with one tin missing, two adjustments, restocking deliveries, and reorder points and shelf locations for every product (a few products sit below their reorder point)
- No register has a PC registered: set up real counter PCs with the counter PC setup guide

Roles can be changed or new ones added by the Owner under Access, Roles. Built-in roles are created once, so later changes to their defaults don't reach an existing database. This database was created fresh on 10 Dec 2026, so its Branch Manager and Viewer roles already include the customer account permissions.
