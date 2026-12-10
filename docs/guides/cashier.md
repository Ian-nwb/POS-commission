# Cashier guide

The register works with or without internet. Sales are saved on the PC first and sent to the server in the background.

## Keys

| Key | Action |
|---|---|
| F2 | Search or scan |
| F4 | Hold the current order |
| F6 | Recall a held order |
| F8 | Discount on the whole order |
| F9 | Customer details |
| F10 | Menu |
| F12 | Pay |
| Esc | Cancel the order |

## Start of shift

1. Open the POS from its desktop shortcut.
2. Choose your name and enter your PIN. If you have no PIN, ask a manager to set one in the back office; it reaches the register at the next sync.
3. **Open shift**: count the cash in the drawer and enter the float.

## Selling

1. Scan the barcode, or type part of the name or SKU and pick the product. Scanning the same item again adds one more.
2. To change a line, select it:
   - change the quantity (weighed items take decimals, e.g. 0.750 kg);
   - add an item discount;
   - enter an **Override price**. Leave it empty for the list price.
   - **Remove item**.
3. **F8** adds a discount to the whole order. **F9** adds customer details when the customer asks for them on the receipt.
4. Promotions apply by themselves during their dates. You don't need to do anything.

Some actions ask for a manager. A manager with the right permission enters their PIN on your register. This works offline too. Every approval is logged with your name and theirs.

## Payment

1. **F12** opens payment. The total due is at the top.
2. Choose the method, enter the amount received, and press Enter. For card, e-wallet or bank transfer, enter the reference number if asked.
3. To split a payment, add another method for the remaining amount.
4. **Complete sale** prints the receipt and shows the change. **Print again** reprints it. **New sale** starts the next order.

**Charging to a customer account**: choose the charge-to-account method, then the **Customer account**. The register shows what they owe and their limit, and refuses a charge above their remaining credit. The receipt prints their name and a signature line; have them sign it and keep the copy for the office.

## Hold and recall

- **F4** puts the current order aside, for example while a customer fetches something. Serve the next customer.
- **F6** lists held orders. Pick one to continue it.

## Voids and returns

Menu (F10) → **Sales and returns**, then find the sale by its receipt number.
- **Void sale**: cancels a sale completely, for example if it was rung up twice. Enter the reason. A manager approves it. The stock goes back.
- **Return items**: enter the quantity returned on each line. Tick whether the item goes back in stock, enter the reason, and refund the customer. A manager approves it.

You can only return sales made on this register. For a receipt from another register or branch, call the branch manager.

A return from a sale charged to an account goes back to that account (**Refund … to account**); no cash leaves the drawer, and exchanges aren't offered.

## Cash during the shift

Menu (F10):
- **Cash in**: money added to the drawer, e.g. extra change from the safe.
- **Cash out**: money paid out of the drawer, e.g. ice for the chiller. Always enter the reason.
- **Cash drop**: excess cash moved to the safe during the shift.
- **Print X-reading**: a mid-shift summary. It doesn't close anything.

## When the internet is down

You can keep selling. When there are sales the server hasn't received yet:
- a warning appears once; click **I understand**;
- a red bar shows how long the register has been offline and how many sales are waiting.

While the red bar is showing:
- Do not clear browsing data, reset Edge, sign out of Windows, or close the POS window if it asks "Leave site?".
- Keep selling normally.

When the connection is back, the bar turns green, **All sales synced**, and disappears.

## End of shift

1. Menu (F10) → **Close shift**.
2. Count every note and coin in the drawer and enter the counts. The expected amount appears after you enter your count. That is on purpose.
3. If the drawer is over or short, recount first (**Recount**). If it is still different, a manager signs it off.
4. The Z-reading prints. Hand the cash and the reading to the manager.

If the register is offline at closing, the shift still closes. Records sync when the connection returns. Leave the PC on and connected so they can.
