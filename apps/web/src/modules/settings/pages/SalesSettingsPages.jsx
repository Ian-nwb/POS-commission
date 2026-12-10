import { useCan } from '@/shared/auth/session'
import { Badge } from '@/shared/ui/Badge'
import { Checkbox, Input, Select } from '@/shared/ui/form'
import { formatMoney, formatPercentBP, moneyInput, parseMoney, parsePercentBP, useCompany } from '@/shared/lib/format'
import { useBranches } from '@/app/queries'
import { CrudPage } from '@/shared/ui/CrudPage'
import { PERM } from '../perms'

const activeBadge = (r) => (r.active ? <Badge tone="accent">Active</Badge> : <Badge>Inactive</Badge>)
const yes = (b) => (b ? 'Yes' : '')

// ---- Payment methods ----

export function PaymentMethodsPage() {
  const canManage = useCan(PERM.settings)
  const { data: branches } = useBranches()
  const code = Object.fromEntries((branches?.data ?? []).map((b) => [b.id, b.code]))
  const columns = [
    { key: 'name', header: 'Name', sortable: true, cell: (m) => <span className="font-medium">{m.name}</span> },
    { key: 'requires_reference', header: 'Reference no.', cell: (m) => (m.requires_reference ? 'Required' : '') },
    { key: 'branches', header: 'Branches', cell: (m) => (m.branch_ids.length ? m.branch_ids.map((id) => code[id] ?? '–').join(', ') : 'All') },
    { key: 'sort_order', header: 'Order', sortable: true, align: 'right' },
    { key: 'system', header: 'Type', cell: (m) => (m.system ? <Badge>Built-in</Badge> : m.kind === 'account' ? <Badge tone="accent">Charge to account</Badge> : '') },
    { key: 'active', header: 'Status', cell: activeBadge },
  ]
  return (
    <CrudPage
      queryKey={['org', 'payment-methods']}
      path="/org/payment-methods"
      description="How customers can pay. The POS records the method and an optional reference number; it doesn't process payments."
      columns={columns}
      defaultSort={{ key: 'sort_order', dir: 'asc' }}
      empty="No payment methods."
      noun="payment method"
      canManage={canManage}
      initial={(m) => (m ? { ...m } : { name: '', kind: 'other', requires_reference: false, branch_ids: [], sort_order: 10, active: true, system: false })}
      toBody={(v) => ({ name: v.name, kind: v.kind, requires_reference: v.requires_reference, branch_ids: v.branch_ids, sort_order: Number(v.sort_order) || 0, active: v.active })}
      Form={PaymentMethodForm}
      formProps={{ branches: branches?.data ?? [] }}
    />
  )
}

function PaymentMethodForm({ value: v, set, errors, branches, isNew }) {
  const toggleBranch = (id) => set({ branch_ids: v.branch_ids.includes(id) ? v.branch_ids.filter((b) => b !== id) : [...v.branch_ids, id] })
  return (
    <>
      <Input label="Name" placeholder="e.g. GCash" value={v.name} error={errors.name} onChange={(e) => set({ name: e.target.value })} />
      {!v.system && (
        <Select
          label="Type"
          disabled={!isNew}
          hint={isNew ? 'Charge to account puts the sale on a customer account, paid later. It can\'t be changed after saving.' : 'The type can\'t be changed after saving.'}
          value={v.kind}
          error={errors.kind}
          onChange={(e) => set({ kind: e.target.value })}
          options={[
            { value: 'other', label: 'Paid now (card, e-wallet, bank transfer)' },
            { value: 'account', label: 'Charge to account' },
          ]}
        />
      )}
      {!v.system && (
        <Checkbox
          label="Require a reference number"
          hint="The cashier must type the transaction or approval number."
          checked={v.requires_reference}
          onChange={(e) => set({ requires_reference: e.target.checked })}
        />
      )}
      <Input label="Display order" type="number" min={0} hint="Lower numbers appear first at the POS." value={v.sort_order} error={errors.sort_order} onChange={(e) => set({ sort_order: e.target.value })} />
      <div className="flex flex-col gap-1.5">
        <span className="text-[13px] font-medium text-ink-secondary">Branches</span>
        <p className="text-xs text-ink-muted">Leave all unticked to allow it in every branch.</p>
        <div className="grid grid-cols-2 gap-2">
          {branches.map((b) => (
            <Checkbox key={b.id} label={`${b.name} (${b.code})`} checked={v.branch_ids.includes(b.id)} onChange={() => toggleBranch(b.id)} />
          ))}
        </div>
      </div>
      <Checkbox
        label="Active"
        hint={v.system ? 'Cash is built in and always available.' : undefined}
        disabled={v.system}
        checked={v.active}
        onChange={(e) => set({ active: e.target.checked })}
      />
    </>
  )
}

// ---- Tax rates ----

export function TaxRatesPage() {
  const canManage = useCan(PERM.settings)
  const columns = [
    { key: 'name', header: 'Name', sortable: true, cell: (t) => <span className="font-medium">{t.name}</span> },
    { key: 'rate_bp', header: 'Rate', sortable: true, align: 'right', cell: (t) => formatPercentBP(t.rate_bp) },
    { key: 'is_default', header: 'Default', cell: (t) => (t.is_default ? <Badge tone="accent">Default</Badge> : '') },
    { key: 'active', header: 'Status', cell: activeBadge },
  ]
  return (
    <CrudPage
      queryKey={['org', 'tax-rates']}
      path="/org/tax-rates"
      description="Tax rates you can assign to products. New products use the default rate."
      columns={columns}
      defaultSort={{ key: 'name', dir: 'asc' }}
      empty="No tax rates yet. Add one if your prices include or add tax."
      noun="tax rate"
      canManage={canManage}
      initial={(t) => (t ? { ...t, rate: moneyInput(t.rate_bp) } : { name: '', rate: '', is_default: false, active: true })}
      toBody={(v) => ({ name: v.name, rate_bp: parsePercentBP(v.rate), is_default: v.is_default, active: v.active })}
      Form={TaxRateForm}
    />
  )
}

function TaxRateForm({ value: v, set, errors }) {
  return (
    <>
      <Input label="Name" placeholder="e.g. VAT" value={v.name} error={errors.name} onChange={(e) => set({ name: e.target.value })} />
      <Input label="Rate (%)" inputMode="decimal" placeholder="e.g. 12" value={v.rate} error={errors.rate_bp} onChange={(e) => set({ rate: e.target.value })} />
      <Checkbox label="Default for new products" checked={v.is_default} onChange={(e) => set({ is_default: e.target.checked })} />
      {errors.is_default && <p className="text-xs text-danger">{errors.is_default}</p>}
      <Checkbox label="Active" checked={v.active} onChange={(e) => set({ active: e.target.checked })} />
    </>
  )
}

// ---- Discount types ----

export function DiscountTypesPage() {
  const canManage = useCan(PERM.settings)
  const { data: company } = useCompany()
  const amount = (d) => (d.method === 'percent' ? formatPercentBP(d.value) : formatMoney(d.value, company?.currency))
  const columns = [
    { key: 'name', header: 'Name', sortable: true, cell: (d) => <span className="font-medium">{d.name}</span> },
    { key: 'value', header: 'Amount', align: 'right', cell: amount },
    { key: 'scope', header: 'Applies to', cell: (d) => (d.scope === 'line' ? 'One item' : 'Whole sale') },
    { key: 'requires_reference', header: 'Reference', cell: (d) => d.reference_label },
    { key: 'requires_approval', header: 'Approval', cell: (d) => yes(d.requires_approval) },
    { key: 'tax_exempt', header: 'Tax exempt', cell: (d) => yes(d.tax_exempt) },
    { key: 'active', header: 'Status', cell: activeBadge },
  ]
  return (
    <CrudPage
      queryKey={['org', 'discount-types']}
      path="/org/discount-types"
      description="Discounts cashiers can apply. Every use is logged with who applied and who approved it."
      columns={columns}
      defaultSort={{ key: 'name', dir: 'asc' }}
      empty="No discount types yet."
      noun="discount type"
      canManage={canManage}
      initial={(d) =>
        d
          ? { ...d, amount: moneyInput(d.value) } // basis points and minor units both have 2 decimals
          : { name: '', method: 'percent', amount: '', scope: 'order', requires_reference: false, reference_label: '', requires_approval: false, tax_exempt: false, active: true }
      }
      toBody={(v) => ({
        name: v.name,
        method: v.method,
        value: v.method === 'percent' ? parsePercentBP(v.amount) : parseMoney(v.amount),
        scope: v.scope,
        requires_reference: v.requires_reference,
        reference_label: v.requires_reference ? v.reference_label : '',
        requires_approval: v.requires_approval,
        tax_exempt: v.tax_exempt,
        active: v.active,
      })}
      Form={DiscountTypeForm}
      formProps={{ currency: company?.currency }}
    />
  )
}

function DiscountTypeForm({ value: v, set, errors, currency }) {
  return (
    <>
      <Input label="Name" placeholder="e.g. Senior citizen" value={v.name} error={errors.name} onChange={(e) => set({ name: e.target.value })} />
      <div className="grid grid-cols-2 gap-4">
        <Select
          label="Type"
          value={v.method}
          options={[{ value: 'percent', label: 'Percentage' }, { value: 'fixed', label: 'Fixed amount' }]}
          onChange={(e) => set({ method: e.target.value })}
        />
        <Input
          label={v.method === 'percent' ? 'Percentage (%)' : `Amount (${currency ?? ''})`}
          inputMode="decimal"
          placeholder={v.method === 'percent' ? 'e.g. 20' : 'e.g. 50.00'}
          value={v.amount}
          error={errors.value}
          onChange={(e) => set({ amount: e.target.value })}
        />
      </div>
      <Select
        label="Applies to"
        value={v.scope}
        options={[{ value: 'order', label: 'Whole sale' }, { value: 'line', label: 'One item' }]}
        onChange={(e) => set({ scope: e.target.value })}
      />
      <Checkbox label="Require a reference" hint="e.g. an ID card number, recorded with the sale." checked={v.requires_reference} onChange={(e) => set({ requires_reference: e.target.checked })} />
      {v.requires_reference && (
        <Input label="Reference label" placeholder="e.g. ID number" value={v.reference_label} error={errors.reference_label} onChange={(e) => set({ reference_label: e.target.value })} />
      )}
      <Checkbox label="Require manager approval" hint="A manager enters their PIN at the POS." checked={v.requires_approval} onChange={(e) => set({ requires_approval: e.target.checked })} />
      <Checkbox label="Tax exempt" hint="Removes tax from the discounted items." checked={v.tax_exempt} onChange={(e) => set({ tax_exempt: e.target.checked })} />
      <Checkbox label="Active" checked={v.active} onChange={(e) => set({ active: e.target.checked })} />
    </>
  )
}
