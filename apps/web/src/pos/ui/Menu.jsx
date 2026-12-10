import { useEffect, useState } from 'react'
import { ArrowDownToLine, ArrowLeftRight, Banknote, FileDown, LogOut, Printer, Receipt, Lock } from 'lucide-react'
import { formatDateTime, formatMoney, formatQty, parseMoney, parseQty } from '@/shared/lib/format'
import { Modal } from '@/shared/ui/Overlay'
import { findSales, reading, saleReturns } from '../data'
import { refundShare } from '../engine'
import { addCashMovement, addReturn, voidSale } from '../records'
import { printReading, printReceipt } from '../receipt'
import { PERM, usePos } from '../store'
import { emergencyExport, useSync } from '../sync'
import { Money, PosButton, PosInput } from './kit'

export default function Menu({ onClose, onCloseShift }) {
  const { setup, shift, cashier, approve, signOut } = usePos()
  const pending = useSync((s) => s.pending)
  const [panel, setPanel] = useState(null)
  const [msg, setMsg] = useState(null)

  if (panel === 'sales') return <SalesPanel onClose={onClose} />
  if (panel?.cash) return <CashModal type={panel.cash} onClose={onClose} />

  const xReading = async () => {
    const r = await reading(shift, setup)
    printReading('X', r, shift, setup, { cashierName: cashier.name })
    onClose()
  }
  const exportUnsynced = async () => {
    const u = await approve(PERM.shift, 'Approve emergency export')
    if (!u) return
    const { count, blob } = await emergencyExport()
    const a = document.createElement('a')
    a.href = URL.createObjectURL(blob)
    a.download = `${setup.branch.code}-${setup.register.code}-unsynced-${new Date().toISOString().slice(0, 16).replace(/\D/g, '')}.json`
    a.click()
    URL.revokeObjectURL(a.href)
    setMsg(`${count} unsynced records exported. Upload the file in the back office under Register status.`)
  }
  const item = (icon, label, fn, disabled) => (
    <PosButton icon={icon} className="justify-start" disabled={disabled} onClick={fn}>{label}</PosButton>
  )
  return (
    <Modal open title="Menu" onClose={onClose} footer={<PosButton onClick={onClose}>Close</PosButton>}>
      <div className="grid grid-cols-2 gap-2">
        {item(Receipt, 'Sales and returns', () => setPanel('sales'))}
        {item(Printer, 'Print X-reading', xReading)}
        {item(ArrowDownToLine, 'Cash in', () => setPanel({ cash: 'cash_in' }))}
        {item(Banknote, 'Cash out', () => setPanel({ cash: 'cash_out' }))}
        {item(ArrowLeftRight, 'Cash drop', () => setPanel({ cash: 'drop' }))}
        {item(FileDown, `Export unsynced (${pending})`, exportUnsynced, !pending)}
        {item(Lock, 'Close shift', onCloseShift)}
        {item(LogOut, 'Sign out', () => (signOut(), onClose()))}
      </div>
      {msg && <p role="status" className="mt-3 text-sm">{msg}</p>}
    </Modal>
  )
}

const CASH = { cash_in: 'Cash in', cash_out: 'Cash out', drop: 'Cash drop' }

function CashModal({ type, onClose }) {
  const { shift, cashier } = usePos()
  const [amount, setAmount] = useState('')
  const [reason, setReason] = useState(type === 'drop' ? 'Cash drop to safe' : '')
  const [busy, setBusy] = useState(false)
  const v = parseMoney(amount)
  const ok = v > 0 && reason.trim()
  const save = async () => {
    setBusy(true)
    await addCashMovement({ shift_id: shift.id, type, amount: v, reason: reason.trim(), by: cashier.id })
    onClose()
  }
  return (
    <Modal
      open
      title={CASH[type]}
      onClose={onClose}
      footer={
        <>
          <PosButton onClick={onClose}>Cancel</PosButton>
          <PosButton variant="primary" disabled={!ok || busy} onClick={save}>Record {CASH[type].toLowerCase()}</PosButton>
        </>
      }
    >
      <form className="flex flex-col gap-3" onSubmit={(e) => (e.preventDefault(), ok && save())}>
        <PosInput label="Amount" inputMode="decimal" autoFocus value={amount} error={amount && !(v > 0) ? 'Enter an amount above zero.' : null} onChange={(e) => setAmount(e.target.value)} />
        <PosInput label="Reason" placeholder={type === 'cash_out' ? 'e.g. Ice for the chiller' : 'e.g. Extra change from the safe'} value={reason} onChange={(e) => setReason(e.target.value)} />
        <button type="submit" hidden />
      </form>
    </Modal>
  )
}

function SalesPanel({ onClose }) {
  const { setup } = usePos()
  const [q, setQ] = useState('')
  const [sales, setSales] = useState([])
  const [open, setOpen] = useState(null)
  const [tick, setTick] = useState(0)
  useEffect(() => {
    findSales(q.trim()).then(setSales)
  }, [q, tick])
  if (open) return <SaleActions sale={open} onBack={() => (setOpen(null), setTick((t) => t + 1))} onClose={onClose} />
  return (
    <Modal open title="Sales on this register" onClose={onClose} footer={<PosButton onClick={onClose}>Close</PosButton>}>
      <div className="flex flex-col gap-3">
        <PosInput label="Receipt number" placeholder="e.g. 000123" autoFocus value={q} onChange={(e) => setQ(e.target.value)} />
        <div className="max-h-80 overflow-y-auto rounded-sm border border-border">
          <table className="w-full text-sm">
            <tbody>
              {sales.map((s) => (
                <tr key={s.number} onClick={() => setOpen(s)} className="h-10 cursor-pointer border-t border-border first:border-t-0 hover:bg-surface-muted">
                  <td className="px-3 font-mono text-[13px]">{s.number}</td>
                  <td className="px-3 text-ink-secondary">{formatDateTime(s.at, setup.branch.timezone)}</td>
                  <td className="px-3 text-xs text-danger">{s.status === 'voided' ? 'Voided' : ''}</td>
                  <td className="tabular px-3 text-right">{formatMoney(s.totals.total)}</td>
                </tr>
              ))}
            </tbody>
          </table>
          {!sales.length && <p className="p-3 text-sm text-ink-secondary">No sales found on this register.</p>}
        </div>
        <p className="text-xs text-ink-muted">Only sales made on this register can be returned here. For a receipt from another register or branch, call the branch manager.</p>
      </div>
    </Modal>
  )
}

function SaleActions({ sale, onBack, onClose }) {
  const { setup, shift, cashier } = usePos()
  const [returns, setReturns] = useState([])
  const [mode, setMode] = useState(null) // 'void' | 'return'
  useEffect(() => {
    saleReturns(sale.id).then(setReturns)
  }, [sale.id])
  const sameShift = sale.shift_id === shift.id
  const canVoid = sale.status === 'completed' && sameShift && returns.length === 0
  const canReturn = sale.status === 'completed'

  if (mode === 'void') return <VoidModal sale={sale} onDone={onBack} onCancel={() => setMode(null)} />
  if (mode === 'return') return <ReturnModal sale={sale} returns={returns} onDone={onClose} onCancel={() => setMode(null)} />
  return (
    <Modal
      open
      title={`Sale ${sale.number}`}
      onClose={onBack}
      footer={
        <>
          <PosButton onClick={onBack}>Back</PosButton>
          <PosButton icon={Printer} onClick={() => printReceipt(sale, setup, { reprint: true, cashierName: cashier.name })}>Reprint</PosButton>
          {canReturn && <PosButton onClick={() => setMode('return')}>Return items</PosButton>}
          {canVoid && <PosButton variant="danger" onClick={() => setMode('void')}>Void sale</PosButton>}
        </>
      }
    >
      <div className="flex flex-col gap-2 text-sm">
        <p className="text-ink-secondary">{formatDateTime(sale.at, setup.branch.timezone)}{sale.status === 'voided' && ' · Voided'}</p>
        {sale.lines.map((l, i) => (
          <div key={i} className="flex justify-between">
            <span>{l.name} x {formatQty(l.qty)}</span>
            <Money v={l.result.total} />
          </div>
        ))}
        <div className="flex justify-between border-t border-border pt-2 font-semibold">
          <span>Total</span>
          <Money v={sale.totals.total} />
        </div>
        {returns.length > 0 && <p className="text-ink-secondary">{returns.length} return{returns.length > 1 ? 's' : ''} recorded against this sale.</p>}
        {!canVoid && sale.status === 'completed' && <p className="text-xs text-ink-muted">Only sales from the current shift with no returns can be voided.</p>}
      </div>
    </Modal>
  )
}

function VoidModal({ sale, onDone, onCancel }) {
  const { cashier, approve } = usePos()
  const [reason, setReason] = useState('')
  const [error, setError] = useState(null)
  const go = async () => {
    if (!reason.trim()) return setError('Enter a reason.')
    const u = await approve(PERM.void, `Approve void of ${sale.number}`)
    if (!u) return setError('A void needs a manager’s approval.')
    await voidSale(sale, { by: cashier.id, approvedBy: u.id, reason: reason.trim() })
    onDone()
  }
  return (
    <Modal
      open
      title={`Void sale ${sale.number}?`}
      onClose={onCancel}
      footer={
        <>
          <PosButton onClick={onCancel}>Cancel</PosButton>
          <PosButton variant="danger" onClick={go}>Void sale</PosButton>
        </>
      }
    >
      <div className="flex flex-col gap-3">
        <p className="text-sm">The whole sale of {formatMoney(sale.totals.total)} is cancelled and stock for {sale.lines.length} items is returned. Give the customer back what they paid.</p>
        <PosInput label="Reason" autoFocus placeholder="e.g. Rung up twice" value={reason} error={error} onChange={(e) => setReason(e.target.value)} />
      </div>
    </Modal>
  )
}

// Units sold in fractions; the same list as the server's catalog Fractional().
const FRACTIONAL_UNITS = ['kg', 'g', 'l', 'ml', 'm']

function ReturnModal({ sale, returns, onDone, onCancel }) {
  const { setup, shift, cashier, approve, set } = usePos()
  const returnedBefore = (i) => returns.flatMap((r) => r.lines).filter((l) => l.line === i).reduce((n, l) => n + l.qty, 0)
  const [lines, setLines] = useState(() => sale.lines.map((l, i) => ({ qty: '', restock: true, left: l.qty - returnedBefore(i) })))
  const [reason, setReason] = useState('')
  const [refunds, setRefunds] = useState([])
  const [error, setError] = useState(null)
  const [busy, setBusy] = useState(false)
  const cash = setup.payment_methods.find((m) => m.kind === 'cash' && m.active)

  useEffect(() => {
    let live = true
    Promise.all(
      sale.lines.map((l, i) => {
        const q = parseQty(lines[i].qty || '0')
        return q > 0 && q <= lines[i].left ? refundShare(l.result.total, l.qty, returnedBefore(i), q) : 0
      }),
    ).then((r) => live && setRefunds(r))
    return () => {
      live = false
    }
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [lines])

  const total = refunds.reduce((n, v) => n + v, 0)
  // A sale charged to an account is refunded to that account first, up to what is still charged.
  const accountMethod = sale.payments.map((p) => setup.payment_methods.find((m) => m.id === p.method_id)).find((m) => m?.kind === 'account')
  const stillCharged = accountMethod
    ? sale.payments.filter((p) => p.method_id === accountMethod.id).reduce((n, p) => n + p.amount, 0) -
      returns.flatMap((r) => r.refunds ?? []).filter((p) => p.method_id === accountMethod.id).reduce((n, p) => n + p.amount, 0)
    : 0
  const toAccount = Math.min(total, Math.max(stillCharged, 0))
  const toCash = total - toAccount
  const picked = lines.map((l, i) => ({ i, q: parseQty(l.qty || '0'), restock: l.restock, left: l.left })).filter((l) => l.q > 0)
  const partPiece = picked.some((l) => l.q % 1000 !== 0 && !FRACTIONAL_UNITS.includes(sale.lines[l.i].unit))
  const invalid = picked.some((l) => !(l.q <= l.left))

  const go = async (exchange) => {
    if (!picked.length) return setError('Enter the quantity to return on at least one item.')
    if (invalid) return setError('A quantity is more than what is left to return.')
    if (partPiece) return setError('Return whole pieces only. Decimals are for items sold by weight or length.')
    if (!reason.trim()) return setError('Enter a reason.')
    if (!cash && toCash > 0) return setError('No cash payment method is set up for refunds.')
    if (exchange && accountMethod) return setError('A sale charged to an account is refunded to the account. Ring up anything new as a new sale.')
    const u = await approve(PERM.return, `Approve return from ${sale.number}`)
    if (!u) return setError('A return needs a manager’s approval.')
    setBusy(true)
    await addReturn(
      {
        shift_id: shift.id,
        sale_id: sale.id,
        cashier_id: cashier.id,
        approved_by: u.id,
        reason: reason.trim(),
        lines: picked.map((l) => ({ line: l.i, qty: l.q, refund: refunds[l.i], restock: l.restock })),
        refund_total: total,
        refunds: [
          ...(toAccount > 0 ? [{ method_id: accountMethod.id, amount: toAccount, reference: '' }] : []),
          ...(toCash > 0 ? [{ method_id: cash.id, amount: toCash, reference: '' }] : []),
        ],
      },
      setup,
    )
    // An exchange carries the refund into the next sale as cash already in the drawer.
    if (exchange) set({ cart: { lines: [], discounts: [], customer: null, credit: total } })
    onDone()
  }

  return (
    <Modal
      open
      title={`Return from ${sale.number}`}
      onClose={onCancel}
      footer={
        <>
          <PosButton onClick={onCancel}>Cancel</PosButton>
          {!accountMethod && <PosButton disabled={busy} onClick={() => go(true)}>Exchange</PosButton>}
          <PosButton variant="primary" disabled={busy} onClick={() => go(false)}>
            {toAccount > 0 ? `Refund ${formatMoney(total)} to account` : `Refund ${formatMoney(total)} cash`}
          </PosButton>
        </>
      }
    >
      <div className="flex flex-col gap-3">
        <table className="w-full text-sm">
          <thead className="text-left text-[11px] font-semibold tracking-[0.04em] text-ink-secondary uppercase">
            <tr>
              <th className="pb-1">Item</th>
              <th className="pb-1 text-right">Left</th>
              <th className="w-24 pb-1 text-right">Return</th>
              <th className="pb-1 text-center">Restock</th>
            </tr>
          </thead>
          <tbody>
            {sale.lines.map((l, i) => (
              <tr key={i} className="border-t border-border">
                <td className="py-1.5">{l.name}</td>
                <td className="tabular py-1.5 text-right">{formatQty(lines[i].left)}</td>
                <td className="py-1.5 pl-2">
                  <input aria-label={`Return quantity of ${l.name}`} inputMode="decimal" disabled={lines[i].left <= 0} placeholder="0" value={lines[i].qty}
                    onChange={(e) => setLines(lines.map((x, j) => (j === i ? { ...x, qty: e.target.value } : x)))}
                    className="tabular h-9 w-full rounded-sm border border-border-strong px-2 text-right" />
                </td>
                <td className="py-1.5 text-center">
                  <input type="checkbox" aria-label={`Put ${l.name} back in stock`} checked={lines[i].restock} onChange={(e) => setLines(lines.map((x, j) => (j === i ? { ...x, restock: e.target.checked } : x)))} className="size-4" />
                </td>
              </tr>
            ))}
          </tbody>
        </table>
        <PosInput label="Reason" placeholder="e.g. Wrong size" value={reason} onChange={(e) => setReason(e.target.value)} />
        {accountMethod ? (
          <p className="text-sm">
            Refund <Money v={total} className="font-semibold" />: <Money v={toAccount} /> back to {sale.customer?.name ?? 'the customer'}'s account
            {toCash > 0 && <>, <Money v={toCash} /> in cash</>}.
          </p>
        ) : (
          <p className="text-sm">Refund <Money v={total} className="font-semibold" />. Exchange puts it toward a new sale instead.</p>
        )}
        {error && <p role="alert" className="text-sm text-danger">{error}</p>}
      </div>
    </Modal>
  )
}
