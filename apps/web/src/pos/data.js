// Reads from the local copy of server data and the register's own records.
import { db, getMeta } from './db'

export const loadSetup = () => getMeta('setup')
export const loadDevice = () => getMeta('device')

const productCols = 'p.id, p.sku, p.name, p.category_id, p.unit, p.fractional, p.price, p.tax_rate_id, p.track_stock, s.qty AS stock'
const fromProducts = 'FROM products p LEFT JOIN stock s ON s.product_id = p.id'

// findByCode resolves a scanned barcode or a typed SKU to one active product.
export async function findByCode(code) {
  return db.get(
    `SELECT ${productCols} ${fromProducts} WHERE p.active = 1 AND (p.id = (SELECT product_id FROM barcodes WHERE code = ?) OR p.sku = ? COLLATE NOCASE) LIMIT 1`,
    [code, code],
  )
}

export function searchProducts(q, limit = 40) {
  const words = q.toLowerCase().split(/\s+/).filter(Boolean).slice(0, 5)
  const where = words.map(() => "p.search LIKE '%' || ? || '%'").join(' AND ')
  return db.all(`SELECT ${productCols} ${fromProducts} WHERE p.active = 1 ${where ? `AND ${where}` : ''} ORDER BY p.name LIMIT ?`, [...words, limit])
}

// quickPicks are the products this register sells most; a new register shows the first products by name.
export async function quickPicks(limit = 24) {
  const top = await db.all(
    `SELECT ${productCols} ${fromProducts}
     JOIN (SELECT json_extract(l.value, '$.product_id') AS pid, COUNT(*) AS n
           FROM sales, json_each(sales.doc, '$.lines') l GROUP BY pid ORDER BY n DESC LIMIT ?) t ON t.pid = p.id
     WHERE p.active = 1 ORDER BY t.n DESC`,
    [limit],
  )
  return top.length ? top : searchProducts('', limit)
}

export async function activePromos(at = new Date()) {
  const rows = await db.all('SELECT doc FROM promos')
  return rows
    .map((r) => JSON.parse(r.doc))
    .filter((m) => m.active && new Date(m.starts_at) <= at && at < new Date(m.ends_at))
    .map((m) => ({ id: m.id, method: m.method, value: m.value, product_ids: m.product_ids ?? [], category_ids: m.category_ids ?? [] }))
}

export async function openShift() {
  const row = await db.get("SELECT doc FROM shifts WHERE status = 'open' ORDER BY opened_at DESC LIMIT 1")
  return row && JSON.parse(row.doc)
}

export async function shiftSales(shiftId) {
  const rows = await db.all('SELECT id, doc, status FROM sales WHERE shift_id = ? ORDER BY at DESC', [shiftId])
  return rows.map((r) => ({ ...JSON.parse(r.doc), id: r.id, status: r.status }))
}

export async function findSales(q, limit = 50) {
  const rows = await db.all(
    "SELECT id, doc, status FROM sales WHERE ? = '' OR number LIKE '%' || ? || '%' ORDER BY at DESC LIMIT ?",
    [q, q, limit],
  )
  return rows.map((r) => ({ ...JSON.parse(r.doc), id: r.id, status: r.status }))
}

export async function saleReturns(saleId) {
  return (await db.all('SELECT doc FROM returns WHERE sale_id = ?', [saleId])).map((r) => JSON.parse(r.doc))
}

export async function heldOrders() {
  return (await db.all('SELECT id, label, created_at, doc FROM held ORDER BY created_at')).map((r) => ({ ...r, cart: JSON.parse(r.doc) }))
}

// reading totals a shift from the register's own records, the same way the server does.
export async function reading(shift, setup) {
  const kind = (id) => setup.payment_methods.find((m) => m.id === id)?.kind
  const sales = await shiftSales(shift.id)
  const returns = (await db.all('SELECT doc FROM returns WHERE shift_id = ?', [shift.id])).map((r) => JSON.parse(r.doc))
  const moves = (await db.all('SELECT doc FROM cash_movements WHERE shift_id = ?', [shift.id])).map((r) => JSON.parse(r.doc))
  const r = { sales_count: 0, gross: 0, exempted: 0, discounts: 0, tax: 0, rounding: 0, net_sales: 0, void_count: 0, void_total: 0, return_count: 0, refund_total: 0, payments: {}, refunds: {}, cash_in: 0, cash_out: 0, drops: 0 }
  let cash = shift.opening_float
  const add = (map, id, amount) => {
    const name = setup.payment_methods.find((m) => m.id === id)?.name ?? 'Unknown'
    map[name] = { count: (map[name]?.count ?? 0) + 1, amount: (map[name]?.amount ?? 0) + amount }
  }
  for (const s of sales) {
    if (s.status === 'voided') {
      r.void_count++
      r.void_total += s.totals.total
      continue
    }
    r.sales_count++
    r.gross += s.totals.subtotal
    r.exempted += s.totals.exempted
    r.discounts += s.totals.discount
    r.tax += s.totals.tax
    r.rounding += s.totals.rounding
    r.net_sales += s.totals.total
    let change = s.change
    for (const p of s.payments) {
      let amount = p.amount
      if (kind(p.method_id) === 'cash') {
        amount -= change
        change = 0
        cash += amount
      }
      add(r.payments, p.method_id, amount)
    }
  }
  for (const ret of returns) {
    r.return_count++
    r.refund_total += ret.refund_total
    for (const p of ret.refunds) {
      add(r.refunds, p.method_id, p.amount)
      if (kind(p.method_id) === 'cash') cash -= p.amount
    }
  }
  for (const m of moves) {
    if (m.type === 'cash_in') (r.cash_in += m.amount), (cash += m.amount)
    if (m.type === 'cash_out') (r.cash_out += m.amount), (cash -= m.amount)
    if (m.type === 'drop') (r.drops += m.amount), (cash -= m.amount)
  }
  r.expected_cash = cash
  r.records = sales.length + sales.filter((s) => s.status === 'voided').length + returns.length + moves.length
  return r
}
