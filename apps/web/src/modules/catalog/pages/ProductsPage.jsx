import { useState } from 'react'
import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query'
import { Plus, Trash2, Upload } from 'lucide-react'
import { api } from '@/shared/api/client'
import { useCan } from '@/shared/auth/session'
import { formatDateTime, formatMoney, moneyInput, parseMoney, useCompany } from '@/shared/lib/format'
import { useDebounced } from '@/shared/lib/forms'
import { Button, IconButton } from '@/shared/ui/Button'
import { Badge, StatusBadge } from '@/shared/ui/Badge'
import { DataTable, nextSort, sortParam } from '@/shared/ui/DataTable'
import { Checkbox, FormSection, Input, Select } from '@/shared/ui/form'
import { ImportModal } from '@/shared/ui/ImportModal'
import { Drawer } from '@/shared/ui/Overlay'
import { ErrorNote, ExportButtons, FilterSelect, PageHeader, SearchInput, Toolbar } from '@/shared/ui/Page'
import { useBranches } from '@/app/queries'
import { PERM } from '../perms'
import { UNITS, useCategories, useTaxRates } from '../queries'

const LIMIT = 25

export default function ProductsPage() {
  const canManage = useCan(PERM.products)
  const [q, setQ] = useState('')
  const [categoryId, setCategoryId] = useState('')
  const [status, setStatus] = useState('active')
  const [sort, setSort] = useState({ key: 'name', dir: 'asc' })
  const [page, setPage] = useState(1)
  const [editing, setEditing] = useState(null)
  const [importing, setImporting] = useState(false)
  const qc = useQueryClient()
  const search = useDebounced(q)
  const filters = { q: search, category_id: categoryId, status }
  const query = { ...filters, sort: sortParam(sort), page, limit: LIMIT }

  const products = useQuery({ queryKey: ['catalog', 'products', query], queryFn: () => api('/catalog/products', { query }), placeholderData: (p) => p })
  const { data: categories } = useCategories()
  const catName = Object.fromEntries((categories?.data ?? []).map((c) => [c.id, c.name]))
  const reset = (fn) => (v) => {
    fn(v)
    setPage(1)
  }

  const columns = [
    { key: 'sku', header: 'SKU', sortable: true, mono: true, width: 140 },
    { key: 'name', header: 'Name', sortable: true, cell: (p) => <span className="font-medium">{p.name}</span> },
    { key: 'category', header: 'Category', cell: (p) => catName[p.category_id] ?? '' },
    { key: 'unit', header: 'Unit', width: 70 },
    { key: 'price', header: 'Price', sortable: true, align: 'right', cell: (p) => formatMoney(p.price) },
    { key: 'track', header: 'Stock', cell: (p) => (p.track_stock ? '' : <span className="text-ink-muted">Not tracked</span>) },
    { key: 'status', header: 'Status', cell: (p) => <StatusBadge status={p.status} /> },
  ]

  return (
    <>
      <PageHeader
        description="Everything you sell. Prices are company-wide unless a branch has its own price."
        actions={
          canManage && (
            <div className="flex gap-2">
              <Button icon={Upload} onClick={() => setImporting(true)}>Import CSV</Button>
              <Button variant="primary" icon={Plus} onClick={() => setEditing('new')}>New product</Button>
            </div>
          )
        }
      />
      <Toolbar right={<ExportButtons path="/catalog/products/export" query={filters} />}>
        <SearchInput value={q} onChange={reset(setQ)} placeholder="Search name, SKU or barcode" />
        <FilterSelect
          label="Category"
          value={categoryId}
          onChange={reset(setCategoryId)}
          options={[{ value: '', label: 'All' }, ...(categories?.data ?? []).map((c) => ({ value: c.id, label: c.name }))]}
        />
        <FilterSelect
          label="Status"
          value={status}
          onChange={reset(setStatus)}
          options={[{ value: 'active', label: 'Active' }, { value: 'archived', label: 'Archived' }, { value: '', label: 'All' }]}
        />
      </Toolbar>
      <DataTable
        columns={columns}
        rows={products.data?.data}
        loading={products.isLoading}
        error={products.error}
        empty={search || categoryId ? 'No products match these filters.' : 'No products yet. Add one or import a CSV.'}
        sort={sort}
        onSort={(k) => setSort(nextSort(sort, k))}
        pagination={products.data && { page, limit: LIMIT, total: products.data.total, onPage: setPage }}
        onRowClick={canManage ? setEditing : undefined}
      />
      {editing && <ProductDrawer key={editing.id ?? 'new'} product={editing === 'new' ? null : editing} onClose={() => setEditing(null)} />}
      {importing && (
        <ImportModal
          title="Import products"
          path="/catalog/products/import"
          help={
            <>
              <p>Products are matched by SKU: new SKUs are added, existing ones are updated. Nothing is saved if any row has a problem.</p>
              <p className="mt-2">
                Columns: <span className="font-mono text-[13px]">SKU, Name</span> (required), and optionally{' '}
                <span className="font-mono text-[13px]">Category, Unit, Price, Barcodes, Tax, Track stock, Status</span>. Export the product list to get a file in this format.
              </p>
            </>
          }
          summary={(r) => `${r.created} products added and ${r.updated} updated.`}
          onDone={() => qc.invalidateQueries({ queryKey: ['catalog'] })}
          onClose={() => setImporting(false)}
        />
      )}
    </>
  )
}

function ProductDrawer({ product, onClose }) {
  const isNew = !product
  const qc = useQueryClient()
  const { data: categories } = useCategories()
  const { data: rates } = useTaxRates()
  const { data: branches } = useBranches()
  const defaultTax = rates?.data.find((r) => r.is_default && r.active)?.id ?? ''
  const [v, setV] = useState(() =>
    product
      ? {
          ...product,
          price: moneyInput(product.price),
          barcodes: (product.barcodes ?? []).join(' '),
          category_id: product.category_id ?? '',
          tax_rate_id: product.tax_rate_id ?? '',
          branch_prices: product.branch_prices.map((bp) => ({ ...bp, price: moneyInput(bp.price) })),
        }
      : { sku: '', name: '', category_id: '', unit: 'pc', price: '', barcodes: '', tax_rate_id: null, track_stock: true, status: 'active', branch_prices: [] },
  )
  const set = (patch) => setV((x) => ({ ...x, ...patch }))
  const taxRateId = v.tax_rate_id ?? defaultTax // new products start with the default rate once rates load
  const [localErrors, setLocalErrors] = useState({})

  const save = useMutation({
    mutationFn: (body) => api(isNew ? '/catalog/products' : `/catalog/products/${product.id}`, { method: isNew ? 'POST' : 'PUT', body }),
    onSuccess: () => {
      qc.invalidateQueries({ queryKey: ['catalog'] })
      onClose()
    },
  })
  const submit = () => {
    const price = parseMoney(v.price)
    const bps = v.branch_prices.map((bp) => ({ branch_id: bp.branch_id, price: parseMoney(bp.price) }))
    const errs = {}
    if (!(price >= 0)) errs.price = 'Enter a price, e.g. 85.00.'
    if (bps.some((bp) => !bp.branch_id || !(bp.price >= 0))) errs.branch_prices = 'Choose a branch and enter a price for each row.'
    setLocalErrors(errs)
    if (Object.keys(errs).length) return
    save.mutate({
      sku: v.sku,
      name: v.name,
      category_id: v.category_id,
      unit: v.unit,
      price,
      barcodes: v.barcodes.split(/[\s,;]+/).filter(Boolean),
      tax_rate_id: taxRateId,
      track_stock: v.track_stock,
      status: isNew ? 'active' : v.status,
      branch_prices: bps,
    })
  }
  const errors = { ...(save.error?.fields ?? {}), ...localErrors }
  const known = ['sku', 'name', 'category_id', 'unit', 'price', 'barcodes', 'tax_rate_id', 'branch_prices', 'status']
  const unmapped = save.error && !Object.keys(save.error.fields ?? {}).some((k) => known.some((f) => k.startsWith(f))) ? save.error : null
  const branchOptions = (branches?.data ?? []).map((b) => ({ value: b.id, label: `${b.name} (${b.code})` }))

  return (
    <Drawer
      open
      width={600}
      title={isNew ? 'New product' : `Edit ${product.name}`}
      onClose={onClose}
      footer={
        <>
          <Button onClick={onClose}>Cancel</Button>
          <Button variant="primary" loading={save.isPending} onClick={submit}>{isNew ? 'Create product' : 'Save changes'}</Button>
        </>
      }
    >
      <form
        onSubmit={(e) => {
          e.preventDefault()
          submit()
        }}
        className="flex flex-col gap-6"
      >
        <ErrorNote error={unmapped} />
        <FormSection title="Details">
          <div className="grid grid-cols-[180px_1fr] gap-4">
            <Input label="SKU" hint="Your item code." value={v.sku} error={errors.sku} onChange={(e) => set({ sku: e.target.value.toUpperCase() })} />
            <Input label="Name" placeholder="e.g. Coke 1.5L" value={v.name} error={errors.name} onChange={(e) => set({ name: e.target.value })} />
          </div>
          <div className="grid grid-cols-2 gap-4">
            <Select
              label="Category"
              value={v.category_id}
              error={errors.category_id}
              onChange={(e) => set({ category_id: e.target.value })}
              options={[{ value: '', label: 'None' }, ...(categories?.data ?? []).filter((c) => c.active || c.id === v.category_id).map((c) => ({ value: c.id, label: c.name }))]}
            />
            <Select label="Unit" hint="Weighed units allow decimals." value={v.unit} error={errors.unit} onChange={(e) => set({ unit: e.target.value })} options={UNITS} />
          </div>
          <Input
            label="Barcodes"
            optional
            hint="Scan or type. Separate several with spaces."
            value={v.barcodes}
            error={errors.barcodes ?? Object.entries(errors).find(([k]) => k.startsWith('barcodes['))?.[1]}
            onChange={(e) => set({ barcodes: e.target.value })}
          />
          <Checkbox label="Track stock" hint="Turn off for services and items you don't count, like bags." checked={v.track_stock} onChange={(e) => set({ track_stock: e.target.checked })} />
          {!isNew && (
            <Select
              label="Status"
              hint="Archived products can't be sold or received."
              value={v.status}
              onChange={(e) => set({ status: e.target.value })}
              options={[{ value: 'active', label: 'Active' }, { value: 'archived', label: 'Archived' }]}
            />
          )}
        </FormSection>

        <FormSection title="Price and tax">
          <div className="grid grid-cols-2 gap-4">
            <Input label="Price" inputMode="decimal" placeholder="0.00" value={v.price} error={errors.price} onChange={(e) => set({ price: e.target.value })} />
            <Select
              label="Tax rate"
              value={taxRateId}
              error={errors.tax_rate_id}
              onChange={(e) => set({ tax_rate_id: e.target.value })}
              options={[{ value: '', label: 'Not taxed' }, ...(rates?.data ?? []).filter((r) => r.active || r.id === taxRateId).map((r) => ({ value: r.id, label: r.name }))]}
            />
          </div>
          <div className="flex flex-col gap-2">
            <span className="text-[13px] font-medium text-ink-secondary">Branch prices</span>
            {v.branch_prices.length === 0 && <p className="text-xs text-ink-muted">Every branch sells at the price above.</p>}
            {v.branch_prices.map((bp, i) => (
              <div key={i} className="grid grid-cols-[1fr_140px_32px] items-start gap-2">
                <Select
                  aria-label="Branch"
                  value={bp.branch_id}
                  options={[{ value: '', label: 'Choose a branch' }, ...branchOptions]}
                  onChange={(e) => set({ branch_prices: v.branch_prices.map((x, j) => (j === i ? { ...x, branch_id: e.target.value } : x)) })}
                />
                <Input
                  aria-label="Branch price"
                  inputMode="decimal"
                  placeholder="0.00"
                  value={bp.price}
                  onChange={(e) => set({ branch_prices: v.branch_prices.map((x, j) => (j === i ? { ...x, price: e.target.value } : x)) })}
                />
                <IconButton icon={Trash2} label="Remove branch price" onClick={() => set({ branch_prices: v.branch_prices.filter((_, j) => j !== i) })} />
              </div>
            ))}
            {errors.branch_prices && <p className="text-xs text-danger">{errors.branch_prices}</p>}
            {v.branch_prices.length < branchOptions.length && (
              <div>
                <Button variant="ghost" size="sm" icon={Plus} onClick={() => set({ branch_prices: [...v.branch_prices, { branch_id: '', price: v.price }] })}>
                  Add branch price
                </Button>
              </div>
            )}
          </div>
        </FormSection>
        {!isNew && <PriceHistory productId={product.id} branches={branches?.data ?? []} />}
        <button type="submit" hidden />
      </form>
    </Drawer>
  )
}

function PriceHistory({ productId, branches }) {
  const { data: company } = useCompany()
  const history = useQuery({ queryKey: ['catalog', 'price-history', productId], queryFn: () => api(`/catalog/products/${productId}/price-history`) })
  const code = Object.fromEntries(branches.map((b) => [b.id, b.code]))
  const price = (v) => (v == null ? '–' : formatMoney(v))
  return (
    <FormSection title="Price history">
      {history.isLoading && <p className="text-sm text-ink-muted">Loading…</p>}
      {history.data?.data.length === 0 && <p className="text-sm text-ink-muted">No price changes yet.</p>}
      {history.data?.data.length > 0 && (
        <table className="w-full text-sm">
          <thead className="text-left text-[11px] font-semibold tracking-[0.04em] text-ink-secondary uppercase">
            <tr className="border-b border-border">
              <th className="h-8">Date</th>
              <th>Applies to</th>
              <th className="text-right">Old</th>
              <th className="text-right">New</th>
              <th className="pl-4">By</th>
            </tr>
          </thead>
          <tbody>
            {history.data.data.map((h) => (
              <tr key={h.id} className="h-8 border-b border-border last:border-0">
                <td>{formatDateTime(h.at, company?.timezone)}</td>
                <td>{h.branch_id ? <Badge>{code[h.branch_id] ?? 'Branch'}</Badge> : 'All branches'}</td>
                <td className="tabular text-right text-ink-secondary">{price(h.old)}</td>
                <td className="tabular text-right">{price(h.new)}</td>
                <td className="pl-4 text-ink-secondary">{h.changed_by}</td>
              </tr>
            ))}
          </tbody>
        </table>
      )}
    </FormSection>
  )
}
