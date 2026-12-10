# User guide: everything you can do

This guide lists every task the system supports, who can do it and where to find it. The step-by-step details for each job are in the role guides:

- [Cashier](cashier.md): the register, from opening a shift to closing it
- [Branch manager](branch-manager.md): approvals, cash, sync, staff and reports for a branch
- [Inventory clerk](inventory-clerk.md): receiving, adjustments, transfers, counts and reordering
- [Owner](owner.md): first setup and running the business
- [Counter PC setup](counter-pc-setup.md): preparing a register PC

## How the system is laid out

There is one website with two parts:

- **The back office**, for managers, clerks and the owner. Sign in with your username and password. The menu on the left is grouped into Overview, Sales, Inventory, Catalog, Reports, Access and Settings. Click a group name to open it; one group is open at a time, and the group of the page you're on opens by itself. **Collapse** at the bottom shrinks the menu to icons. You only see the pages your role allows.
- **The POS (register)**, for selling at the counter. It runs on a counter PC that has been registered to one register of one branch. Cashiers sign in with their name and PIN. It keeps working when the internet is down.

Things you see on every back-office page:

- **Branch switcher** (top bar): the branch you're working in. Stock, sales, shifts and documents are shown for that branch. You can only pick branches you've been given.
- **Notifications** (the bell): low stock, transfers on their way to you, registers that stopped syncing and sync exceptions. Opening one switches to its branch.
- **Account menu** (top right): your name, **Change password** and **Sign out**.
- **Lists**: every list can be searched, filtered, sorted by clicking a column header, paged, and exported to **CSV** or **PDF**. Exports contain exactly what the list shows.

## Who can do what

| Role | In short |
|---|---|
| Owner | Everything, in every branch |
| Branch Manager | Runs their branches: selling, approvals, shifts, sync, stock, customer accounts, registers, staff and reports. Can't change products, prices or company settings |
| Cashier | The register only |
| Inventory Clerk | Purchase orders, receiving, supplier returns, adjustments, counts, transfers, suppliers and inventory reports. Can't post counts or approve adjustments |
| Viewer | Read-only: sales, stock, reports and exports |

The Owner can change any role or create new ones under **Access → Roles**.

## What do you want to do?

### At the register

| Task | How | Who |
|---|---|---|
| Open a shift | Sign in with your PIN, count the drawer, enter the float | Cashier, Manager |
| Sell an item | Scan the barcode, or **F2** and type part of the name or SKU | Cashier, Manager |
| Sell by weight or length | Change the line's quantity to a decimal, e.g. 0.750 kg or 2.5 m | Cashier, Manager |
| Change a quantity, remove a line | Select the line | Cashier, Manager |
| Discount one item | Select the line, add an item discount (some need a manager) | Cashier, Manager |
| Discount the whole order | **F8** (some need a manager) | Cashier, Manager |
| Sell at a different price | Select the line, **Override price**. Needs a manager | Cashier with approval |
| Apply a promotion | Nothing to do: active promos apply by themselves | Automatic |
| Put a customer's name on the receipt | **F9** | Cashier, Manager |
| Take payment | **F12**, choose the method, enter the amount received | Cashier, Manager |
| Split a payment | Add a second method for the rest | Cashier, Manager |
| Record a card, GCash or transfer payment | Choose the method and enter the reference. The POS records it; it doesn't charge the card | Cashier, Manager |
| Charge a sale to a customer account | **F12** → the charge-to-account method → choose the customer. Refused above their remaining credit. The customer signs the receipt | Cashier, Manager |
| Reprint a receipt | **Print again** after the sale | Cashier, Manager |
| Park an order and serve the next customer | **F4** to hold, **F6** to recall | Cashier, Manager |
| Cancel the current order | **Esc** | Cashier, Manager |
| Void a completed sale | **F10** → Sales and returns → find the sale → **Void sale**. Needs a manager | Cashier with approval |
| Take back items | **F10** → Sales and returns → **Return items**, choose whether each goes back to stock. Needs a manager | Cashier with approval |
| Add change to the drawer | **F10** → **Cash in** | Cashier, Manager |
| Pay something out of the drawer | **F10** → **Cash out**, with the reason | Cashier, Manager |
| Move excess cash to the safe | **F10** → **Cash drop** | Cashier, Manager |
| Check the shift so far | **F10** → **Print X-reading** | Cashier, Manager |
| Close the shift | **F10** → **Close shift**, count notes and coins (the expected amount shows after you count). Over or short above the limit needs a manager | Cashier, Manager |
| Approve on a cashier's register | Enter your PIN when the register asks. Works offline | Manager |
| Keep selling with no internet | Keep going. A red bar shows what's waiting to sync. Don't clear browser data or close the window until it turns green | Cashier, Manager |

Returns at the register only work for sales made on that register. For other receipts, call the branch manager. Returns of a sale charged to an account are credited back to the account, not paid in cash.

### Daily checks and sales

| Task | Where | Who |
|---|---|---|
| See today against yesterday, per branch, open shifts, last 14 days | **Overview → Dashboard** | Owner, Manager, Viewer |
| Look up a sale, see its lines, payments and approvals | **Sales → Sales** | Owner, Manager, Viewer |
| See shifts and print an X- or Z-reading | **Sales → Shifts** | Owner, Manager, Viewer |
| Print the day's summary for a branch | **Sales → End of day** | Owner, Manager, Viewer |
| See every manager approval | **Sales → Approvals log** | Owner, Manager, Viewer |
| Fix records the server couldn't fully match (price differences, unknown products, over-returns, cash counts) | **Sales → Sync exceptions** → review → resolve with a note | Owner, Manager |
| Check each register's last sync and unsynced records | **Sales → Register status** | Owner, Manager |
| Add a customer who buys on credit, set their credit limit | **Sales → Customer accounts** → New customer | Owner, Manager |
| See who owes money, and a customer's statement | **Sales → Customer accounts** (filter: With a balance) → open the customer | Owner, Manager, Viewer |
| Record a payment from a customer, download their statement | Open the customer → **Record payment**, **Statement PDF** | Owner, Manager |

### Products and prices

| Task | Where | Who |
|---|---|---|
| Add or edit a product (SKU, barcodes, unit, price, tax, stock tracking) | **Catalog → Products** | Owner |
| Give a branch its own price | The product's branch prices | Owner |
| See a product's price history | Open the product | Owner |
| Add many products at once | **Catalog → Products** → import | Owner |
| Group products | **Catalog → Categories** | Owner |
| Run a sale price or percentage off, for some dates, branches, products or categories | **Catalog → Promos** | Owner |
| Print shelf and barcode labels | **Catalog → Labels** | Owner, Manager, Clerk |
| Stop selling a product but keep its history | Set the product to Archived | Owner |

### Stock

| Task | Where | Who |
|---|---|---|
| See what's on hand, low or negative | **Inventory → Stock** | Owner, Manager, Clerk, Viewer |
| See every movement of a product, its costs, and stock at other branches | Click the product on the Stock page | Owner, Manager, Clerk |
| Load a new branch's opening stock | **Inventory → Stock** → Import opening stock | Owner, Manager |
| Order from a supplier | **Inventory → Purchase orders** → new → **Mark as ordered** | Owner, Manager, Clerk |
| Receive a delivery | **Inventory → Stock in** → new, or open the purchase order → **Receive delivery** | Owner, Manager, Clerk |
| Send damaged or wrong goods back to a supplier | **Inventory → Supplier returns** → new | Owner, Manager, Clerk |
| Write off damaged, expired or lost stock, or add found stock | **Inventory → Adjustments** → new | Owner, Manager, Clerk |
| Approve an adjustment above the limit | Open the adjustment → Approve or Reject | Owner, Manager |
| Send stock to another branch | **Inventory → Transfers** → new → **Dispatch** | Owner, Manager, Clerk |
| Receive a transfer and record what arrived | Open the transfer → **Receive** | Owner, Manager, Clerk |
| Count the shelves | **Inventory → Stock counts** → start (whole branch, a category or a shelf) → enter counts | Owner, Manager, Clerk |
| Apply a count to stock | Open the count → **Post** | Owner, Manager |
| Know what to order | **Inventory → Reorder list** | Owner, Manager, Clerk |
| Set reorder point, order quantity and shelf location | Click the product on the Stock page | Owner, Manager |
| Keep a supplier list | **Inventory → Suppliers** | Owner, Manager, Clerk |
| Change inventory options such as the adjustment approval limit | **Settings → Inventory** | Owner, Manager |
| See what the stock is worth | **Reports → Stock valuation** | Owner, Manager, Viewer |

### People and access

| Task | Where | Who |
|---|---|---|
| Add a user, give a role and branches | **Access → Users** | Owner, Manager (own branches) |
| Set or reset a PIN for the register | **Access → Users** → Set PIN | Owner, Manager |
| Reset someone's password | **Access → Users** | Owner, Manager |
| Remove someone's access, keeping their history | Set the user to Archived | Owner, Manager |
| Change what a role may do, or create a role | **Access → Roles** | Owner |
| Change your own password | Account menu → Change password | Everyone |

A manager can't give anyone a permission they don't have themselves, and can't change the Owner.

### Branches, registers and counter PCs

| Task | Where | Who |
|---|---|---|
| Add or edit a branch (code, name, address, timezone) | **Settings → Branches** | Owner |
| See what a branch still needs before trading | **Settings → Branch setup** | Owner, Manager |
| Add or edit a register | **Settings → Registers** | Owner, Manager |
| Set up a counter PC | [Counter PC setup](counter-pc-setup.md), then register it under **Sales → Register status** | Owner, Manager |
| Retire a lost, stolen or replaced PC | **Sales → Register status** → **Revoke** | Owner, Manager |
| Recover sales from a register that can't sync | On the register, export the unsynced records; in the back office, **Sales → Register status** → **Import emergency export**. Importing twice is safe | Owner, Manager |

### Company and sales settings

| Task | Where | Who |
|---|---|---|
| Company name, tax ID, address, currency, timezone, receipt details | **Settings → Company** | Owner |
| Tax rates and the default rate | **Settings → Tax rates** | Owner |
| Payment methods and whether they need a reference; a **Charge to account** method for selling on credit | **Settings → Payment methods** | Owner |
| Discounts cashiers may give, which need a manager, which remove tax | **Settings → Discount types** | Owner |
| Approval limits and register options | **Settings → Sales** | Owner |

Registers pick up setting, price, product and user changes at their next sync.

## Reports

**Reports → All reports** lists them all. Each report has the filters that apply to it (period, branch, register, cashier, category), sortable columns, totals at the bottom, and CSV and PDF export. Reports cover every branch you can access.

| Group | Report | What it answers |
|---|---|---|
| Sales | Sales summary | Sales, returns, discounts and tax by day, week or month |
| | Period comparison | This period against the same number of days just before it |
| | Sales by product | Quantity and net sales per product, net of returns |
| | Sales by category | Quantity and net sales per category |
| | Sales by branch | Branches side by side, with average sale and gross profit |
| | Sales by cashier | Sales, average sale, discounts and returns per cashier |
| | Sales by payment method | Received and refunded per payment method |
| | Sales by hour of day | Peak hours, for staffing |
| Profit | Gross profit and margin | Net sales, cost and margin by product, category or branch, at average cost |
| Promotions | Promotions and discounts | How often each promo and discount was used and what it gave away |
| Cash | Shift history | Every shift with its float, expected and counted cash |
| | Cash over/short by cashier | Closed shifts that were over or short |
| | Cash in, out and drops | Every cash movement with its reason |
| | End-of-day summary | One branch, one day: sales, payments and cash |
| Loss prevention | Voids, returns, discounts and overrides by cashier | Each cashier's voids, refunds, discounts and prices below list |
| | Voided sales | Who voided each sale, who approved it and why |
| | Returns | Every return with its reason and approver |
| | Price overrides | Lines sold below or above list price, with the reason |
| | Adjustments by reason | Stock written off or found: shrinkage |
| | Stock count variances | What each posted count found short or over |
| | Transfer discrepancies | Transfers that arrived short or over |
| | Approvals log | Every manager approval on the registers |
| Inventory | Stock on hand | Current stock of a branch, with low and negative filters |
| | Stock valuation | Stock value per branch at average cost, including in transit |
| | Reorder list | Products at or below their reorder point |
| | Slow-moving and dead stock | Stock that hasn't sold in a chosen number of days |
| | Fast movers | Best sellers and what's left |
| | Stock movement summary | Received, sold, transferred, adjusted and counted per product |
| | Stock in by supplier | Deliveries and their value per supplier |
| | Supplier last cost | The latest cost each supplier delivered each product at |

Sales and profit reports need the reports permission; cash reports need sales access; inventory and stock-loss reports need the inventory reports permission. Cashiers see none of them.

## Common situations

| Situation | What to do |
|---|---|
| A cashier forgot their PIN | Manager sets a new one under Access → Users. It reaches the register at the next sync |
| Someone leaves the company | Archive the user at once |
| The internet is down at a branch | Keep selling. Don't clear browser data. Check Register status once it's back |
| A register PC breaks | Export unsynced records if it still starts, revoke it, set up a replacement, import the export |
| A delivery was entered wrong | A saved stock in can't be edited; correct it with an adjustment |
| Stock shows negative | Look for an unrecorded delivery, a wrong count or the wrong item scanned, then fix it with a stock in, count or adjustment |
| A price changed | Edit the product; registers pick it up at the next sync. Sales already rung keep their price |
| A sync exception appears | Review it with the cashier and resolve it with a note. The sale is never lost |
| The drawer doesn't match at closing | Recount first; if still different, a manager signs it off. It shows in Cash over/short |
| A transfer arrived short | Receive it with the quantities that arrived; it shows in Transfer discrepancies |
| A delivery arrived short against an order | Receive what arrived; the order stays Partly received until the rest comes, or cancel it |
| A customer's charge is refused at the register | They're near their credit limit. They pay another way, or the office records their payment or raises the limit |
| Planning orders | Reorder list, Fast movers and Slow-moving stock, then Supplier last cost |
| Checking a cashier | Voids, returns, discounts and overrides by cashier, Cash over/short, Approvals log |
