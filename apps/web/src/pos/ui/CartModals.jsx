import { useEffect, useState } from 'react'
import { Trash2 } from 'lucide-react'
import { formatDateTime, formatMoney, moneyInput, parseMoney, parseQty, qtyInput } from '@/shared/lib/format'
import { Modal } from '@/shared/ui/Overlay'
import { heldOrders } from '../data'
import { dropHeld } from '../records'
import { PERM, hasPerm, usePos } from '../store'
import { PosButton, PosInput } from './kit'

// useDiscount asks for a reference and a manager's approval when the discount type needs them.
function useApplyDiscount() {
  const approve = usePos((s) => s.approve)
  return async (type, reference) => {
    if (type.requires_reference && !reference.trim()) return { error: `Enter the ${type.reference_label || 'reference'}.` }
    let approvedBy
    if (type.requires_approval) {
      const u = await approve(PERM.discount, `Approve ${type.name}`)
      if (!u) return { error: 'The discount needs a manager’s approval.' }
      approvedBy = u.id
    }
    return { discount: { type, reference: reference.trim(), approvedBy } }
  }
}

function DiscountPicker({ scope, applied, onApply, onRemove }) {
  const setup = usePos((s) => s.setup)
  const apply = useApplyDiscount()
  const [type, setType] = useState(null)
  const [reference, setReference] = useState('')
  const [error, setError] = useState(null)
  const types = setup.discount_types.filter((t) => t.active && t.scope === scope)
  const label = (t) => (t.method === 'percent' ? `${(t.value / 100).toFixed(t.value % 100 ? 2 : 0)}%` : formatMoney(t.value))
  return (
    <div className="flex flex-col gap-3">
      {applied.map((d, i) => (
        <div key={i} className="flex items-center justify-between rounded-sm border border-border px-3 py-2 text-sm">
          <span>{d.type.name}{d.reference && ` · ${d.reference}`}</span>
          <button type="button" aria-label={`Remove ${d.type.name}`} onClick={() => onRemove(i)} className="text-ink-muted hover:text-danger"><Trash2 size={16} /></button>
        </div>
      ))}
      {!types.length && <p className="text-sm text-ink-secondary">No {scope} discounts are set up.</p>}
      <div className="grid grid-cols-2 gap-2">
        {types.map((t) => (
          <button key={t.id} type="button" onClick={() => (setType(t), setError(null))} aria-pressed={type?.id === t.id}
            className="flex h-14 flex-col items-start justify-center rounded-sm border border-border-strong px-3 text-left hover:bg-surface-muted aria-pressed:border-accent aria-pressed:bg-accent-subtle">
            <span className="text-[15px] font-medium">{t.name}</span>
            <span className="text-xs text-ink-muted">{label(t)}{t.tax_exempt && ' · tax exempt'}{t.requires_approval && ' · manager'}</span>
          </button>
        ))}
      </div>
      {type?.requires_reference && <PosInput label={type.reference_label || 'Reference'} autoFocus value={reference} onChange={(e) => setReference(e.target.value)} />}
      {error && <p role="alert" className="text-sm text-danger">{error}</p>}
      {type && (
        <PosButton
          variant="primary"
          onClick={async () => {
            const r = await apply(type, reference)
            if (r.error) return setError(r.error)
            onApply(r.discount)
            setType(null)
            setReference('')
          }}
        >
          Apply {type.name}
        </PosButton>
      )}
    </div>
  )
}

export function DiscountModal({ onClose }) {
  const cart = usePos((s) => s.cart)
  const setCart = usePos((s) => s.setCart)
  return (
    <Modal open title="Order discount" onClose={onClose} footer={<PosButton onClick={onClose}>Done</PosButton>}>
      <DiscountPicker
        scope="order"
        applied={cart.discounts}
        onApply={(d) => setCart({ discounts: [...cart.discounts, d] })}
        onRemove={(i) => setCart({ discounts: cart.discounts.filter((_, j) => j !== i) })}
      />
    </Modal>
  )
}

export function LineModal({ lineKey, focusQty, onClose }) {
  const line = usePos((s) => s.cart.lines.find((l) => l.key === lineKey))
  const cashier = usePos((s) => s.cashier)
  const { updateLine, removeLine, approve } = usePos.getState()
  const [qty, setQty] = useState(() => qtyInput(line?.qty))
  const [price, setPrice] = useState(() => (line?.override ? moneyInput(line.override.price) : ''))
  const [reason, setReason] = useState(line?.override?.reason ?? '')
  const [error, setError] = useState(null)
  useEffect(() => {
    if (!line) onClose()
  }, [line, onClose])
  if (!line) return null
  const p = line.product
  const q = parseQty(qty)
  const qtyOk = q > 0 && (p.fractional || q % 1000 === 0)

  const save = async () => {
    if (!qtyOk) return setError(p.fractional ? 'Enter a quantity above zero.' : 'Enter a whole number above zero.')
    let override = null
    if (price.trim()) {
      const v = parseMoney(price)
      if (!(v >= 0)) return setError('Enter a price, e.g. 85.00.')
      if (!reason.trim()) return setError('Enter a reason for the price override.')
      if (line.override?.price === v && line.override.reason === reason.trim()) override = line.override
      else if (hasPerm(cashier, PERM.override)) override = { price: v, reason: reason.trim() }
      else {
        const u = await approve(PERM.override, `Approve price override for ${p.name}`)
        if (!u) return setError('The price override needs a manager’s approval.')
        override = { price: v, reason: reason.trim(), approvedBy: u.id }
      }
    }
    updateLine(lineKey, { qty: q, override })
    onClose()
  }

  return (
    <Modal
      open
      title={p.name}
      onClose={onClose}
      footer={
        <>
          <PosButton variant="ghost" className="mr-auto text-danger" onClick={() => (removeLine(lineKey), onClose())}>Remove item</PosButton>
          <PosButton onClick={onClose}>Cancel</PosButton>
          <PosButton variant="primary" onClick={save}>Save</PosButton>
        </>
      }
    >
      <form className="flex flex-col gap-4" onSubmit={(e) => (e.preventDefault(), save())}>
        <p className="text-sm text-ink-secondary">{p.sku} · list price {formatMoney(p.price)} per {p.unit}</p>
        <PosInput label={p.fractional ? `Quantity (${p.unit})` : 'Quantity'} inputMode="decimal" autoFocus={focusQty !== false} value={qty} onFocus={(e) => e.target.select()} onChange={(e) => setQty(e.target.value)} />
        <div className="grid grid-cols-2 gap-3">
          <PosInput label="Override price" inputMode="decimal" placeholder={moneyInput(p.price)} hint="Leave empty for the list price." value={price} onChange={(e) => setPrice(e.target.value)} />
          <PosInput label="Reason" placeholder="e.g. Damaged box" value={reason} onChange={(e) => setReason(e.target.value)} />
        </div>
        {error && <p role="alert" className="text-sm text-danger">{error}</p>}
        <button type="submit" hidden />
      </form>
      <div className="mt-4 border-t border-border pt-4">
        <h3 className="mb-2 text-[13px] font-medium text-ink-secondary">Line discounts</h3>
        <DiscountPicker
          scope="line"
          applied={line.discounts}
          onApply={(d) => updateLine(lineKey, { discounts: [...line.discounts, d] })}
          onRemove={(i) => updateLine(lineKey, { discounts: line.discounts.filter((_, j) => j !== i) })}
        />
      </div>
    </Modal>
  )
}

export function CustomerModal({ onClose }) {
  const cart = usePos((s) => s.cart)
  const setCart = usePos((s) => s.setCart)
  const [c, setC] = useState(cart.customer ?? { name: '', tax_id: '', address: '' })
  return (
    <Modal
      open
      title="Customer details"
      onClose={onClose}
      footer={
        <>
          {cart.customer && <PosButton variant="ghost" className="mr-auto" onClick={() => (setCart({ customer: null }), onClose())}>Remove</PosButton>}
          <PosButton onClick={onClose}>Cancel</PosButton>
          <PosButton variant="primary" disabled={!c.name.trim()} onClick={() => (setCart({ customer: { name: c.name.trim(), tax_id: c.tax_id.trim(), address: c.address.trim() } }), onClose())}>Save</PosButton>
        </>
      }
    >
      <div className="flex flex-col gap-3">
        <p className="text-sm text-ink-secondary">Printed on the receipt for business buyers. Not saved anywhere else.</p>
        <PosInput label="Name" autoFocus value={c.name} onChange={(e) => setC({ ...c, name: e.target.value })} />
        <PosInput label="Tax ID" value={c.tax_id} onChange={(e) => setC({ ...c, tax_id: e.target.value })} />
        <PosInput label="Address" value={c.address} onChange={(e) => setC({ ...c, address: e.target.value })} />
      </div>
    </Modal>
  )
}

export function HeldModal({ onClose }) {
  const setup = usePos((s) => s.setup)
  const cart = usePos((s) => s.cart)
  const loadCart = usePos((s) => s.loadCart)
  const [held, setHeld] = useState(null)
  useEffect(() => {
    heldOrders().then(setHeld)
  }, [])
  return (
    <Modal open title="Held orders" onClose={onClose} footer={<PosButton onClick={onClose}>Close</PosButton>}>
      {held && !held.length && <p className="text-sm text-ink-secondary">No held orders.</p>}
      {cart.lines.length > 0 && held?.length > 0 && <p className="mb-2 text-sm text-warning">Finish or hold the current order before recalling one.</p>}
      <div className="flex flex-col gap-2">
        {held?.map((h) => (
          <button
            key={h.id}
            type="button"
            disabled={cart.lines.length > 0}
            onClick={async () => {
              loadCart(h.cart)
              await dropHeld(h.id)
              onClose()
            }}
            className="flex h-14 items-center justify-between rounded-sm border border-border-strong px-3 text-left hover:bg-surface-muted disabled:opacity-50"
          >
            <span className="text-[15px] font-medium">{h.label}</span>
            <span className="text-xs text-ink-muted">{formatDateTime(h.created_at, setup.branch.timezone)} · {h.cart.lines.length} items</span>
          </button>
        ))}
      </div>
    </Modal>
  )
}
