// Receipt and X/Z reading layouts for 58/80 mm printers.
import { formatMoney, formatQty } from '@/shared/lib/format'
import { esc, printHtml } from './print'

const row = (l, r, cls = '') => `<div class="row ${cls}"><span>${l}</span><span>${r}</span></div>`
const when = (iso, tz) =>
  new Date(iso).toLocaleString('en-GB', { timeZone: tz, day: '2-digit', month: 'short', year: 'numeric', hour: '2-digit', minute: '2-digit', hour12: false })

function header(setup) {
  const c = setup.company
  return [
    `<h1>${esc(c.name)}</h1>`,
    c.legal_name && `<p class="c">${esc(c.legal_name)}</p>`,
    c.tax_id && `<p class="c">Tax ID ${esc(c.tax_id)}</p>`,
    c.address && `<p class="c">${esc(c.address)}</p>`,
    `<p class="c">${esc(setup.branch.name)} · ${esc(setup.register.code)}</p>`,
    c.receipt?.header && `<p class="c">${esc(c.receipt.header)}</p>`,
  ]
    .filter(Boolean)
    .join('')
}

export function receiptHtml(sale, setup, { reprint = false, cashierName = '' } = {}) {
  const tz = setup.branch.timezone
  const method = (id) => setup.payment_methods.find((m) => m.id === id)?.name ?? 'Payment'
  const lines = sale.lines
    .map((l) => {
      const unit = formatMoney(l.result.unit_price)
      const disc = l.result.line_discount + l.result.order_discount
      return [
        `<p>${esc(l.name)}${l.result.tax_exempt ? ' (tax exempt)' : ''}</p>`,
        row(`&nbsp;&nbsp;${formatQty(l.qty)} ${esc(l.unit)} x ${unit}`, formatMoney(l.result.gross)),
        disc ? row('&nbsp;&nbsp;Discount', `-${formatMoney(disc)}`) : '',
      ].join('')
    })
    .join('')
  const t = sale.totals
  const refs = [...sale.discounts, ...sale.lines.flatMap((l) => l.discounts)].filter((d) => d.reference)
  const onAccount = sale.payments.some((p) => setup.payment_methods.find((m) => m.id === p.method_id)?.kind === 'account')
  return [
    header(setup),
    reprint ? '<p class="c b">REPRINT</p>' : '',
    '<hr>',
    row('Receipt', esc(sale.number)),
    row('Date', when(sale.at, tz)),
    cashierName && row('Cashier', esc(cashierName)),
    sale.customer ? `<p>Customer: ${esc(sale.customer.name)}</p><p>Tax ID: ${esc(sale.customer.tax_id)}</p><p>${esc(sale.customer.address)}</p>` : '',
    '<hr>',
    lines,
    '<hr>',
    row('Subtotal', formatMoney(t.subtotal)),
    t.exempted ? row('Tax exemption', `-${formatMoney(t.exempted)}`) : '',
    t.discount ? row('Discounts', `-${formatMoney(t.discount)}`) : '',
    t.rounding ? row('Rounding', formatMoney(t.rounding)) : '',
    row('TOTAL', formatMoney(t.total), 'big'),
    ...sale.payments.map((p) => row(esc(method(p.method_id)) + (p.reference ? ` ${esc(p.reference)}` : ''), formatMoney(p.amount))),
    sale.change ? row('Change', formatMoney(sale.change)) : '',
    setup.company.tax_inclusive ? row('Tax included', formatMoney(t.tax)) : row('Tax', formatMoney(t.tax)),
    ...refs.map((d) => `<p>${esc(d.reference)}</p>`),
    onAccount ? '<hr><p>Charged to account. Received the above in good order.</p><br><br><p>Signature over printed name</p>' : '',
    '<hr>',
    setup.company.receipt?.footer ? `<p class="c">${esc(setup.company.receipt.footer)}</p>` : '',
  ].join('')
}

export function readingHtml(kind, r, shift, setup, { cashierName, counted } = {}) {
  const tz = setup.branch.timezone
  const m = (v) => formatMoney(v)
  const list = (map, sign = 1) => Object.entries(map).map(([name, x]) => row(`${esc(name)} (${x.count})`, m(sign * x.amount))).join('')
  return [
    header(setup),
    `<p class="c b">${kind}-READING</p>`,
    '<hr>',
    row('Cashier', esc(cashierName)),
    row('Opened', when(shift.opened_at, tz)),
    row('Printed', when(new Date().toISOString(), tz)),
    '<hr>',
    row(`Gross sales (${r.sales_count})`, m(r.gross)),
    r.exempted ? row('Tax exemptions', m(-r.exempted)) : '',
    row('Discounts', m(-r.discounts)),
    r.rounding ? row('Rounding', m(r.rounding)) : '',
    row('Net sales', m(r.net_sales), 'b'),
    row('Tax included', m(r.tax)),
    row(`Voids (${r.void_count})`, m(r.void_total)),
    row(`Returns (${r.return_count})`, m(-r.refund_total)),
    '<hr>',
    list(r.payments),
    list(r.refunds, -1),
    '<hr>',
    row('Opening float', m(shift.opening_float)),
    row('Cash in', m(r.cash_in)),
    row('Cash out', m(-r.cash_out)),
    row('Cash drops', m(-r.drops)),
    row('Expected cash', m(r.expected_cash), 'b'),
    counted != null ? row('Counted cash', m(counted)) + row('Over/short', m(counted - r.expected_cash), 'b') : '',
    '<hr><p>Cashier ____________</p><br><p>Manager ____________</p>',
  ].join('')
}

export const printReceipt = (sale, setup, opts) => printHtml(receiptHtml(sale, setup, opts), setup.company.receipt?.paper_width || 80)
export const printReading = (kind, r, shift, setup, opts) => printHtml(readingHtml(kind, r, shift, setup, opts), setup.company.receipt?.paper_width || 80)
