// Every report the Reports page lists. api: the endpoint base (the report key is appended);
// to: an existing page that already is the report. filters: which filters the report takes.
export const PERM = { reports: 'reporting.view', sales: 'sales.view' }

const R = { api: '/reporting/reports', apiModule: 'reporting', perm: PERM.reports }
const CASH = { api: '/sales/reports', apiModule: 'sales', perm: PERM.sales }
const INV = { api: '/inventory/reports', apiModule: 'inventory', perm: 'inventory.reports.view' }

const SALES = ['dates', 'branch', 'register', 'cashier']
const LINES = [...SALES, 'category']

export const GROUPS = ['Sales', 'Profit', 'Promotions', 'Cash', 'Loss prevention', 'Inventory']

export const REPORTS = [
  { ...R, key: 'sales-summary', group: 'Sales', title: 'Sales summary', description: 'Sales, returns, discounts and tax by day, week or month.', filters: SALES, groupBy: [['day', 'Day'], ['week', 'Week'], ['month', 'Month']] },
  { ...R, key: 'sales-comparison', group: 'Sales', title: 'Period comparison', description: 'This period against the same number of days just before it.', filters: SALES },
  { ...R, key: 'sales-by-product', group: 'Sales', title: 'Sales by product', description: 'Quantity and net sales per product, net of returns.', filters: LINES },
  { ...R, key: 'sales-by-category', group: 'Sales', title: 'Sales by category', description: 'Quantity and net sales per category.', filters: LINES },
  { ...R, key: 'sales-by-branch', group: 'Sales', title: 'Sales by branch', description: 'Branches side by side, with average sale and gross profit.', filters: ['dates', 'branch', 'cashier'] },
  { ...R, key: 'sales-by-cashier', group: 'Sales', title: 'Sales by cashier', description: 'Sales, average sale, discounts and returns per cashier.', filters: SALES },
  { ...R, key: 'sales-by-payment', group: 'Sales', title: 'Sales by payment method', description: 'Received and refunded per payment method.', filters: SALES },
  { ...R, key: 'sales-by-hour', group: 'Sales', title: 'Sales by hour of day', description: 'Peak hours: sales and net sales per hour.', filters: SALES },
  { ...R, key: 'profit', group: 'Profit', title: 'Gross profit and margin', description: 'Net sales, cost and margin by product, category or branch.', filters: LINES, groupBy: [['product', 'Product'], ['category', 'Category'], ['branch', 'Branch']] },
  { ...R, key: 'discounts', group: 'Promotions', title: 'Promotions and discounts', description: 'How often each promotion and discount was used, and what it gave away.', filters: LINES },
  { ...CASH, key: 'shifts', group: 'Cash', title: 'Shift history', description: 'Every shift with its float, expected and counted cash.', filters: ['dates', 'branch', 'register', 'cashier'] },
  { ...CASH, key: 'over-short', group: 'Cash', title: 'Cash over/short by cashier', description: 'Closed shifts that were over or short, per cashier.', filters: ['dates', 'branch', 'register', 'cashier'] },
  { ...CASH, key: 'cash-movements', group: 'Cash', title: 'Cash in, out and drops', description: 'Every cash movement with its reason.', filters: ['dates', 'branch', 'register', 'cashier'] },
  { apiModule: 'sales', perm: PERM.sales, key: 'end-of-day', group: 'Cash', title: 'End-of-day summary', description: 'One branch, one day: sales, payments and cash.', to: '/sales/end-of-day' },
  { ...R, key: 'loss-by-cashier', group: 'Loss prevention', title: 'Voids, returns, discounts and overrides by cashier', description: 'Each cashier’s voids, refunds, discounts and prices below list.', filters: SALES },
  { ...R, key: 'voids', group: 'Loss prevention', title: 'Voided sales', description: 'Who voided each sale, who approved it and why.', filters: SALES },
  { ...R, key: 'returns', group: 'Loss prevention', title: 'Returns', description: 'Every return with its reason and approver.', filters: SALES },
  { ...R, key: 'price-overrides', group: 'Loss prevention', title: 'Price overrides', description: 'Lines sold below or above list price, with the reason.', filters: LINES },
  { ...INV, key: 'shrinkage', group: 'Loss prevention', title: 'Adjustments by reason', description: 'Stock written off or found, by reason: shrinkage.', filters: ['dates', 'branch'] },
  { ...INV, key: 'count-variances', group: 'Loss prevention', title: 'Stock count variances', description: 'What each posted count found short or over.', filters: ['dates', 'branch'] },
  { ...INV, key: 'transfer-discrepancies', group: 'Loss prevention', title: 'Transfer discrepancies', description: 'Transfers that arrived short or over.', filters: ['dates', 'branch'] },
  { apiModule: 'sales', perm: PERM.sales, key: 'approvals', group: 'Loss prevention', title: 'Approvals log', description: 'Every manager approval on the registers.', to: '/sales/approvals' },
  { apiModule: 'inventory', perm: INV.perm, key: 'stock', group: 'Inventory', title: 'Stock on hand', description: 'Current stock of the selected branch, with low and negative filters.', to: '/inventory/stock' },
  { apiModule: 'inventory', perm: INV.perm, key: 'valuation', group: 'Inventory', title: 'Stock valuation', description: 'Stock value per branch at average cost.', to: '/reports/stock-valuation' },
  { apiModule: 'inventory', perm: INV.perm, key: 'reorder', group: 'Inventory', title: 'Reorder list', description: 'Products at or below their reorder point.', to: '/inventory/reorder' },
  { ...INV, key: 'slow-moving', group: 'Inventory', title: 'Slow-moving and dead stock', description: 'Products in stock that haven’t sold in a number of days.', filters: ['branch', 'days'] },
  { ...INV, key: 'fast-movers', group: 'Inventory', title: 'Fast movers', description: 'The best-selling stock-tracked products and what’s left.', filters: ['dates', 'branch'] },
  { ...INV, key: 'movements', group: 'Inventory', title: 'Stock movement summary', description: 'Received, sold, transferred, adjusted and counted per product.', filters: ['dates', 'branch'] },
  { ...INV, key: 'stock-in-by-supplier', group: 'Inventory', title: 'Stock in by supplier', description: 'Deliveries and their value per supplier.', filters: ['dates', 'branch'] },
  { ...INV, key: 'supplier-costs', group: 'Inventory', title: 'Supplier last cost', description: 'The latest cost each supplier delivered each product at.', filters: ['branch'] },
]
