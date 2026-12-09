import { useQuery } from '@tanstack/react-query'
import { api } from '@/shared/api/client'
import { useBranchQuery } from '@/shared/api/branch'
import { useSession } from '@/shared/auth/session'
import { formatMoney } from '@/shared/lib/format'

export const useSalesQuery = (key, path, query, opts) => useBranchQuery('sales', key, path, query, opts)

// Register names of the current branch, by id.
export function useRegisterNames() {
  const branchId = useSession((s) => s.branchId)
  const q = useQuery({ queryKey: ['org', 'registers', branchId], queryFn: () => api('/org/registers'), enabled: !!branchId, staleTime: 5 * 60_000 })
  return Object.fromEntries((q.data?.data ?? []).map((r) => [r.id, `${r.name} (${r.code})`]))
}

// Today as YYYY-MM-DD in the given timezone.
export const today = (timeZone) => new Intl.DateTimeFormat('en-CA', { timeZone }).format(new Date())

export const APPROVAL_ACTIONS = [
  { value: 'price_override', label: 'Price override' },
  { value: 'discount', label: 'Discount' },
  { value: 'void', label: 'Void' },
  { value: 'return', label: 'Return' },
  { value: 'over_short', label: 'Cash over/short' },
]
export const approvalLabel = Object.fromEntries(APPROVAL_ACTIONS.map((a) => [a.value, a.label]))

export const EXCEPTION_CODES = [
  { value: 'price_mismatch', label: 'Price mismatch' },
  { value: 'tax_mismatch', label: 'Tax mismatch' },
  { value: 'discount_mismatch', label: 'Discount mismatch' },
  { value: 'total_mismatch', label: 'Total mismatch' },
  { value: 'payment_mismatch', label: 'Payment mismatch' },
  { value: 'unknown_product', label: 'Unknown product' },
  { value: 'unknown_user', label: 'Unknown user' },
  { value: 'unauthorized_approval', label: 'Missing permission' },
  { value: 'clock_skew', label: 'Clock ahead' },
  { value: 'duplicate_number', label: 'Duplicate receipt number' },
  { value: 'void_conflict', label: 'Void conflict' },
  { value: 'over_return', label: 'Over-return' },
  { value: 'refund_mismatch', label: 'Refund mismatch' },
  { value: 'shift_conflict', label: 'Shift conflict' },
  { value: 'cash_count_mismatch', label: 'Cash count mismatch' },
  { value: 'over_short_unapproved', label: 'Over/short not signed off' },
  { value: 'invalid_record', label: 'Unreadable record' },
]
export const exceptionLabel = Object.fromEntries(EXCEPTION_CODES.map((c) => [c.value, c.label]))

export const recordLabel = { sale: 'Sale', void: 'Void', return: 'Return', shift_open: 'Shift open', shift_close: 'Shift close', cash_movement: 'Cash movement' }

export const signedMoney = (v) => (v > 0 ? `+${formatMoney(v)}` : formatMoney(v))

/** From/to business-date inputs for a toolbar. */
export function DateRange({ from, to, onChange }) {
  const input = 'h-8 rounded-sm border border-border-strong bg-surface px-2 text-sm text-ink'
  return (
    <div className="flex items-center gap-2 text-[13px] text-ink-secondary">
      <label className="flex items-center gap-2">
        From <input type="date" value={from} max={to || undefined} onChange={(e) => onChange({ from: e.target.value, to })} className={input} />
      </label>
      <label className="flex items-center gap-2">
        To <input type="date" value={to} min={from || undefined} onChange={(e) => onChange({ from, to: e.target.value })} className={input} />
      </label>
    </div>
  )
}

/** A simple read-only table for document sections (lines, payments, figures). */
export function PlainTable({ columns, rows, empty = 'None.' }) {
  return (
    <div className="rounded-md border border-border bg-surface">
      <table className="w-full text-sm">
        <thead>
          <tr className="bg-surface-muted text-left text-[11px] font-semibold tracking-[0.04em] text-ink-secondary uppercase">
            {columns.map((c) => (
              <th key={c.key} className={`h-9 px-3 ${c.align === 'right' ? 'text-right' : ''}`} style={{ width: c.width }}>{c.header}</th>
            ))}
          </tr>
        </thead>
        <tbody>
          {rows.length === 0 && (
            <tr className="border-t border-border">
              <td colSpan={columns.length} className="h-10 px-3 text-ink-muted">{empty}</td>
            </tr>
          )}
          {rows.map((r, i) => (
            <tr key={i} className={`h-10 border-t border-border ${r.strong ? 'font-semibold' : ''}`}>
              {columns.map((c) => (
                <td key={c.key} className={`px-3 ${c.align === 'right' ? 'tabular text-right' : ''} ${c.mono ? 'font-mono text-[13px]' : ''}`}>
                  {c.cell ? c.cell(r) : r[c.key]}
                </td>
              ))}
            </tr>
          ))}
        </tbody>
      </table>
    </div>
  )
}
