import { useState } from 'react'
import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query'
import { Upload } from 'lucide-react'
import { api } from '@/shared/api/client'
import { useCan, useSession } from '@/shared/auth/session'
import { formatDateTime, formatMoney, formatQty, parseQty, qtyInput, useCompany } from '@/shared/lib/format'
import { useDebounced } from '@/shared/lib/forms'
import { Badge } from '@/shared/ui/Badge'
import { Button } from '@/shared/ui/Button'
import { DataTable } from '@/shared/ui/DataTable'
import { FormSection, Input } from '@/shared/ui/form'
import { ImportModal } from '@/shared/ui/ImportModal'
import { Drawer } from '@/shared/ui/Overlay'
import { ErrorNote, ExportButtons, FilterSelect, PageHeader, SearchInput, Toolbar } from '@/shared/ui/Page'
import { useCategories } from '@/modules/catalog/queries'
import { PERM } from '../perms'
import { signedQty, useBranchQuery } from '../shared'

const LIMIT = 25

export function stockBadge(r) {
  if (r.qty < 0) return <Badge tone="danger">Negative</Badge>
  if (r.low) return <Badge tone="warning">Low</Badge>
  return null
}

export default function StockPage() {
  const canSettings = useCan(PERM.settings)
  const [q, setQ] = useState('')
  const [categoryId, setCategoryId] = useState('')
  const [filter, setFilter] = useState('')
  const [page, setPage] = useState(1)
  const [open, setOpen] = useState(null)
  const [importing, setImporting] = useState(false)
  const qc = useQueryClient()
  const search = useDebounced(q)
  const filters = { q: search, category_id: categoryId, filter }
  const stock = useBranchQuery(['stock', filters, page], '/inventory/stock', { ...filters, page, limit: LIMIT }, { placeholderData: (p) => p })
  const { data: categories } = useCategories()
  const reset = (fn) => (v) => {
    fn(v)
    setPage(1)
  }

  const columns = [
    { key: 'sku', header: 'SKU', mono: true, width: 140 },
    { key: 'name', header: 'Product', cell: (r) => <span className="font-medium">{r.name}</span> },
    { key: 'location', header: 'Location', width: 100 },
    { key: 'qty', header: 'On hand', align: 'right', cell: (r) => `${formatQty(r.qty)} ${r.unit}` },
    { key: 'avg_cost', header: 'Avg cost', align: 'right', cell: (r) => formatMoney(r.avg_cost) },
    { key: 'value', header: 'Value', align: 'right', cell: (r) => formatMoney(r.value) },
    { key: 'reorder_point', header: 'Reorder at', align: 'right', cell: (r) => (r.reorder_point ? formatQty(r.reorder_point) : '') },
    { key: 'state', header: '', width: 90, cell: stockBadge },
  ]

  return (
    <>
      <PageHeader
        description="On-hand quantity and average cost of every product that tracks stock, in this branch."
        actions={canSettings && <Button icon={Upload} onClick={() => setImporting(true)}>Import opening stock</Button>}
      />
      <Toolbar right={<ExportButtons path="/inventory/stock/export" query={filters} />}>
        <SearchInput value={q} onChange={reset(setQ)} placeholder="Search name, SKU or barcode" />
        <FilterSelect
          label="Category"
          value={categoryId}
          onChange={reset(setCategoryId)}
          options={[{ value: '', label: 'All' }, ...(categories?.data ?? []).map((c) => ({ value: c.id, label: c.name }))]}
        />
        <FilterSelect
          label="Show"
          value={filter}
          onChange={reset(setFilter)}
          options={[{ value: '', label: 'All products' }, { value: 'low', label: 'Low stock' }, { value: 'negative', label: 'Negative stock' }]}
        />
      </Toolbar>
      <DataTable
        columns={columns}
        rows={stock.data?.data}
        rowKey={(r) => r.product_id}
        loading={stock.isLoading}
        error={stock.error}
        empty={filter ? 'Nothing to show. No products match this view.' : 'No products track stock yet. Add products in Catalog.'}
        pagination={stock.data && { page, limit: LIMIT, total: stock.data.total, onPage: setPage }}
        onRowClick={(r) => setOpen(r.product_id)}
      />
      {open && <StockDrawer productId={open} onClose={() => setOpen(null)} />}
      {importing && (
        <ImportModal
          title="Import opening stock"
          path="/inventory/opening-stock"
          help={
            <>
              <p>Adds stock to this branch as opening balances and sets the average cost. Use it once when a branch starts using the system.</p>
              <p className="mt-2">
                Columns: <span className="font-mono text-[13px]">sku, qty, unit_cost</span> and optionally <span className="font-mono text-[13px]">location</span>. Nothing is posted if any row has a problem.
              </p>
            </>
          }
          summary={(r) => `Opening stock posted for ${r.posted} products.`}
          onDone={() => qc.invalidateQueries({ queryKey: ['inventory'] })}
          onClose={() => setImporting(false)}
        />
      )}
    </>
  )
}

const moveLabel = { opening: 'Opening stock', stock_in: 'Stock in', adjustment: 'Adjustment', count: 'Stock count', sale: 'Sale', void: 'Void', return: 'Return', transfer_out: 'Transfer out', transfer_in: 'Transfer in', supplier_return: 'Supplier return' }

function StockDrawer({ productId, onClose }) {
  const canSettings = useCan(PERM.settings)
  const { data: company } = useCompany()
  const tz = company?.timezone
  const [page, setPage] = useState(1)
  const item = useBranchQuery(['stock-item', productId], `/inventory/stock/${productId}`)
  const ledger = useBranchQuery(['ledger', productId, page], `/inventory/stock/${productId}/ledger`, { page, limit: 10 }, { placeholderData: (p) => p })
  const costs = useBranchQuery(['costs', productId], `/inventory/stock/${productId}/costs`)
  const s = item.data

  return (
    <Drawer open width={640} title={s ? s.name : 'Stock'} onClose={onClose}>
      {item.error && <ErrorNote error={item.error} />}
      {s && (
        <div className="flex flex-col gap-6">
          <div className="grid grid-cols-3 gap-4">
            <Figure label="On hand" value={`${formatQty(s.qty)} ${s.unit}`} badge={stockBadge(s)} />
            <Figure label="Average cost" value={formatMoney(s.avg_cost)} />
            <Figure label="Stock value" value={formatMoney(s.value)} />
          </div>
          {canSettings ? <StockSettings item={s} /> : <p className="text-sm text-ink-secondary">Location {s.location || 'not set'} · Reorder at {formatQty(s.reorder_point)}</p>}

          <AllBranches productId={productId} unit={s.unit} />

          <section className="flex flex-col gap-2">
            <div className="flex items-center justify-between">
              <h3 className="text-[15px] font-semibold">Stock card</h3>
              <ExportButtons path={`/inventory/stock/${productId}/ledger/export`} />
            </div>
            <DataTable
              columns={[
                { key: 'at', header: 'Date', cell: (m) => formatDateTime(m.at, tz) },
                { key: 'type', header: 'Type', cell: (m) => moveLabel[m.type] ?? m.type },
                { key: 'ref_no', header: 'Reference', mono: true },
                { key: 'qty', header: 'Change', align: 'right', cell: (m) => signedQty(m.qty) },
                { key: 'qty_after', header: 'Balance', align: 'right', cell: (m) => formatQty(m.qty_after) },
                { key: 'unit_cost', header: 'Cost', align: 'right', cell: (m) => formatMoney(m.unit_cost) },
              ]}
              rows={ledger.data?.data}
              loading={ledger.isLoading}
              error={ledger.error}
              empty="No movements yet."
              pagination={ledger.data && ledger.data.total > 10 && { page, limit: 10, total: ledger.data.total, onPage: setPage }}
            />
          </section>

          <section className="flex flex-col gap-2">
            <h3 className="text-[15px] font-semibold">Purchase costs</h3>
            <DataTable
              columns={[
                { key: 'at', header: 'Received', cell: (c) => formatDateTime(c.at, tz) },
                { key: 'number', header: 'Stock in', mono: true },
                { key: 'supplier_name', header: 'Supplier', cell: (c) => c.supplier_name || <span className="text-ink-muted">None</span> },
                { key: 'qty', header: 'Qty', align: 'right', cell: (c) => formatQty(c.qty) },
                { key: 'unit_cost', header: 'Unit cost', align: 'right', cell: (c) => formatMoney(c.unit_cost) },
              ]}
              rows={costs.data?.data}
              rowKey={(c) => c.number}
              loading={costs.isLoading}
              error={costs.error}
              empty="Not received through stock in yet."
            />
          </section>
        </div>
      )}
    </Drawer>
  )
}

// Stock of the product in every branch the user can access, including what is on its way.
function AllBranches({ productId, unit }) {
  const branchId = useSession((s) => s.branchId)
  const rows = useQuery({ queryKey: ['inventory', 'across', productId], queryFn: () => api(`/inventory/products/${productId}/branches`) })
  if ((rows.data?.data.length ?? 0) < 2 && !rows.error) return null
  const total = (rows.data?.data ?? []).reduce((n, r) => n + r.qty, 0)
  return (
    <section className="flex flex-col gap-2">
      <h3 className="text-[15px] font-semibold">All branches</h3>
      <DataTable
        columns={[
          { key: 'branch', header: 'Branch', cell: (r) => <span className={r.branch_id === branchId ? 'font-medium' : ''}>{r.branch_name} ({r.branch_code})</span> },
          { key: 'qty', header: 'On hand', align: 'right', cell: (r) => <span className={r.qty < 0 ? 'text-danger' : ''}>{formatQty(r.qty)}</span> },
          { key: 'in_transit', header: 'In transit', align: 'right', cell: (r) => (r.in_transit ? formatQty(r.in_transit) : '') },
          { key: 'reorder_point', header: 'Reorder at', align: 'right', cell: (r) => (r.reorder_point ? formatQty(r.reorder_point) : '') },
          { key: 'value', header: 'Value', align: 'right', cell: (r) => formatMoney(r.value) },
        ]}
        rows={rows.data?.data}
        rowKey={(r) => r.branch_id}
        loading={rows.isLoading}
        error={rows.error}
        empty="No stock in any branch."
      />
      <p className="tabular text-right text-xs text-ink-muted">Total on hand {formatQty(total)} {unit}</p>
    </section>
  )
}

function Figure({ label, value, badge }) {
  return (
    <div className="rounded-md border border-border px-4 py-3">
      <p className="text-[13px] text-ink-muted">{label}</p>
      <p className="tabular mt-1 flex items-center gap-2 text-[22px] leading-7 font-semibold">
        {value} {badge}
      </p>
    </div>
  )
}

function StockSettings({ item }) {
  const branchId = useSession((s) => s.branchId)
  const qc = useQueryClient()
  const [v, setV] = useState({ reorder_point: qtyInput(item.reorder_point), reorder_qty: qtyInput(item.reorder_qty), location: item.location })
  const [saved, setSaved] = useState(false)
  const set = (patch) => {
    setSaved(false)
    setV((x) => ({ ...x, ...patch }))
  }
  const point = parseQty(v.reorder_point || '0')
  const qty = parseQty(v.reorder_qty || '0')
  const save = useMutation({
    mutationFn: () => api(`/inventory/stock/${item.product_id}`, { method: 'PUT', body: { reorder_point: point, reorder_qty: qty, location: v.location } }),
    onSuccess: () => {
      setSaved(true)
      qc.invalidateQueries({ queryKey: ['inventory', branchId] })
    },
  })
  const err = save.error?.fields ?? {}
  return (
    <FormSection title="Reorder and location">
      <div className="grid grid-cols-3 gap-4">
        <Input label="Reorder at" hint="Shows on the reorder list at or below this." inputMode="decimal" value={v.reorder_point} error={Number.isNaN(point) ? 'Enter a quantity.' : err.reorder_point} onChange={(e) => set({ reorder_point: e.target.value })} />
        <Input label="Order quantity" hint="Usual quantity to order." inputMode="decimal" value={v.reorder_qty} error={Number.isNaN(qty) ? 'Enter a quantity.' : err.reorder_qty} onChange={(e) => set({ reorder_qty: e.target.value })} />
        <Input label="Shelf location" hint="Groups count sheets." placeholder="e.g. A1" value={v.location} error={err.location} onChange={(e) => set({ location: e.target.value })} />
      </div>
      <div className="flex items-center justify-end gap-3">
        {saved && <span className="text-sm text-success">Saved.</span>}
        <Button loading={save.isPending} disabled={Number.isNaN(point) || Number.isNaN(qty)} onClick={() => save.mutate()}>Save reorder settings</Button>
      </div>
    </FormSection>
  )
}
