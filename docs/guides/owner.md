# Owner guide

The Owner role can do everything in every branch. Do the first setup in this order. Each step needs the ones before it.

## 1. Company and sales settings

- **Settings → Company**: the legal name, tax ID and address printed on receipts, the currency, and the default timezone.
- **Settings → Tax rates**: the rates you use; mark the default for new products.
- **Settings → Payment methods**: cash, cards, e-wallets, bank transfer. The POS only records the method and an optional reference; it doesn't process card payments. Add one with the type **Charge to account** to sell on credit.
- **Sales → Customer accounts**: customers allowed to buy on credit, each with a credit limit (0 means they can't be charged).
- **Settings → Discount types**: the discounts cashiers may apply, whether each needs a manager's approval, and whether it removes tax.
- **Settings → Sales**: receipt and register options. Registers pick up changes at their next sync.

## 2. Branches and registers

- **Settings → Branches**: each store or warehouse, with its code (it appears in receipt and document numbers) and timezone.
- **Settings → Registers**: the counters of each branch.
- **Settings → Branch setup** shows, for the branch in the top bar, what is still missing before it can trade.

## 3. People

- **Access → Roles**: the built-in roles are Owner, Branch Manager, Cashier, Inventory Clerk and Viewer. Adjust their permissions or add your own.
- **Access → Users**: add each person with a role, the branches they work in, and a PIN for the register. A manager needs a PIN to approve on the registers.

## 4. Products and prices

- **Catalog → Categories**, then **Catalog → Products**: SKU, barcodes, unit (piece or weighed), price, tax rate, and whether it tracks stock. A branch can have its own price for a product.
- Many products at once: use the import on the Products page.
- **Catalog → Promos**: promo prices with start and end dates; registers apply them automatically.
- **Catalog → Labels**: print shelf and barcode labels.

## 5. Opening stock

For each branch, **Inventory → Stock → Import opening stock**: quantities on hand and their cost. Do this once, just before the branch starts trading, and do a count soon after go-live.

## 6. Counter PCs

Set up each register PC with [the counter PC setup guide](counter-pc-setup.md). Then run one test shift per register, including a few minutes offline.

## Running the business

- **Dashboard**: today against yesterday for all branches, or one branch.
- **Reports → All reports**: sales, profit, promotions, cash, loss prevention and inventory, for one branch or all of them, with CSV and PDF export. Gross profit uses the average cost of the stock sold. Products that don't track stock count at zero cost.
- **Reports → Stock valuation**: stock value per branch at average cost, including stock in transit.
- **Sales → Approvals log** and the loss prevention reports show who voided, returned, discounted or overrode prices, and who approved it.

## Good habits

- Check **Sales → Register status** and **Sync exceptions** at least weekly.
- Remove access as soon as someone leaves: set the user to **Archived** under Access → Users. Their past sales stay in the reports.
- Revoke a register PC at once if it's lost or stolen.
- Backups and restores of the database are covered in [Deploying](../deploy.md).
