# Inventory clerk guide

All inventory work is for the branch selected in the top bar. Every change is written to the stock ledger with who made it and when.

Registers never refuse a sale because the system shows no stock. If stock goes below zero, it's shown in red so you can find and fix the cause: an unrecorded delivery, a wrong count, or the wrong item scanned.

## Stock

**Inventory → Stock**: on-hand quantity and average cost of every product that tracks stock. Filter by category, low stock or negative stock. Click a product for its stock card (every movement), purchase costs, and stock in the other branches.

## Receiving a delivery (stock in)

1. **Inventory → Stock in** → new stock in.
2. Choose the supplier and enter the supplier's invoice or delivery receipt number.
3. Add each product, the quantity received and the unit cost on the invoice.
4. Save. Stock and the average cost update at once. Print the stock-in slip if you file paper copies.

Check the goods against the invoice before you save. A saved stock in can't be edited; correct mistakes with an adjustment.

## Purchase orders

1. **Inventory → Purchase orders** → new purchase order. Choose the supplier and add products, quantities and expected costs. **Save draft**; a draft can still be edited.
2. **Mark as ordered** when it's sent. **Download PDF** gives a copy for the supplier.
3. When goods arrive, open the order → **Receive delivery**. The stock in is filled with what's still to come; change it to what actually arrived and save.
4. A part delivery leaves the order **Partly received** until the rest arrives. **Cancel order** closes an order the supplier can't fill.

## Returns to suppliers

**Inventory → Supplier returns** → new. Choose the supplier, enter their return or credit memo number and the reason, add the products and save. Stock leaves the branch at once at average cost. You can only return what's on hand.

## Adjustments

For stock that's damaged, expired, lost or stolen, found, used in the store, or needs a correction.
1. **Inventory → Adjustments** → new adjustment.
2. Choose the reason and add the products. The reason sets each line to **Remove** or **Add** (found stock adds); you can change a line if needed.
3. Save. Adjustments above the approval limit wait for a branch manager before stock changes.

## Transfers between branches

1. **Inventory → Transfers** → new transfer. Choose the destination branch and add products and quantities. It starts as a draft you can still edit.
2. **Dispatch** when the goods leave. Stock leaves your branch at that moment and shows as in transit. Print the transfer slip and send it with the goods.
3. The receiving branch opens the transfer and **Receives** it. They enter what actually arrived on each line. Differences are recorded as discrepancies and appear in the transfer discrepancies report.

## Stock counts

1. **Inventory → Stock counts** → start a count: the whole branch, one category, or one shelf location. The expected quantities are taken at that moment.
2. Count the shelves and enter the counted quantities. You can save and continue later. Printing the count sheet helps on the floor.
3. A branch manager reviews the variances and **posts** the count. Stock is corrected by the difference and the variance value is recorded.

Count while the store is quiet, or at least don't move stock between starting a count and entering it.

## Reordering

**Inventory → Reorder list**: products at or below their reorder point, with a suggested quantity to order. Set the reorder point, order quantity and shelf location by clicking the product on the Stock page. You need the inventory settings permission for that.

## Suppliers

**Inventory → Suppliers**: shared by all branches. Keep the names consistent; reports group stock-in value and last cost by supplier.

## Reports

Under **Reports → All reports**, Inventory and Loss prevention sections:
- **Slow-moving and dead stock**: products in stock that haven't sold in 30 to 365 days.
- **Fast movers**: best sellers and what's left on hand.
- **Stock movement summary**: received, sold, transferred, adjusted and counted per product.
- **Stock in by supplier**, **Supplier last cost**.
- **Adjustments by reason**, **Stock count variances**, **Transfer discrepancies**.
