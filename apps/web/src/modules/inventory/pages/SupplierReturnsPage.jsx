import { useState } from 'react'
import { useMutation, useQueryClient } from '@tanstack/react-query'
import { useNavigate, useParams } from 'react-router'
import { FileDown, Plus } from 'lucide-react'
import { api, download } from '@/shared/api/client'
import { useCan, useSession } from '@/shared/auth/session'
import { formatDateTime, formatMoney, parseQty, useCompany } from '@/shared/lib/format'
import { useDebounced } from '@/shared/lib/forms'
import { Button } from '@/shared/ui/Button'
import { DataTable, nextSort, sortParam } from '@/shared/ui/DataTable'
import { Input, Select } from '@/shared/ui/form'
import { ErrorNote, PageHeader, Panel, SearchInput, Toolbar } from '@/shared/ui/Page'
import { ProductPicker } from '@/shared/ui/ProductPicker'
import { PERM } from '../perms'
import { DocumentLines, Facts, LineEditor, NumberCell, lineValue, useBranchQuery, useSuppliers } from '../shared'

const LIMIT = 25

export default function SupplierReturnsPage() {
  const canCreate = useCan(PERM.stockIn)
  const navigate = useNavigate()
  const { data: company } = useCompany()
  const [q, setQ] = useState('')
  const [sort, setSort] = useState({ key: 'created_at', dir: 'desc' })
  const [page, setPage] = useState(1)
  const search = useDebounced(q)
  const query = { q: search, sort: sortParam(sort), page, limit: LIMIT }
  const list = useBranchQuery(['supplier-returns', query], '/inventory/supplier-returns', query, { placeholderData: (p) => p })

  const columns = [
    { key: 'number', header: 'Number', sortable: true, mono: true, width: 130 },
    { key: 'created_at', header: 'Returned', sortable: true, cell: (r) => formatDateTime(r.created_at, company?.timezone) },
    { key: 'supplier_name', header: 'Supplier' },
    { key: 'reference', header: 'Reference', mono: true },
    { key: 'lines', header: 'Items', align: 'right', cell: (r) => r.lines.length },
    { key: 'total', header: 'Value', sortable: true, align: 'right', cell: (r) => formatMoney(r.total) },
    { key: 'created_by', header: 'By' },
  ]

  return (
    <>
      <PageHeader
        description="Stock sent back to suppliers, for example damaged or wrong items. Each one takes stock out at its average cost."
        actions={canCreate && <Button variant="primary" icon={Plus} onClick={() => navigate('/inventory/supplier-returns/new')}>New supplier return</Button>}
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
        empty={search ? 'No supplier returns match this search.' : 'No stock returned to suppliers from this branch yet.'}
        sort={sort}
        onSort={(k) => setSort(nextSort(sort, k))}
        pagination={list.data && { page, limit: LIMIT, total: list.data.total, onPage: setPage }}
        onRowClick={(r) => navigate(`/inventory/supplier-returns/${r.id}`)}
      />
    </>
  )
}

let seq = 0

export function NewSupplierReturnPage() {
  const navigate = useNavigate()
  const branchId = useSession((s) => s.branchId)
  const qc = useQueryClient()
  const { data: suppliers } = useSuppliers()
  const [head, setHead] = useState({ supplier_id: '', reference: '', note: '' })
  const [lines, setLines] = useState([])
  const [touched, setTouched] = useState(false)

  const add = (p) => {
    const existing = lines.find((l) => l.product.id === p.id)
    if (existing) return setLines(lines.map((l) => (l === existing ? { ...l, qty: String((Number(l.qty) || 0) + 1) } : l)))
    setLines([...lines, { key: ++seq, product: p, qty: '1' }])
  }
  const qtys = lines.map((l) => parseQty(l.qty))
  const invalid = !head.supplier_id || qtys.some((q) => !(q > 0))

  const save = useMutation({
    mutationFn: () => api('/inventory/supplier-returns', { method: 'POST', body: { ...head, lines: lines.map((l, i) => ({ product_id: l.product.id, qty: qtys[i] })) } }),
    onSuccess: (r) => {
      qc.invalidateQueries({ queryKey: ['inventory', branchId] })
      navigate(`/inventory/supplier-returns/${r.id}`, { replace: true })
    },
  })
  const errors = save.error?.fields ?? {}
  const submit = () => {
    setTouched(true)
    if (!invalid && lines.length) save.mutate()
  }

  return (
    <>
      <PageHeader description="Stock leaves this branch when you save. You can only return what is on hand." />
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
            <Input label="Reference" optional hint="The supplier's return slip or credit memo number." value={head.reference} error={errors.reference} onChange={(e) => setHead({ ...head, reference: e.target.value })} />
            <Input label="Reason" optional hint="For example damaged in delivery or wrong item." value={head.note} error={errors.note} onChange={(e) => setHead({ ...head, note: e.target.value })} />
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
          ]}
        />
        {!lines.length && <p className="text-sm text-ink-secondary">Scan or search for the products going back to the supplier.</p>}
        {touched && qtys.some((q) => !(q > 0)) && <p className="text-sm text-danger">Enter a quantity above zero for every line.</p>}
        <ErrorNote error={save.error && !Object.keys(errors).length ? save.error : null} />
        <div className="flex items-center justify-end gap-2 border-t border-border pt-4">
          <Button onClick={() => navigate('/inventory/supplier-returns')}>Cancel</Button>
          <Button variant="primary" disabled={!lines.length} loading={save.isPending} onClick={submit}>Save supplier return</Button>
        </div>
      </div>
    </>
  )
}

export function SupplierReturnPage() {
  const { id } = useParams()
  const { data: company } = useCompany()
  const doc = useBranchQuery(['supplier-return', id], `/inventory/supplier-returns/${id}`)
  const pdf = useMutation({ mutationFn: () => download(`/inventory/supplier-returns/${id}/pdf`) })
  const r = doc.data
  if (doc.error) return <ErrorNote error={doc.error} />
  if (!r) return null
  return (
    <>
      <PageHeader
        description={<span className="font-mono text-[13px]">{r.number}</span>}
        actions={<Button icon={FileDown} loading={pdf.isPending} onClick={() => pdf.mutate()}>Download PDF</Button>}
      />
      <div className="flex flex-col gap-4">
        <ErrorNote error={pdf.error} />
        <Panel>
          <Facts
            items={[
              ['Supplier', r.supplier_name],
              ['Reference', r.reference],
              ['Returned', formatDateTime(r.created_at, company?.timezone)],
              ['Returned by', r.created_by],
              r.note && ['Reason', r.note],
            ]}
          />
        </Panel>
        <DocumentLines lines={r.lines} totalLabel="Value" valueOf={(l) => lineValue(l.qty, l.unit_cost)} />
        <p className="tabular text-right text-sm text-ink-secondary">
          Value at average cost <span className="ml-2 text-[15px] font-semibold text-ink">{formatMoney(r.total)}</span>
        </p>
      </div>
    </>
  )
}
