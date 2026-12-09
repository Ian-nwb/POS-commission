import { useQuery } from '@tanstack/react-query'
import { api } from '@/shared/api/client'

// useCompany is cached app-wide; timezone and currency drive all formatting.
export function useCompany() {
  return useQuery({ queryKey: ['org', 'company'], queryFn: () => api('/org/company'), staleTime: 5 * 60_000 })
}

export function formatDateTime(value, timeZone) {
  if (!value) return ''
  const d = new Date(value)
  const date = d.toLocaleDateString('en-GB', { day: '2-digit', month: 'short', year: 'numeric', timeZone })
  const time = d.toLocaleTimeString('en-GB', { hour: '2-digit', minute: '2-digit', hour12: false, timeZone })
  return `${date}, ${time}`
}

// Basis points to a percentage string: 1200 -> "12.00%".
export const formatPercentBP = (bp) => `${toFixedString(bp, 2)}%`

// Money (minor units, 2 decimals) and quantities (milli-units, 3 decimals) are integers.
// Everything below converts through strings so no value ever passes through floating point.

function toFixedString(value, decimals) {
  const neg = value < 0
  const digits = String(Math.abs(value)).padStart(decimals + 1, '0')
  return `${neg ? '-' : ''}${digits.slice(0, -decimals)}.${digits.slice(-decimals)}`
}

// Parses "1,250.5" with at most `decimals` decimals into an integer. Returns NaN for invalid input.
function parseFixed(input, decimals) {
  const m = /^(-?)(\d*)(?:\.(\d*))?$/.exec(String(input ?? '').replaceAll(',', '').trim())
  if (!m || (m[2] === '' && !m[3]) || (m[3] ?? '').length > decimals) return NaN
  const v = Number((m[2] || '0') + (m[3] ?? '').padEnd(decimals, '0'))
  return m[1] ? -v : v
}

const grouped = (s, opts) => new Intl.NumberFormat('en-US', opts).format(s) // accepts exact decimal strings

// 125050 -> "1,250.50" (or "PHP 1,250.50" with a currency).
export function formatMoney(minor, currency) {
  if (minor == null) return ''
  return grouped(toFixedString(minor, 2), {
    style: currency ? 'currency' : 'decimal',
    currency: currency || undefined,
    currencyDisplay: 'code',
    minimumFractionDigits: 2,
    maximumFractionDigits: 2,
  })
}

// 1500 -> "1.5", 12000 -> "12".
export function formatQty(milli) {
  if (milli == null) return ''
  return grouped(toFixedString(milli, 3), { maximumFractionDigits: 3 })
}

export const parseMoney = (s) => parseFixed(s, 2)
export const parseQty = (s) => parseFixed(s, 3)
// "12.5" -> 1250 basis points.
export const parsePercentBP = (s) => parseFixed(s, 2)

// Values for editable inputs (no grouping): 125050 -> "1250.50", 1500 -> "1.5".
export const moneyInput = (minor) => (minor == null ? '' : toFixedString(minor, 2))
export const qtyInput = (milli) => (milli == null ? '' : toFixedString(milli, 3).replace(/\.?0+$/, ''))
