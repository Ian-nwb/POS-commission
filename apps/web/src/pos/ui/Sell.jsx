import { useCallback, useEffect, useRef, useState } from 'react'
import { Search } from 'lucide-react'
import { formatMoney, formatQty } from '@/shared/lib/format'
import { Modal } from '@/shared/ui/Overlay'
import { activePromos, findByCode, quickPicks, searchProducts } from '../data'
import { compute } from '../engine'
import { engineInput, usePos } from '../store'
import { useSync } from '../sync'
import { Kbd, Money, PosButton } from './kit'
import { CustomerModal, DiscountModal, HeldModal, LineModal } from './CartModals'
import Pay from './Pay'
import Menu from './Menu'
import CloseShift from './CloseShift'
import { holdOrder } from '../records'

// usePriced prices the cart with the engine whenever it changes.
function usePriced(cart, setup) {
  const [state, setState] = useState(EMPTY)
  useEffect(() => {
    let live = true
    if (!cart.lines.length) return
    ;(async () => {
      const input = engineInput(cart, setup, await activePromos())
      try {
        const priced = await compute(input)
        if (live) setState({ priced, input, error: null, cart, setup })
      } catch (error) {
        if (live) setState({ priced: null, input, error, cart, setup })
      }
    })()
    return () => {
      live = false
    }
  }, [cart, setup])
  // stale: the cart changed and is being priced again; paying now would charge the old total.
  return cart.lines.length ? { ...state, stale: state.cart !== cart || state.setup !== setup } : EMPTY
}

const EMPTY = { priced: null, input: null, error: null }

export default function Sell() {
  const setup = usePos((s) => s.setup)
  const cart = usePos((s) => s.cart)
  const addProduct = usePos((s) => s.addProduct)
  const clearCart = usePos((s) => s.clearCart)
  const lastPullAt = useSync((s) => s.lastSyncAt)
  const { priced, input, error, stale } = usePriced(cart, setup)
  const [q, setQ] = useState('')
  const [found, setFound] = useState([])
  const [picks, setPicks] = useState([])
  const [notice, setNotice] = useState(null)
  // modal: { pay } | 'discount' | 'customer' | 'held' | 'menu' | 'close' | { line }
  const [modal, setModal] = useState(null)
  const searchRef = useRef(null)
  const results = q.trim() ? found : []
  const focusSearch = useCallback(() => setTimeout(() => searchRef.current?.focus(), 0), [])

  useEffect(() => {
    quickPicks().then(setPicks)
  }, [lastPullAt])
  useEffect(() => {
    let live = true
    const term = q.replace(/^\d+(\.\d+)?\*/, '').trim()
    if (term) searchProducts(term).then((r) => live && setFound(r))
    return () => {
      live = false
    }
  }, [q])
  useEffect(() => {
    if (!modal) focusSearch()
  }, [modal, focusSearch])

  const add = (p, qty) => {
    addProduct(p, qty ?? 1000)
    setQ('')
    setNotice(null)
    if (p.fractional && qty == null) {
      // Weighed items: open the line to enter the weight.
      const line = usePos.getState().cart.lines.at(-1)
      setModal({ line: line.key, focusQty: true })
    } else focusSearch()
  }

  const onSearchKey = async (e) => {
    if (e.key !== 'Enter') return
    e.preventDefault()
    const m = /^(\d+(?:\.\d+)?)\*(.+)$/.exec(q.trim())
    const code = (m ? m[2] : q).trim()
    if (!code) return
    const qty = m ? Math.round(Number(m[1]) * 1000) : undefined
    // Search here rather than use the list on screen: Enter can arrive before it has refreshed.
    const p = (await findByCode(code)) ?? (await searchProducts(code, 1))[0]
    if (!p) return setNotice(`No product matches "${code}".`)
    add(p, qty)
  }

  const canPay = priced && !stale && priced.total > 0
  const hold = async () => {
    if (!cart.lines.length) return
    await holdOrder(`${cart.lines[0].product.name}${cart.lines.length > 1 ? ` +${cart.lines.length - 1}` : ''}`, cart)
    clearCart()
    setNotice('Order held. Recall it with F6.')
  }

  // Shortcuts. F-keys are taken from the browser so F5 can't reload mid-sale.
  useEffect(() => {
    const keys = {
      F2: focusSearch,
      F4: hold,
      F6: () => setModal('held'),
      F8: () => cart.lines.length && setModal('discount'),
      F9: () => setModal('customer'),
      F10: () => setModal('menu'),
      F12: () => canPay && setModal({ pay: { priced, input } }),
    }
    const onKey = (e) => {
      if (/^F\d+$/.test(e.key)) e.preventDefault()
      if (modal) return
      if (keys[e.key]) keys[e.key]()
      else if (e.key === 'Escape') {
        if (q) setQ('')
        else if (cart.lines.length || cart.credit) setModal('cancel')
      }
    }
    addEventListener('keydown', onKey)
    return () => removeEventListener('keydown', onKey)
  })

  if (modal === 'close') return <CloseShift onCancel={() => setModal(null)} />

  const list = q ? results : picks
  return (
    <div className="flex min-h-0 flex-1">
      <section className="flex min-w-0 flex-[3] flex-col gap-3 p-4">
        <div className="relative">
          <Search size={20} className="pointer-events-none absolute top-3 left-3 text-ink-muted" aria-hidden />
          <input
            ref={searchRef}
            autoFocus
            aria-label="Scan or search products"
            placeholder="Scan a barcode or search by name or SKU. 3*code adds three."
            value={q}
            onChange={(e) => setQ(e.target.value)}
            onKeyDown={onSearchKey}
            className="h-12 w-full rounded-sm border border-border-strong bg-surface pr-24 pl-10 text-base placeholder:text-ink-muted"
          />
          <span className="absolute top-3.5 right-3"><Kbd>F2</Kbd></span>
        </div>
        {notice && <p role="status" className="text-sm text-ink-secondary">{notice}</p>}
        <div className="flex items-center justify-between text-[13px] text-ink-muted">
          <span>{q ? `${results.length} found` : 'Most sold on this register'}</span>
          <span>Stock as of last sync</span>
        </div>
        <div className="grid min-h-0 grid-cols-[repeat(auto-fill,minmax(170px,1fr))] content-start gap-2 overflow-y-auto">
          {list.map((p) => (
            <button key={p.id} type="button" onClick={() => add(p)} className="flex h-24 flex-col justify-between rounded-sm border border-border bg-surface p-3 text-left hover:border-accent hover:bg-accent-subtle">
              <span className="line-clamp-2 text-[15px] leading-5 font-medium">{p.name}</span>
              <span className="flex items-end justify-between gap-2 text-[13px]">
                <span className="font-mono text-ink-muted">{p.sku}</span>
                <span className="tabular font-semibold">{formatMoney(p.price)}</span>
              </span>
              {p.track_stock === 1 && p.stock != null && (
                <span className={`tabular text-xs ${p.stock <= 0 ? 'text-danger' : 'text-ink-muted'}`}>{formatQty(p.stock)} {p.unit} in stock</span>
              )}
            </button>
          ))}
          {q && !results.length && <p className="col-span-full text-sm text-ink-secondary">No products match this search.</p>}
        </div>
      </section>

      <section className="flex w-[40%] min-w-[400px] flex-col border-l border-border bg-surface">
        <div className="min-h-0 flex-1 overflow-y-auto">
          <table className="w-full text-[15px]">
            <thead className="sticky top-0 bg-surface-muted text-left text-[11px] font-semibold tracking-[0.04em] text-ink-secondary uppercase">
              <tr>
                <th className="h-9 px-3">Item</th>
                <th className="w-20 px-2 text-right">Qty</th>
                <th className="w-24 px-2 text-right">Price</th>
                <th className="w-28 px-3 text-right">Total</th>
              </tr>
            </thead>
            <tbody>
              {cart.lines.map((l, i) => {
                const r = priced?.lines[i]
                return (
                  <tr key={l.key} onClick={() => setModal({ line: l.key })} className="cursor-pointer border-t border-border align-top hover:bg-surface-muted">
                    <td className="px-3 py-2">
                      <div className="font-medium">{l.product.name}</div>
                      <div className="text-xs text-ink-muted">
                        {[l.override && 'Price override', ...l.discounts.map((d) => d.type.name), r?.promo_id && 'Promo', r?.tax_exempt && 'Tax exempt'].filter(Boolean).join(' · ')}
                      </div>
                    </td>
                    <td className="tabular px-2 py-2 text-right">{formatQty(l.qty)}</td>
                    <td className="tabular px-2 py-2 text-right">{r ? formatMoney(r.unit_price) : ''}</td>
                    <td className="tabular px-3 py-2 text-right">{r ? formatMoney(r.total) : ''}</td>
                  </tr>
                )
              })}
            </tbody>
          </table>
          {!cart.lines.length && <p className="p-6 text-center text-sm text-ink-muted">Scan or pick an item to start a sale.</p>}
        </div>

        <div className="border-t border-border px-4 py-3">
          {error && <p role="alert" className="mb-2 text-sm text-danger">{error.message}</p>}
          {cart.customer && <p className="mb-1 text-sm text-ink-secondary">Customer: {cart.customer.name}</p>}
          {cart.credit > 0 && <p className="mb-1 text-sm text-ink-secondary">Exchange credit: {formatMoney(cart.credit)}</p>}
          <dl className="tabular grid grid-cols-[1fr_auto] gap-y-0.5 text-sm text-ink-secondary">
            <dt>Subtotal</dt>
            <dd className="text-right">{formatMoney(priced?.subtotal ?? 0)}</dd>
            {priced?.exempted > 0 && (
              <>
                <dt>Tax exemption</dt>
                <dd className="text-right">{formatMoney(-priced.exempted)}</dd>
              </>
            )}
            <dt>Discounts {cart.discounts.length > 0 && `(${cart.discounts.map((d) => d.type.name).join(', ')})`}</dt>
            <dd className="text-right">{formatMoney(-(priced?.discount ?? 0))}</dd>
            <dt>{setup.company.tax_inclusive ? 'Tax included' : 'Tax'}</dt>
            <dd className="text-right">{formatMoney(priced?.tax ?? 0)}</dd>
          </dl>
          <div className="mt-2 flex items-baseline justify-between">
            <span className="text-[15px] font-semibold">Total due</span>
            <Money v={priced?.total ?? 0} className="text-[32px] leading-9 font-bold" />
          </div>
        </div>

        <div className="grid grid-cols-3 gap-2 border-t border-border p-3">
          <PosButton kbd="F8" disabled={!cart.lines.length} onClick={() => setModal('discount')}>Discount</PosButton>
          <PosButton kbd="F9" onClick={() => setModal('customer')}>Customer</PosButton>
          <PosButton kbd="F10" onClick={() => setModal('menu')}>Menu</PosButton>
          <PosButton kbd="F4" disabled={!cart.lines.length} onClick={hold}>Hold</PosButton>
          <PosButton kbd="F6" onClick={() => setModal('held')}>Recall</PosButton>
          <PosButton kbd="Esc" disabled={!cart.lines.length && !cart.credit} onClick={() => setModal('cancel')}>Cancel</PosButton>
          <PosButton variant="primary" tall kbd="F12" className="col-span-3" disabled={!canPay} onClick={() => setModal({ pay: { priced, input } })}>
            Pay {priced ? formatMoney(priced.total) : ''}
          </PosButton>
        </div>
      </section>

      {modal?.line && <LineModal lineKey={modal.line} focusQty={modal.focusQty} onClose={() => setModal(null)} />}
      {modal === 'discount' && <DiscountModal onClose={() => setModal(null)} />}
      {modal === 'customer' && <CustomerModal onClose={() => setModal(null)} />}
      {modal === 'held' && <HeldModal onClose={() => setModal(null)} />}
      {modal === 'menu' && <Menu onClose={() => setModal(null)} onCloseShift={() => setModal('close')} />}
      {modal === 'cancel' && (
        <Modal
          open
          title="Cancel this order?"
          onClose={() => setModal(null)}
          footer={
            <>
              <PosButton onClick={() => setModal(null)}>Keep order</PosButton>
              <PosButton variant="danger" onClick={() => (clearCart(), setModal(null))}>Cancel order</PosButton>
            </>
          }
        >
          <p className="text-sm">
            {cart.lines.length > 0 && `All ${cart.lines.length} items will be removed. `}
            {cart.credit > 0 ? `The return is already recorded: give the customer ${formatMoney(cart.credit)} in cash.` : 'Nothing is recorded.'}
          </p>
        </Modal>
      )}
      {modal?.pay && <Pay priced={modal.pay.priced} input={modal.pay.input} onClose={() => setModal(null)} />}
    </div>
  )
}
