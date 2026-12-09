import { useQuery } from '@tanstack/react-query'
import { Trash2 } from 'lucide-react'
import { api } from '@/shared/api/client'
import { useBranchQuery as useScopedBranchQuery } from '@/shared/api/branch'
import { formatMoney, formatQty } from '@/shared/lib/format'
import { IconButton } from '@/shared/ui/Button'
import { Facts } from '@/shared/ui/Page'

// Inventory data is per branch: every query key includes the branch so switching refetches.
export const useBranchQuery = (key, path, query, opts) => useScopedBranchQuery('inventory', key, path, query, opts)
export { Facts }

export const useSuppliers = () => useQuery({ queryKey: ['inventory', 'suppliers'], queryFn: () => api('/inventory/suppliers') })

export const REASONS = [
  { value: 'damaged', label: 'Damaged', sign: -1 },
  { value: 'expired', label: 'Expired', sign: -1 },
  { value: 'lost', label: 'Lost or stolen', sign: -1 },
  { value: 'internal_use', label: 'Internal use', sign: -1 },
  { value: 'found', label: 'Found', sign: 1 },
  { value: 'correction', label: 'Correction', sign: -1 },
]
export const reasonLabel = Object.fromEntries(REASONS.map((r) => [r.value, r.label]))

export const signedQty = (q) => (q > 0 ? `+${formatQty(q)}` : formatQty(q))

/** Editable document lines. columns: extra cells rendered per line, line errors come from the API as lines[i].field. */
export function LineEditor({ lines, setLines, errors = {}, columns }) {
  if (!lines.length) return null
  const lineError = (i) => Object.entries(errors).filter(([k]) => k.startsWith(`lines[${i}]`)).map(([, m]) => m).join(' ')
  return (
    <div className="rounded-md border border-border bg-surface">
      <table className="w-full text-sm">
        <thead>
          <tr className="bg-surface-muted text-left text-[11px] font-semibold tracking-[0.04em] text-ink-secondary uppercase">
            <th className="h-9 w-10 px-3">#</th>
            <th className="w-36 px-3">SKU</th>
            <th className="px-3">Product</th>
            {columns.map((c) => (
              <th key={c.key} className={`px-3 ${c.align === 'right' ? 'text-right' : ''}`} style={{ width: c.width }}>{c.header}</th>
            ))}
            <th className="w-12" />
          </tr>
        </thead>
        <tbody>
          {lines.map((l, i) => (
            <tr key={l.key} className="border-t border-border align-top">
              <td className="tabular px-3 py-2.5 text-ink-muted">{i + 1}</td>
              <td className="px-3 py-2.5 font-mono text-[13px]">{l.product.sku}</td>
              <td className="px-3 py-2.5">
                {l.product.name} <span className="text-ink-muted">({l.product.unit})</span>
                {lineError(i) && <p className="mt-1 text-xs text-danger">{lineError(i)}</p>}
              </td>
              {columns.map((c) => (
                <td key={c.key} className={`px-3 py-1.5 ${c.align === 'right' ? 'tabular text-right' : ''}`}>
                  {c.cell(l, (patch) => setLines(lines.map((x) => (x.key === l.key ? { ...x, ...patch } : x))))}
                </td>
              ))}
              <td className="px-2 py-1.5">
                <IconButton icon={Trash2} label={`Remove ${l.product.name}`} onClick={() => setLines(lines.filter((x) => x.key !== l.key))} />
              </td>
            </tr>
          ))}
        </tbody>
      </table>
    </div>
  )
}

export function NumberCell({ value, onChange, label, invalid }) {
  return (
    <input
      inputMode="decimal"
      aria-label={label}
      aria-invalid={invalid}
      value={value}
      onChange={(e) => onChange(e.target.value)}
      className="tabular h-8 w-full rounded-sm border border-border-strong px-2 text-right text-sm aria-[invalid=true]:border-danger"
    />
  )
}

/** Read-only lines of a saved document. */
export function DocumentLines({ lines, qty = formatQty, totalLabel = 'Line total', valueOf }) {
  return (
    <div className="rounded-md border border-border bg-surface">
      <table className="w-full text-sm">
        <thead>
          <tr className="bg-surface-muted text-left text-[11px] font-semibold tracking-[0.04em] text-ink-secondary uppercase">
            <th className="h-9 w-10 px-3">#</th>
            <th className="w-36 px-3">SKU</th>
            <th className="px-3">Product</th>
            <th className="w-20 px-3">Unit</th>
            <th className="w-28 px-3 text-right">Qty</th>
            <th className="w-32 px-3 text-right">Unit cost</th>
            <th className="w-36 px-3 text-right">{totalLabel}</th>
          </tr>
        </thead>
        <tbody>
          {lines.map((l, i) => (
            <tr key={i} className="h-10 border-t border-border">
              <td className="tabular px-3 text-ink-muted">{i + 1}</td>
              <td className="px-3 font-mono text-[13px]">{l.sku}</td>
              <td className="px-3">{l.name}</td>
              <td className="px-3">{l.unit}</td>
              <td className="tabular px-3 text-right">{qty(l.qty)}</td>
              <td className="tabular px-3 text-right">{formatMoney(l.unit_cost)}</td>
              <td className="tabular px-3 text-right">{formatMoney(valueOf(l))}</td>
            </tr>
          ))}
        </tbody>
      </table>
    </div>
  )
}

// value of qty (milli-units) x cost (minor units per unit), rounded half away from zero like the API.
export function lineValue(qty, cost) {
  const n = BigInt(qty) * BigInt(cost)
  const q = n / 1000n
  const r = n % 1000n
  const adj = (r < 0n ? -r : r) * 2n >= 1000n ? (n < 0n ? -1n : 1n) : 0n
  return Number(q + adj)
}
