import { useEffect, useState } from 'react'
import { Trash2 } from 'lucide-react'
import { formatMoney, moneyInput, parseMoney } from '@/shared/lib/format'
import { Modal } from '@/shared/ui/Overlay'
import { tender } from '../engine'
import { addSale } from '../records'
import { printReceipt } from '../receipt'
import { salePayload, usePos } from '../store'
import { Money, PosButton, PosInput } from './kit'

// Pay takes one or more payments; cash may go over the total and gives change.
export default function Pay({ priced, input, onClose }) {
  const { setup, cart, shift, cashier, clearCart } = usePos()
  const methods = setup.payment_methods.filter((m) => m.active).sort((a, b) => a.sort_order - b.sort_order)
  const cash = methods.find((m) => m.kind === 'cash')
  const [payments, setPayments] = useState(() => (cart.credit > 0 && cash ? [{ method: cash, amount: Math.min(cart.credit, priced.total), credit: true }] : []))
  const total = priced.total
  const paid = payments.reduce((n, p) => n + p.amount, 0)
  const remaining = Math.max(total - paid, 0)
  const [method, setMethod] = useState(methods[0])
  const [amount, setAmount] = useState(() => moneyInput(remaining))
  const [reference, setReference] = useState('')
  const [error, setError] = useState(null)
  const [done, setDone] = useState(null)
  const [busy, setBusy] = useState(false)

  // setPays changes the payments and puts what's left into the amount field.
  const setPays = (next) => {
    setPayments(next)
    setAmount(moneyInput(Math.max(total - next.reduce((n, p) => n + p.amount, 0), 0)))
  }

  const addPayment = (value = parseMoney(amount)) => {
    if (!(value > 0)) return setError('Enter an amount above zero.')
    if (method.requires_reference && !reference.trim()) return setError(`Enter the ${method.name} reference number.`)
    if (method.kind !== 'cash' && value > remaining) return setError(`${method.name} can't be more than the amount due.`)
    setPays([...payments, { method, amount: value, reference: reference.trim() }])
    setReference('')
    setError(null)
  }

  const complete = async () => {
    setBusy(true)
    setError(null)
    try {
      const change = await tender(total, payments.map((p) => ({ amount: p.amount, cash: p.method.kind === 'cash' })))
      const sale = await addSale(salePayload({ cart, input, priced, payments, change, shift, cashier }), setup)
      printReceipt(sale, setup, { cashierName: cashier.name })
      const credit = payments.find((p) => p.credit)?.amount ?? 0
      clearCart()
      setDone({ sale, change, leftover: (cart.credit ?? 0) - credit })
    } catch (e) {
      setError(e.message)
    } finally {
      setBusy(false)
    }
  }

  // Enter adds the typed payment, or completes the sale once it's fully paid.
  useEffect(() => {
    const onKey = (e) => {
      if (e.key !== 'Enter' || busy) return
      e.preventDefault()
      if (done) return onClose()
      if (remaining === 0) complete()
      else addPayment()
    }
    addEventListener('keydown', onKey)
    return () => removeEventListener('keydown', onKey)
  })

  if (done) {
    return (
      <Modal open title={`Sale ${done.sale.number} complete`} onClose={onClose} footer={<PosButton variant="primary" kbd="Enter" onClick={onClose}>New sale</PosButton>}>
        <div className="flex flex-col items-center gap-1 py-4">
          <span className="text-sm text-ink-secondary">Change</span>
          <Money v={done.change} className="text-[32px] leading-9 font-bold" />
          {done.leftover > 0 && <p className="mt-2 text-sm">Also give back <Money v={done.leftover} className="font-semibold" /> of the exchange credit in cash.</p>}
          <PosButton variant="ghost" className="mt-3" onClick={() => printReceipt(done.sale, setup, { cashierName: cashier.name, reprint: true })}>Print again</PosButton>
        </div>
      </Modal>
    )
  }

  const quick = method?.kind === 'cash' && remaining > 0 ? [...new Set([remaining, ...[5000, 10000, 50000, 100000].map((s) => Math.ceil(remaining / s) * s)])].slice(0, 4) : []
  return (
    // Not dismissible: a stray tap outside must not throw away the payments entered.
    <Modal
      open
      title="Payment"
      dismissible={false}
      onClose={onClose}
      footer={
        <>
          <PosButton onClick={onClose}>Back to cart</PosButton>
          <PosButton variant="primary" kbd="Enter" disabled={remaining > 0 || busy} onClick={complete}>Complete sale</PosButton>
        </>
      }
    >
      <div className="flex flex-col gap-4">
        <div className="flex items-baseline justify-between">
          <span className="text-sm text-ink-secondary">Total due</span>
          <Money v={total} className="text-[28px] font-bold" />
        </div>
        {payments.length > 0 && (
          <ul className="flex flex-col gap-1">
            {payments.map((p, i) => (
              <li key={i} className="flex items-center justify-between rounded-sm bg-surface-muted px-3 py-2 text-sm">
                <span>{p.credit ? 'Exchange credit (cash)' : p.method.name}{p.reference && ` · ${p.reference}`}</span>
                <span className="flex items-center gap-3">
                  <Money v={p.amount} />
                  {!p.credit && <button type="button" aria-label={`Remove ${p.method.name} payment`} className="text-ink-muted hover:text-danger" onClick={() => setPays(payments.filter((_, j) => j !== i))}><Trash2 size={16} /></button>}
                </span>
              </li>
            ))}
          </ul>
        )}
        {remaining > 0 ? (
          <>
            <div className="flex flex-wrap gap-2">
              {methods.map((m) => (
                <button key={m.id} type="button" aria-pressed={method?.id === m.id} onClick={() => (setMethod(m), setError(null))}
                  className="h-11 rounded-sm border border-border-strong px-4 text-[15px] font-medium hover:bg-surface-muted aria-pressed:border-accent aria-pressed:bg-accent-subtle aria-pressed:text-accent">
                  {m.name}
                </button>
              ))}
            </div>
            <div className="grid grid-cols-2 gap-3">
              <PosInput label={`${method?.name} amount`} inputMode="decimal" autoFocus value={amount} onFocus={(e) => e.target.select()} onChange={(e) => setAmount(e.target.value)} />
              {method?.requires_reference && <PosInput label="Reference number" value={reference} onChange={(e) => setReference(e.target.value)} />}
            </div>
            {quick.length > 0 && (
              <div className="flex gap-2">
                {quick.map((v) => (
                  <PosButton key={v} className="flex-1" onClick={() => addPayment(v)}>{v === remaining ? 'Exact' : formatMoney(v)}</PosButton>
                ))}
              </div>
            )}
            <div className="flex items-center justify-between text-sm">
              <span className="text-ink-secondary">Remaining <Money v={remaining} className="font-semibold text-ink" /></span>
              <PosButton onClick={() => addPayment()}>Add payment</PosButton>
            </div>
          </>
        ) : (
          <p className="text-sm text-ink-secondary">
            Fully paid.{paid > total && <> Change due <Money v={paid - total} className="font-semibold text-ink" />.</>}
          </p>
        )}
        {error && <p role="alert" className="text-sm text-danger">{error}</p>}
      </div>
    </Modal>
  )
}
