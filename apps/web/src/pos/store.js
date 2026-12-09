// Till state: who is signed in, the open shift, and the cart being rung up.
import { create } from 'zustand'
import bcrypt from 'bcryptjs'

export const PERM = {
  sell: 'sales.sell',
  void: 'sales.void.approve',
  return: 'sales.return.approve',
  discount: 'sales.discount.approve',
  override: 'sales.price.override',
  shift: 'sales.shift.approve',
}

export const hasPerm = (user, perm) => !!user && (user.permissions.includes('*') || user.permissions.includes(perm))

// checkPin verifies a PIN against the hash cached from the server. Works offline.
export const checkPin = (user, pin) => !!user?.pin_hash && bcrypt.compare(pin, user.pin_hash)

const emptyCart = () => ({ lines: [], discounts: [], customer: null })
let key = 0

export const usePos = create((set, get) => ({
  setup: null,
  device: null,
  shift: null,
  cashier: null,
  cart: emptyCart(),
  // approval is the open manager-PIN request: { perm, title, resolve }.
  approval: null,
  // remindOffline: set to Date.now() to show the offline warning again (shift close, sign out, menu).
  remindOffline: 0,

  set: (patch) => set(patch),
  // Signing out shows the offline warning again if sales are still only on this PC.
  signOut: () => set({ cashier: null, cart: emptyCart(), remindOffline: Date.now() }),

  addProduct: (p, qty = 1000) =>
    set(({ cart }) => {
      const same = cart.lines.findIndex((l) => l.product.id === p.id && !l.override && !l.discounts.length && !p.fractional)
      if (same >= 0) {
        const lines = cart.lines.map((l, i) => (i === same ? { ...l, qty: l.qty + qty } : l))
        return { cart: { ...cart, lines } }
      }
      return { cart: { ...cart, lines: [...cart.lines, { key: ++key, product: p, qty, override: null, discounts: [] }] } }
    }),
  updateLine: (k, patch) => set(({ cart }) => ({ cart: { ...cart, lines: cart.lines.map((l) => (l.key === k ? { ...l, ...patch } : l)) } })),
  removeLine: (k) => set(({ cart }) => ({ cart: { ...cart, lines: cart.lines.filter((l) => l.key !== k) } })),
  setCart: (patch) => set(({ cart }) => ({ cart: { ...cart, ...patch } })),
  loadCart: (cart) => set({ cart: { ...cart, lines: cart.lines.map((l) => ({ ...l, key: ++key })) } }),
  clearCart: () => set({ cart: emptyCart() }),

  // approve asks a manager for their PIN; resolves with the approving user, or null if cancelled.
  approve: (perm, title) => new Promise((resolve) => set({ approval: { perm, title, resolve } })),
  closeApproval: (user) => {
    get().approval?.resolve(user)
    set({ approval: null })
  },
}))

// ---- Pricing ----

const engineDiscount = (d) => ({ type_id: d.type.id, method: d.type.method, value: d.type.value, tax_exempt: d.type.tax_exempt })

export function engineInput(cart, setup, promos) {
  const rate = (id) => setup.tax_rates.find((r) => r.id === id)?.rate_bp ?? 0
  return {
    tax_inclusive: setup.company.tax_inclusive,
    promos,
    rounding: 0,
    discounts: cart.discounts.map(engineDiscount),
    lines: cart.lines.map((l) => ({
      product_id: l.product.id,
      category_id: l.product.category_id ?? '',
      qty: l.qty,
      price: l.product.price,
      override: l.override ? l.override.price : null,
      tax_rate_bp: rate(l.product.tax_rate_id),
      discounts: l.discounts.map(engineDiscount),
    })),
  }
}

const discountUse = (d) => ({
  type_id: d.type.id,
  method: d.type.method,
  value: d.type.value,
  tax_exempt: d.type.tax_exempt,
  reference: d.reference ?? '',
  approved_by: d.approvedBy ?? '',
})

// salePayload is the record pushed to the server, exactly as it re-checks it.
export function salePayload({ cart, input, priced, payments, change, shift, cashier }) {
  return {
    shift_id: shift.id,
    cashier_id: cashier.id,
    lines: cart.lines.map((l, i) => ({
      product_id: l.product.id,
      sku: l.product.sku,
      name: l.product.name,
      unit: l.product.unit,
      category_id: l.product.category_id ?? '',
      qty: l.qty,
      price: l.product.price,
      override: l.override ? l.override.price : null,
      override_reason: l.override?.reason ?? '',
      override_approved_by: l.override?.approvedBy ?? '',
      tax_rate_bp: input.lines[i].tax_rate_bp,
      discounts: l.discounts.map(discountUse),
      result: priced.lines[i],
    })),
    discounts: cart.discounts.map(discountUse),
    rounding_step: input.rounding,
    totals: { subtotal: priced.subtotal, exempted: priced.exempted, discount: priced.discount, tax: priced.tax, rounding: priced.rounding, total: priced.total },
    payments: payments.map((p) => ({ method_id: p.method.id, amount: p.amount, reference: p.reference ?? '' })),
    change,
    customer: cart.customer,
  }
}
