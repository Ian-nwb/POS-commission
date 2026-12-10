import { useState } from 'react'
import { useMutation, useQueryClient } from '@tanstack/react-query'
import { useNavigate, useParams } from 'react-router'
import { Ban, FileDown, PackagePlus, Pencil, Plus, Send } from 'lucide-react'
import { api, download } from '@/shared/api/client'
import { useCan, useSession } from '@/shared/auth/session'
import { formatDateTime, formatMoney, formatQty, moneyInput, parseMoney, parseQty, qtyInput, useCompany } from '@/shared/lib/format'
import { useDebounced } from '@/shared/lib/forms'
import { StatusBadge } from '@/shared/ui/Badge'
import { Button } from '@/shared/ui/Button'
import { DataTable, nextSort, sortParam } from '@/shared/ui/DataTable'
import { Input, Select } from '@/shared/ui/form'
import { Modal } from '@/shared/ui/Overlay'
import { ErrorNote, FilterSelect, PageHeader, Panel, SearchInput, Toolbar } from '@/shared/ui/Page'
import { ProductPicker } from '@/shared/ui/ProductPicker'
import { PERM } from '../perms'
import { Facts, LineEditor, NumberCell, lineValue, useBranchQuery, useSuppliers } from '../shared'

const LIMIT = 25

export default function PurchaseOrdersPage() {
  const canCreate = useCan(PERM.stockIn)
  const navigate = useNavigate()
  const { data: company } = useCompany()
  const [q, setQ] = useState('')
  const [status, setStatus] = useState('')
  const [sort, setSort] = useState({ key: 'created_at', dir: 'desc' })
  const [page, setPage] = useState(1)
  const search = useDebounced(q)
  const query = { q: search, status, sort: sortParam(sort), page, limit: LIMIT }
  const list = useBranchQuery(['purchase-orders', query], '/inventory/purchase-orders', query, { placeholderData: (p) => p })

  const columns = [
    { key: 'number', header: 'Number', sortable: true, mono: true, width: 130 },
    { key: 'created_at', header: 'Created', sortable: true, cell: (o) => formatDateTime(o.created_at, company?.timezone) },
    { key: 'supplier_name', header: 'Supplier' },
    { key: 'status', header: 'Status', cell: (o) => <StatusBadge status={o.status} /> },
    { key: 'lines', header: 'Items', align: 'right', cell: (o) => o.lines.length },
    { key: 'total', header: 'Total', sortable: true, align: 'right', cell: (o) => formatMoney(o.total) },
    { key: 'created_by', header: 'By' },
  ]

  return (
    <>
      <PageHeader
        description="Orders sent to suppliers. Receive a delivery against an order to add the stock and track what is still to come."
        actions={canCreate && <Button variant="primary" icon={Plus} onClick={() => navigate('/inventory/purchase-orders/new')}>New purchase order</Button>}
      />
      <Toolbar>
        <SearchInput
          value={q}
          onChange={(v) => {
            setQ(v)
            setPage(1)
          }}
          placeholder="Search number, supplier or note"
        />
        <FilterSelect
          label="Status"
          value={status}
          onChange={(v) => {
            setStatus(v)
            setPage(1)
          }}
          options={[
            { value: '', label: 'All' },
            { value: 'draft', label: 'Draft' },
            { value: 'ordered', label: 'Ordered' },
            { value: 'partial', label: 'Partly received' },
            { value: 'received', label: 'Received' },
            { value: 'cancelled', label: 'Cancelled' },
          ]}
        />
      </Toolbar>
      <DataTable
        columns={columns}
        rows={list.data?.data}
        loading={list.isLoading}
        error={list.error}
        empty={search || status ? 'No purchase orders match these filters.' : 'No purchase orders in this branch yet.'}
        sort={sort}
        onSort={(k) => setSort(nextSort(sort, k))}
        pagination={list.data && { page, limit: LIMIT, total: list.data.total, onPage: setPage }}
        onRowClick={(o) => navigate(`/inventory/purchase-orders/${o.id}`)}
      />
    </>
  )
}

export function NewPurchaseOrderPage() {
  return <PurchaseOrderForm />
}

export function EditPurchaseOrderPage() {
  const { id } = useParams()
  const doc = useBranchQuery(['purchase-order', id], `/inventory/purchase-orders/${id}`)
  if (doc.error) return <ErrorNote error={doc.error} />
  if (!doc.data) return null
  return <PurchaseOrderForm order={doc.data} />
}

let seq = 0

function PurchaseOrderForm({ order }) {
  const navigate = useNavigate()
  const branchId = useSession((s) => s.branchId)
  const qc = useQueryClient()
  const { data: suppliers } = useSuppliers()
  const [head, setHead] = useState({ supplier_id: order?.supplier_id ?? '', note: order?.note ?? '' })
  const [lines, setLines] = useState(() =>
    (order?.lines ?? []).map((l) => ({ key: ++seq, product: { id: l.product_id, sku: l.sku, name: l.name, unit: l.unit }, qty: qtyInput(l.qty), cost: moneyInput(l.unit_cost) })),
  )
  const [touched, setTouched] = useState(false)

  const add = (p) => {
    const existing = lines.find((l) => l.product.id === p.id)
    if (existing) return setLines(lines.map((l) => (l === existing ? { ...l, qty: String((Number(l.qty) || 0) + 1) } : l)))
    setLines([...lines, { key: ++seq, product: p, qty: '1', cost: '' }])
  }
  const parsed = lines.map((l) => ({ qty: parseQty(l.qty), cost: parseMoney(l.cost) }))
  const total = parsed.reduce((n, l) => n + (l.qty > 0 && l.cost >= 0 ? lineValue(l.qty, l.cost) : 0), 0)
  const invalid = !head.supplier_id || parsed.some((l) => !(l.qty > 0) || !(l.cost >= 0))

  const save = useMutation({
    mutationFn: () =>
      api(order ? `/inventory/purchase-orders/${order.id}` : '/inventory/purchase-orders', {
        method: order ? 'PUT' : 'POST',
        body: { ...head, lines: lines.map((l, i) => ({ product_id: l.product.id, qty: parsed[i].qty, unit_cost: parsed[i].cost })) },
      }),
    onSuccess: (o) => {
      qc.invalidateQueries({ queryKey: ['inventory', branchId] })
      navigate(`/inventory/purchase-orders/${o.id}`, { replace: true })
    },
  })
  const errors = save.error?.fields ?? {}
  const submit = () => {
    setTouched(true)
    if (!invalid && lines.length) save.mutate()
  }

  return (
    <>
      <PageHeader description={order ? <span className="font-mono text-[13px]">{order.number}</span> : 'Saved as a draft. Stock changes only when a delivery is received against it.'} />
      <div className="flex flex-col gap-4">
        <Panel>
          <div className="grid grid-cols-3 gap-4">
            <Select
              label="Supplier"
              value={head.supplier_id}
              error={errors.supplier_id ?? (touched && !head.supplier_id ? 'Choose a supplier.' : undefined)}
              onChange={(e) => setHead({ ...head, supplier_id: e.target.value })}
              options={[{ value: '', label: 'Choose a supplier' }, ...(suppliers?.data ?? []).filter((s) => s.active).map((s) => ({ value: s.id, label: s.name }))]}
            />
            <div className="col-span-2">
              <Input label="Note" optional hint="For example the agreed delivery date or payment terms." value={head.note} error={errors.note} onChange={(e) => setHead({ ...head, note: e.target.value })} />
            </div>
          </div>
        </Panel>
        <Panel>
          <div className="max-w-xl">
            <ProductPicker trackedOnly onPick={add} />
          </div>
        </Panel>
        <LineEditor
          lines={lines}
          setLines={setLines}
          errors={errors}
          columns={[
            { key: 'qty', header: 'Qty', align: 'right', width: 120, cell: (l, set) => <NumberCell label={`Quantity of ${l.product.name}`} value={l.qty} invalid={touched && !(parseQty(l.qty) > 0)} onChange={(qty) => set({ qty })} /> },
            { key: 'cost', header: 'Unit cost', align: 'right', width: 140, cell: (l, set) => <NumberCell label={`Unit cost of ${l.product.name}`} value={l.cost} invalid={touched && !(parseMoney(l.cost) >= 0)} onChange={(cost) => set({ cost })} /> },
            {
              key: 'total',
              header: 'Line total',
              align: 'right',
              width: 140,
              cell: (l) => {
                const q = parseQty(l.qty)
                const c = parseMoney(l.cost)
                return q > 0 && c >= 0 ? formatMoney(lineValue(q, c)) : '–'
              },
            },
          ]}
        />
        {!lines.length && <p className="text-sm text-ink-secondary">Scan or search for the products to order.</p>}
        {touched && parsed.some((l) => !(l.qty > 0) || !(l.cost >= 0)) && <p className="text-sm text-danger">Enter a quantity above zero and a unit cost for every line.</p>}
        <ErrorNote error={save.error && !Object.keys(errors).length ? save.error : null} />
        <div className="flex items-center justify-end gap-4 border-t border-border pt-4">
          <span className="tabular text-sm text-ink-secondary">
            Total <span className="ml-2 text-[15px] font-semibold text-ink">{formatMoney(total)}</span>
          </span>
          <Button onClick={() => navigate(order ? `/inventory/purchase-orders/${order.id}` : '/inventory/purchase-orders')}>Cancel</Button>
          <Button variant="primary" disabled={!lines.length} loading={save.isPending} onClick={submit}>
            Save draft
          </Button>
        </div>
      </div>
    </>
  )
}

export function PurchaseOrderPage() {
  const { id } = useParams()
  const navigate = useNavigate()
  const branchId = useSession((s) => s.branchId)
  const qc = useQueryClient()
  const canEdit = useCan(PERM.stockIn)
  const { data: company } = useCompany()
  const [confirm, setConfirm] = useState(null) // 'order' | 'cancel'
  const doc = useBranchQuery(['purchase-order', id], `/inventory/purchase-orders/${id}`)
  const pdf = useMutation({ mutationFn: () => download(`/inventory/purchase-orders/${id}/pdf`) })
  const o = doc.data
  if (doc.error) return <ErrorNote error={doc.error} />
  if (!o) return null
  const tz = company?.timezone
  const open = o.status === 'ordered' || o.status === 'partial'

  return (
    <>
      <PageHeader
        description={
          <span className="flex items-center gap-2">
            <span className="font-mono text-[13px]">{o.number}</span> <StatusBadge status={o.status} />
          </span>
        }
        actions={
          <>
            <Button icon={FileDown} loading={pdf.isPending} onClick={() => pdf.mutate()}>Download PDF</Button>
            {canEdit && o.status !== 'received' && o.status !== 'cancelled' && (
              <Button variant="danger-ghost" icon={Ban} onClick={() => setConfirm('cancel')}>Cancel order</Button>
            )}
            {canEdit && o.status === 'draft' && (
              <>
                <Button icon={Pencil} onClick={() => navigate(`/inventory/purchase-orders/${o.id}/edit`)}>Edit</Button>
                <Button variant="primary" icon={Send} onClick={() => setConfirm('order')}>Mark as ordered</Button>
              </>
            )}
            {canEdit && open && (
              <Button variant="primary" icon={PackagePlus} onClick={() => navigate(`/inventory/stock-ins/new?po=${o.id}`)}>Receive delivery</Button>
            )}
          </>
        }
      />
      <div className="flex flex-col gap-4">
        <ErrorNote error={pdf.error} />
        <Panel>
          <Facts
            items={[
              ['Supplier', o.supplier_name],
              ['Created', `${formatDateTime(o.created_at, tz)} by ${o.created_by}`],
              o.ordered_at && ['Ordered', formatDateTime(o.ordered_at, tz)],
              o.note && ['Note', o.note],
            ]}
          />
        </Panel>
        <DataTable
          columns={[
            { key: 'sku', header: 'SKU', mono: true, width: 140 },
            { key: 'name', header: 'Product' },
            { key: 'unit', header: 'Unit', width: 80 },
            { key: 'qty', header: 'Ordered', align: 'right', cell: (l) => formatQty(l.qty) },
            { key: 'received', header: 'Received', align: 'right', cell: (l) => formatQty(l.received) },
            { key: 'left', header: 'Still to come', align: 'right', cell: (l) => formatQty(Math.max(l.qty - l.received, 0)) },
            { key: 'unit_cost', header: 'Unit cost', align: 'right', cell: (l) => formatMoney(l.unit_cost) },
            { key: 'value', header: 'Line total', align: 'right', cell: (l) => formatMoney(lineValue(l.qty, l.unit_cost)) },
          ]}
          rows={o.lines}
          rowKey={(l) => l.product_id}
        />
        <p className="tabular text-right text-sm text-ink-secondary">
          Total <span className="ml-2 text-[15px] font-semibold text-ink">{formatMoney(o.total)}</span>
        </p>
      </div>
      {confirm && (
        <StatusModal
          order={o}
          action={confirm}
          onClose={() => setConfirm(null)}
          onDone={() => qc.invalidateQueries({ queryKey: ['inventory', branchId] })}
        />
      )}
    </>
  )
}

function StatusModal({ order: o, action, onClose, onDone }) {
  const m = useMutation({
    mutationFn: () => api(`/inventory/purchase-orders/${o.id}/${action}`, { method: 'POST' }),
    onSuccess: () => {
      onDone()
      onClose()
    },
  })
  const ordering = action === 'order'
  return (
    <Modal
      open
      title={ordering ? `Mark ${o.number} as ordered?` : `Cancel purchase order ${o.number}?`}
      onClose={onClose}
      footer={
        <>
          <Button onClick={onClose}>Back</Button>
          <Button variant={ordering ? 'primary' : 'danger'} loading={m.isPending} onClick={() => m.mutate()}>
            {ordering ? 'Mark as ordered' : 'Cancel order'}
          </Button>
        </>
      }
    >
      <div className="flex flex-col gap-3 text-sm">
        <p>
          {ordering
            ? `Do this once the order has been sent to ${o.supplier_name}. The order can't be edited after this, and deliveries can be received against it.`
            : o.status === 'partial'
              ? 'Nothing more can be received against this order. Stock already received stays in stock.'
              : 'The order is kept for the record but nothing can be received against it. Stock does not change.'}
        </p>
        <ErrorNote error={m.error} />
      </div>
    </Modal>
  )
}
