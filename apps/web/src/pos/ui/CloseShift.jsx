import { useState } from 'react'
import { formatMoney, parseMoney } from '@/shared/lib/format'
import { reading } from '../data'
import { closeShift } from '../records'
import { printReading } from '../receipt'
import { PERM, usePos } from '../store'
import { syncNow, useSync } from '../sync'
import { Money, PosButton, PosInput, Step } from './kit'

// Notes and coins by currency, in minor units. Other currencies count the total only.
const DENOMINATIONS = {
  PHP: [100000, 50000, 20000, 10000, 5000, 2000, 1000, 500, 100, 25],
}

// CloseShift is a blind close: the cashier counts the drawer before seeing what it should hold.
export default function CloseShift({ onCancel }) {
  const { setup, shift, cashier, approve } = usePos()
  const { online, pending } = useSync()
  const denoms = DENOMINATIONS[setup.company.currency]
  const [counts, setCounts] = useState({})
  const [total, setTotal] = useState('')
  const [result, setResult] = useState(null) // { r, counted }
  const [note, setNote] = useState('')
  const [error, setError] = useState(null)
  const [busy, setBusy] = useState(false)

  const counted = denoms ? denoms.reduce((n, d) => n + d * (Number(counts[d]) || 0), 0) : parseMoney(total || '0')
  const countsOk = denoms ? Object.values(counts).every((c) => c === '' || /^\d+$/.test(c)) : counted >= 0

  const reveal = async () => {
    usePos.setState({ remindOffline: Date.now() })
    setResult({ r: await reading(shift, setup), counted })
  }

  const close = async () => {
    setBusy(true)
    setError(null)
    try {
      // When online, everything rung up in the shift reaches the server before it closes.
      if (navigator.onLine) await syncNow()
      const s = useSync.getState()
      if (s.online && s.pending > 0) {
        setBusy(false)
        return setError(`${s.pending} records are still waiting to sync. Wait a moment and try again.`)
      }
      const diff = result.counted - result.r.expected_cash
      let approvedBy = ''
      if (Math.abs(diff) > setup.sales_settings.over_short_threshold) {
        const u = await approve(PERM.shift, `Sign off ${diff > 0 ? 'over' : 'short'} of ${formatMoney(Math.abs(diff))}`)
        if (!u) {
          setBusy(false)
          return setError('A manager must sign off a difference this large.')
        }
        approvedBy = u.id
      }
      await closeShift(shift, {
        closed_by: cashier.id,
        counted_cash: result.counted,
        denominations: denoms ? denoms.filter((d) => Number(counts[d]) > 0).map((d) => ({ value: d, count: Number(counts[d]) })) : [],
        approved_by: approvedBy,
        note: note.trim(),
        records: result.r.records,
      })
      printReading('Z', result.r, shift, setup, { cashierName: cashier.name, counted: result.counted })
      usePos.setState({ shift: null, cashier: null, cart: { lines: [], discounts: [], customer: null } })
    } catch (e) {
      setError(e.message)
      setBusy(false)
    }
  }

  if (!result) {
    return (
      <Step title="Close shift: count the drawer" description="Count everything in the drawer. The expected amount is shown after you enter the count." wide>
        <form className="flex flex-col gap-4" onSubmit={(e) => (e.preventDefault(), countsOk && reveal())}>
          {denoms ? (
            <div className="grid grid-cols-5 gap-3">
              {denoms.map((d) => (
                <PosInput key={d} id={`den-${d}`} label={formatMoney(d)} inputMode="numeric" placeholder="0" value={counts[d] ?? ''} onChange={(e) => setCounts({ ...counts, [d]: e.target.value.trim() })} />
              ))}
            </div>
          ) : (
            <PosInput label="Cash counted" inputMode="decimal" autoFocus value={total} onChange={(e) => setTotal(e.target.value)} />
          )}
          <div className="flex items-center justify-between">
            <span className="text-sm text-ink-secondary">Counted <Money v={counted} className="text-lg font-semibold text-ink" /></span>
            <div className="flex gap-2">
              <PosButton onClick={onCancel}>Back to selling</PosButton>
              <PosButton type="submit" variant="primary" disabled={!countsOk}>Continue</PosButton>
            </div>
          </div>
          {!countsOk && <p className="text-sm text-danger">Enter whole numbers of notes and coins.</p>}
        </form>
      </Step>
    )
  }

  const diff = result.counted - result.r.expected_cash
  return (
    <Step title="Close shift" description={online ? 'Everything syncs before the shift closes.' : `Offline: ${pending} records will sync when the connection is back. Do not clear browser data.`}>
      <dl className="tabular grid grid-cols-[1fr_auto] gap-y-2 text-[15px]">
        <dt className="text-ink-secondary">Net sales ({result.r.sales_count})</dt>
        <dd className="text-right">{formatMoney(result.r.net_sales)}</dd>
        <dt className="text-ink-secondary">Expected cash</dt>
        <dd className="text-right">{formatMoney(result.r.expected_cash)}</dd>
        <dt className="text-ink-secondary">Counted cash</dt>
        <dd className="text-right">{formatMoney(result.counted)}</dd>
        <dt className="font-semibold">{diff === 0 ? 'Balanced' : diff > 0 ? 'Over' : 'Short'}</dt>
        <dd className={`text-right text-lg font-semibold ${diff === 0 ? '' : 'text-danger'}`}>{formatMoney(diff)}</dd>
      </dl>
      <div className="mt-4 flex flex-col gap-3">
        {diff !== 0 && <PosInput label="Note" placeholder="e.g. Recounted twice" value={note} onChange={(e) => setNote(e.target.value)} />}
        {error && <p role="alert" className="text-sm text-danger">{error}</p>}
        <div className="flex gap-2">
          <PosButton onClick={() => setResult(null)}>Recount</PosButton>
          <PosButton variant="primary" className="flex-1" disabled={busy} onClick={close}>{busy ? 'Syncing…' : 'Close shift and print Z-reading'}</PosButton>
        </div>
      </div>
    </Step>
  )
}
