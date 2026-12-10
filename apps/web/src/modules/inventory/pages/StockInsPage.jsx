import { useState } from 'react'
import { useMutation, useQueryClient } from '@tanstack/react-query'
import { Link, useNavigate, useParams, useSearchParams } from 'react-router'
import { FileDown, Plus } from 'lucide-react'
import { api, download } from '@/shared/api/client'
import { useCan, useSession } from '@/shared/auth/session'
import { formatDateTime, formatMoney, moneyInput, parseMoney, parseQty, qtyInput, useCompany } from '@/shared/lib/format'
import { useDebounced } from '@/shared/lib/forms'
import { Button } from '@/shared/ui/Button'
import { DataTable, nextSort, sortParam } from '@/shared/ui/DataTable'
import { Input, Select, Textarea } from '@/shared/ui/form'
import { ErrorNote, PageHeader, Panel, SearchInput, Toolbar } from '@/shared/ui/Page'
import { ProductPicker } from '@/shared/ui/ProductPicker'
import { PERM } from '../perms'
import { DocumentLines, Facts, LineEditor, NumberCell, lineValue, useBranchQuery, useSuppliers } from '../shared'

const LIMIT = 25

export default function StockInsPage() {
  const canCreate = useCan(PERM.stockIn)
  const navigate = useNavigate()
  const { data: company } = useCompany()
  const [q, setQ] = useState('')
  const [sort, setSort] = useState({ key: 'created_at', dir: 'desc' })
  const [page, setPage] = useState(1)
  const search = useDebounced(q)
  const query = { q: search, sort: sortParam(sort), page, limit: LIMIT }
  const list = useBranchQuery(['stock-ins', query], '/inventory/stock-ins', query, { placeholderData: (p) => p })

  const columns = [
    { key: 'number', header: 'Number', sortable: true, mono: true, width: 130 },
    { key: 'created_at', header: 'Received', sortable: true, cell: (s) => formatDateTime(s.created_at, company?.timezone) },
    { key: 'supplier_name', header: 'Supplier', cell: (s) => s.supplier_name || <span className="text-ink-muted">None</span> },
    { key: 'reference', header: 'Reference', mono: true },
    { key: 'lines', header: 'Items', align: 'right', cell: (s) => s.lines.length },
    { key: 'total', header: 'Total', sortable: true, align: 'right', cell: (s) => formatMoney(s.total) },
    { key: 'created_by', header: 'By' },
  ]

  return (
    <>
      <PageHeader
        description="Deliveries received into this branch. Each one adds stock and updates the average cost."
        actions={canCreate && <Button variant="primary" icon={Plus} onClick={() => navigate('/inventory/stock-ins/new')}>New stock in</Button>}
      />
      <Toolbar>
        <SearchInput
          value={q}
          onChange={(v) => {
            setQ(v)
            setPage(1)
          }}
          placeholder="Search number, reference or supplier"
        />
      </Toolbar>
      <DataTable
        columns={columns}
        rows={list.data?.data}
        loading={list.isLoading}
        error={list.error}
        empty={search ? 'No stock ins match this search.' : 'No stock received in this branch yet.'}
        sort={sort}
        onSort={(k) => setSort(nextSort(sort, k))}
        pagination={list.data && { page, limit: LIMIT, total: list.data.total, onPage: setPage }}
        onRowClick={(s) => navigate(`/inventory/stock-ins/${s.id}`)}
      />
    </>
  )
}

let seq = 0

export function NewStockInPage() {
  const [params] = useSearchParams()
  const po = params.get('po')
  const order = useBranchQuery(['purchase-order', po], `/inventory/purchase-orders/${po}`, undefined, { enabled: !!po })
  if (!po) return <StockInForm />
  if (order.error) return <ErrorNote error={order.error} />
  if (!order.data) return null
  return <StockInForm order={order.data} />
}

// StockInForm records a delivery; with an order, it starts from what is still to come on it.
function StockInForm({ order }) {
  const navigate = useNavigate()
  const branchId = useSession((s) => s.branchId)
  const qc = useQueryClient()
  const { data: suppliers } = useSuppliers()
  const [head, setHead] = useState({ supplier_id: order?.supplier_id ?? '', reference: '', note: '' })
  const [lines, setLines] = useState(() =>
    (order?.lines ?? [])
      .filter((l) => l.received < l.qty)
      .map((l) => ({ key: ++seq, product: { id: l.product_id, sku: l.sku, name: l.name, unit: l.unit }, qty: qtyInput(l.qty - l.received), cost: moneyInput(l.unit_cost) })),
  )
  const [touched, setTouched] = useState(false)

  const add = (p) => {
    const existing = lines.find((l) => l.product.id === p.id)
    if (existing) return setLines(lines.map((l) => (l === existing ? { ...l, qty: String((Number(l.qty) || 0) + 1) } : l)))
    setLines([...lines, { key: ++seq, product: p, qty: '1', cost: '' }])
  }
  const parsed = lines.map((l) => ({ qty: parseQty(l.qty), cost: parseMoney(l.cost) }))
  const total = parsed.reduce((n, l) => n + (l.qty > 0 && l.cost >= 0 ? lineValue(l.qty, l.cost) : 0), 0)
  const invalid = parsed.some((l) => !(l.qty > 0) || !(l.cost >= 0))

  const save = useMutation({
    mutationFn: () =>
      api('/inventory/stock-ins', {
        method: 'POST',
        body: { ...head, purchase_order_id: order?.id ?? '', lines: lines.map((l, i) => ({ product_id: l.product.id, qty: parsed[i].qty, unit_cost: parsed[i].cost })) },
      }),
    onSuccess: (s) => {
      qc.invalidateQueries({ queryKey: ['inventory', branchId] })
      navigate(`/inventory/stock-ins/${s.id}`, { replace: true })
    },
  })
  const errors = save.error?.fields ?? {}
  const submit = () => {
    setTouched(true)
    if (!invalid && lines.length) save.mutate()
  }

  return (
    <>
      <PageHeader
        description={
          order
            ? `Receiving against purchase order ${order.number} from ${order.supplier_name}. Change the quantities to what actually arrived.`
            : 'Record a delivery. Stock and average cost update when you save.'
        }
      />
      <div className="flex flex-col gap-4">
        <ErrorNote error={errors.purchase_order_id && { message: errors.purchase_order_id }} />
        <Panel>
          <div className="grid grid-cols-3 gap-4">
            <Select
              disabled={!!order}
              label="Supplier"
              optional
              value={head.supplier_id}
              error={errors.supplier_id}
              onChange={(e) => setHead({ ...head, supplier_id: e.target.value })}
              options={[{ value: '', label: 'No supplier' }, ...(suppliers?.data ?? []).filter((s) => s.active).map((s) => ({ value: s.id, label: s.name }))]}
            />
            <Input label="Reference" optional hint="Delivery receipt or invoice number." value={head.reference} error={errors.reference} onChange={(e) => setHead({ ...head, reference: e.target.value })} />
            <Input label="Note" optional value={head.note} error={errors.note} onChange={(e) => setHead({ ...head, note: e.target.value })} />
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
        {!lines.length && <p className="text-sm text-ink-secondary">Scan or search for the products in the delivery.</p>}
        {touched && invalid && <p className="text-sm text-danger">Enter a quantity above zero and a unit cost for every line.</p>}
        <ErrorNote error={save.error && !Object.keys(errors).length ? save.error : null} />
        <div className="flex items-center justify-end gap-4 border-t border-border pt-4">
          <span className="tabular text-sm text-ink-secondary">
            Total <span className="ml-2 text-[15px] font-semibold text-ink">{formatMoney(total)}</span>
          </span>
          <Button onClick={() => navigate(order ? `/inventory/purchase-orders/${order.id}` : '/inventory/stock-ins')}>Cancel</Button>
          <Button variant="primary" disabled={!lines.length} loading={save.isPending} onClick={submit}>Save stock in</Button>
        </div>
      </div>
    </>
  )
}

export function StockInPage() {
  const { id } = useParams()
  const { data: company } = useCompany()
  const doc = useBranchQuery(['stock-in', id], `/inventory/stock-ins/${id}`)
  const pdf = useMutation({ mutationFn: () => download(`/inventory/stock-ins/${id}/pdf`) })
  const s = doc.data
  if (doc.error) return <ErrorNote error={doc.error} />
  if (!s) return null
  return (
    <>
      <PageHeader
        description={<span className="font-mono text-[13px]">{s.number}</span>}
        actions={<Button icon={FileDown} loading={pdf.isPending} onClick={() => pdf.mutate()}>Download PDF</Button>}
      />
      <div className="flex flex-col gap-4">
        <ErrorNote error={pdf.error} />
        <Panel>
          <Facts
            items={[
              ['Supplier', s.supplier_name],
              ['Reference', s.reference],
              s.purchase_order_id && [
                'Purchase order',
                <Link to={`/inventory/purchase-orders/${s.purchase_order_id}`} className="font-mono text-[13px] text-accent hover:underline">
                  {s.purchase_order_no}
                </Link>,
              ],
              ['Received', formatDateTime(s.created_at, company?.timezone)],
              ['Received by', s.created_by],
              s.note && ['Note', s.note],
            ]}
          />
        </Panel>
        <DocumentLines lines={s.lines} valueOf={(l) => lineValue(l.qty, l.unit_cost)} />
        <p className="tabular text-right text-sm text-ink-secondary">
          Total <span className="ml-2 text-[15px] font-semibold text-ink">{formatMoney(s.total)}</span>
        </p>
      </div>
    </>
  )
}
