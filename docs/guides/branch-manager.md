# Branch manager guide

The top bar of the back office shows which branch you're working in. Most pages show that branch only; change it with the branch switcher. Reports can cover every branch you have access to.

## Every day

- **Dashboard**: today's sales against yesterday, sales per branch, open shifts and the last 14 days.
- **Notifications** (the bell): low stock, incoming transfers, registers that stopped syncing, and sync exceptions. Opening one switches to its branch.
- **Sales → Register status**: each register's last sync and unsynced records. A register is flagged when it hasn't synced for 4 hours while it still has records to send or a shift open.

## Approvals on the register

Cashiers call you for voids, returns, discounts, price overrides and cash over/short at closing. Enter your PIN on their register; it works offline.
- You need a PIN. The owner (or another manager with user access) sets it under Access → Users → **Set PIN**; it reaches the registers at their next sync.
- Each approval is recorded under **Sales → Approvals log**, with the cashier, the approver, the amount and the reason.

## Shifts and cash

- **Sales → Shifts**: every shift with its float and payment totals. Open a shift for its X-reading, or its Z-reading once it's closed.
- When a drawer is over or short at closing, check the count with the cashier before you sign it off.
- **Sales → End of day**: one branch, one day: sales, payment methods, cash expected and counted. Print it with the day's cash.

## Sync exceptions

**Sales → Sync exceptions** lists register records the server accepted but couldn't fully match. Examples: a price that differs from the server's price at that time, an unknown product, a return of more than was sold, or a cash count that doesn't add up. The sale is never lost or rejected. Review each one with the cashier, then resolve it with a note.

## Registers and PCs

- Add registers under **Settings → Registers**. Then set up each counter PC with [the counter PC setup guide](counter-pc-setup.md).
- **Settings → Branch setup** shows what's still missing for your branch: registers, staff, opening stock and a synced PC.
- A lost, stolen or replaced PC: **Revoke** it under Register status. If someone brings you an emergency export file from a register, upload it there with **Import emergency export**. Importing twice is safe.

## Staff

**Access → Users**: add people, give them a role, choose the branches they work in, and set cashier PINs. Changes reach the registers at their next sync.

## Customer accounts

**Sales → Customer accounts** shows each customer's limit and balance; filter **With a balance** to see who owes. Open a customer for their statement. When they pay, **Record payment** with the amount, method and check or slip number; it's recorded in the branch chosen at the top. **Statement PDF** gives them a copy. A balance over the limit is marked **Over limit**, which can happen when registers charge while offline.

## Stock

Branch managers can do everything the inventory clerk does (see the [inventory clerk guide](inventory-clerk.md)). You also approve adjustments above the approval limit and post stock counts.

## Reports

**Reports → All reports** lists every report. Each one has filters for period, branch, register, cashier and category where they apply. Click a column header to sort. Totals stay at the bottom. **Export CSV** and **Export PDF** download exactly what's on screen.

Useful each week:
- **Cash over/short by cashier** and **Shift history**
- **Voids, returns, discounts and overrides by cashier**
- **Adjustments by reason** and **Stock count variances**
- **Sales by hour of day**, for staffing
