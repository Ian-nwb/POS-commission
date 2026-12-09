import { useQuery } from '@tanstack/react-query'
import { X } from 'lucide-react'
import { api } from '@/shared/api/client'
import { useCan } from '@/shared/auth/session'
import { formatDateTime, formatMoney, formatPercentBP, moneyInput, parseMoney, useCompany } from '@/shared/lib/format'
import { Badge } from '@/shared/ui/Badge'
import { IconButton } from '@/shared/ui/Button'
import { CrudPage } from '@/shared/ui/CrudPage'
import { Checkbox, Input, Select } from '@/shared/ui/form'
import { ProductPicker } from '@/shared/ui/ProductPicker'
import { useBranches } from '@/app/queries'
import { PERM } from '../perms'
import { useCategories } from '../queries'

function promoState(p, now = Date.now()) {
  if (!p.active) return ['Inactive', 'neutral']
  if (new Date(p.ends_at) < now) return ['Ended', 'neutral']
  if (new Date(p.starts_at) > now) return ['Scheduled', 'warning']
  return ['Running', 'accent']
}

// <input type="datetime-local"> works in local time; the API stores UTC.
const toLocalInput = (iso) => {
  const d = new Date(iso)
  return new Date(d.getTime() - d.getTimezoneOffset() * 60_000).toISOString().slice(0, 16)
}
const fromLocalInput = (s) => (s ? new Date(s).toISOString() : '')

export default function PromosPage() {
  const { data: company } = useCompany()
  const { data: branches } = useBranches()
  const { data: categories } = useCategories()
  const code = Object.fromEntries((branches?.data ?? []).map((b) => [b.id, b.code]))
  const tz = company?.timezone
  const columns = [
    { key: 'name', header: 'Name', sortable: true, cell: (p) => <span className="font-medium">{p.name}</span> },
    { key: 'value', header: 'Discount', align: 'right', cell: (p) => (p.method === 'percent' ? `${formatPercentBP(p.value)} off` : `Sells at ${formatMoney(p.value)}`) },
    {
      key: 'applies',
      header: 'Applies to',
      cell: (p) => [p.product_ids.length && `${p.product_ids.length} products`, p.category_ids.length && `${p.category_ids.length} categories`].filter(Boolean).join(', '),
    },
    { key: 'branches', header: 'Branches', cell: (p) => (p.branch_ids.length ? p.branch_ids.map((id) => code[id] ?? '–').join(', ') : 'All') },
    { key: 'starts_at', header: 'Runs', sortable: true, cell: (p) => `${formatDateTime(p.starts_at, tz)} to ${formatDateTime(p.ends_at, tz)}` },
    {
      key: 'state',
      header: 'Status',
      cell: (p) => {
        const [label, tone] = promoState(p)
        return <Badge tone={tone}>{label}</Badge>
      },
    },
  ]
  return (
    <CrudPage
      queryKey={['catalog', 'promos']}
      path="/catalog/promos"
      description="Scheduled promo prices. The POS applies them automatically during the dates you set."
      columns={columns}
      defaultSort={{ key: 'starts_at', dir: 'desc' }}
      empty="No promos yet."
      noun="promo"
      canManage={useCan(PERM.promos)}
      initial={(p) =>
        p
          ? { ...p, value: moneyInput(p.value), starts_at: toLocalInput(p.starts_at), ends_at: toLocalInput(p.ends_at) }
          : { name: '', method: 'percent', value: '', product_ids: [], category_ids: [], branch_ids: [], starts_at: '', ends_at: '', active: true }
      }
      toBody={(v) => ({
        name: v.name,
        method: v.method,
        value: parseMoney(v.value), // basis points and minor units both have 2 decimals
        product_ids: v.product_ids,
        category_ids: v.category_ids,
        branch_ids: v.branch_ids,
        starts_at: fromLocalInput(v.starts_at),
        ends_at: fromLocalInput(v.ends_at),
        active: v.active,
      })}
      Form={PromoForm}
      formProps={{ categories: categories?.data ?? [], branches: branches?.data ?? [] }}
    />
  )
}

const toggle = (list, id) => (list.includes(id) ? list.filter((x) => x !== id) : [...list, id])

function PromoForm({ value: v, set, errors, categories, branches }) {
  const picked = useQuery({
    queryKey: ['catalog', 'products', 'ids', v.product_ids],
    queryFn: () => api('/catalog/products', { query: { ids: v.product_ids.join(','), limit: 200 } }),
    enabled: v.product_ids.length > 0,
    placeholderData: (p) => p,
  })
  const products = v.product_ids.length ? (picked.data?.data ?? []) : []
  return (
    <>
      <Input label="Name" placeholder="e.g. Weekend drinks sale" value={v.name} error={errors.name} onChange={(e) => set({ name: e.target.value })} />
      <div className="grid grid-cols-2 gap-4">
        <Select
          label="Type"
          value={v.method}
          onChange={(e) => set({ method: e.target.value })}
          options={[{ value: 'percent', label: 'Percentage off' }, { value: 'price', label: 'Fixed promo price' }]}
        />
        <Input
          label={v.method === 'percent' ? 'Percentage (%)' : 'Promo price'}
          inputMode="decimal"
          placeholder={v.method === 'percent' ? 'e.g. 10' : 'e.g. 79.00'}
          value={v.value}
          error={errors.value}
          onChange={(e) => set({ value: e.target.value })}
        />
      </div>
      <div className="grid grid-cols-2 gap-4">
        <Input label="Starts" type="datetime-local" value={v.starts_at} error={errors.starts_at} onChange={(e) => set({ starts_at: e.target.value })} />
        <Input label="Ends" type="datetime-local" value={v.ends_at} error={errors.ends_at} onChange={(e) => set({ ends_at: e.target.value })} />
      </div>
      <div className="flex flex-col gap-2">
        <ProductPicker label="Products" onPick={(p) => !v.product_ids.includes(p.id) && set({ product_ids: [...v.product_ids, p.id] })} />
        {errors.product_ids && <p className="text-xs text-danger">{errors.product_ids}</p>}
        {products.map((p) => (
          <div key={p.id} className="flex h-8 items-center gap-3 rounded-sm border border-border px-2 text-sm">
            <span className="w-28 truncate font-mono text-[13px] text-ink-secondary">{p.sku}</span>
            <span className="flex-1 truncate">{p.name}</span>
            <IconButton icon={X} label={`Remove ${p.name}`} onClick={() => set({ product_ids: v.product_ids.filter((id) => id !== p.id) })} />
          </div>
        ))}
      </div>
      {categories.length > 0 && (
        <div className="flex flex-col gap-1.5">
          <span className="text-[13px] font-medium text-ink-secondary">Whole categories</span>
          <div className="grid grid-cols-2 gap-2">
            {categories.map((c) => (
              <Checkbox key={c.id} label={c.name} checked={v.category_ids.includes(c.id)} onChange={() => set({ category_ids: toggle(v.category_ids, c.id) })} />
            ))}
          </div>
        </div>
      )}
      <div className="flex flex-col gap-1.5">
        <span className="text-[13px] font-medium text-ink-secondary">Branches</span>
        <p className="text-xs text-ink-muted">Leave all unticked to run it in every branch.</p>
        <div className="grid grid-cols-2 gap-2">
          {branches.map((b) => (
            <Checkbox key={b.id} label={`${b.name} (${b.code})`} checked={v.branch_ids.includes(b.id)} onChange={() => set({ branch_ids: toggle(v.branch_ids, b.id) })} />
          ))}
        </div>
      </div>
      <Checkbox label="Active" hint="Turn off to stop a promo early." checked={v.active} onChange={(e) => set({ active: e.target.checked })} />
    </>
  )
}
