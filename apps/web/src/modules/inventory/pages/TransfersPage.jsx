import { useState } from 'react'
import { useMutation, useQueryClient } from '@tanstack/react-query'
import { useNavigate, useParams } from 'react-router'
import { Ban, FileDown, PackageCheck, Pencil, Plus, Send } from 'lucide-react'
import { api, download } from '@/shared/api/client'
import { useBranches } from '@/app/queries'
import { useCan, useSession } from '@/shared/auth/session'
import { formatDateTime, formatMoney, formatQty, parseQty, qtyInput, useCompany } from '@/shared/lib/format'
import { useDebounced } from '@/shared/lib/forms'
import { StatusBadge } from '@/shared/ui/Badge'
import { Button } from '@/shared/ui/Button'
import { DataTable, nextSort, sortParam } from '@/shared/ui/DataTable'
import { Input, Select, Textarea } from '@/shared/ui/form'
import { Modal } from '@/shared/ui/Overlay'
import { ErrorNote, FilterSelect, PageHeader, Panel, SearchInput, Toolbar } from '@/shared/ui/Page'
import { ProductPicker } from '@/shared/ui/ProductPicker'
import { PERM } from '../perms'
import { Facts, LineEditor, NumberCell, lineValue, useBranchQuery } from '../shared'

const LIMIT = 25

function useBranchNames() {
  const { data } = useBranches()
  const byId = Object.fromEntries((data?.data ?? []).map((b) => [b.id, b]))
  return { branches: data?.data ?? [], label: (id) => (byId[id] ? `${byId[id].name} (${byId[id].code})` : ''), code: (id) => byId[id]?.code ?? '' }
}

export default function TransfersPage() {
  const canCreate = useCan(PERM.transfers)
  const navigate = useNavigate()
  const branchId = useSession((s) => s.branchId)
  const { data: company } = useCompany()
  const { code } = useBranchNames()
  const [q, setQ] = useState('')
  const [direction, setDirection] = useState('')
  const [status, setStatus] = useState('')
  const [sort, setSort] = useState({ key: 'created_at', dir: 'desc' })
  const [page, setPage] = useState(1)
  const search = useDebounced(q)
  const query = { q: search, direction, status, sort: sortParam(sort), page, limit: LIMIT }
  const list = useBranchQuery(['transfers', query], '/inventory/transfers', query, { placeholderData: (p) => p })
  const filter = (set) => (v) => {
    set(v)
    setPage(1)
  }

  const columns = [
    { key: 'number', header: 'Number', sortable: true, mono: true, width: 130 },
    { key: 'created_at', header: 'Created', sortable: true, cell: (t) => formatDateTime(t.created_at, company?.timezone) },
    { key: 'direction', header: 'Direction', cell: (t) => (t.from_branch_id === branchId ? 'Outgoing' : 'Incoming') },
    { key: 'route', header: 'From / to', cell: (t) => `${code(t.from_branch_id)} to ${code(t.to_branch_id)}` },
    { key: 'lines', header: 'Items', align: 'right', cell: (t) => t.lines.length },
    { key: 'value', header: 'Value', sortable: true, align: 'right', cell: (t) => (t.status === 'draft' ? '' : formatMoney(t.value)) },
    { key: 'discrepancies', header: 'Differences', align: 'right', cell: (t) => (t.status === 'received' && t.discrepancies ? <span className="text-danger">{t.discrepancies}</span> : '') },
    { key: 'status', header: 'Status', cell: (t) => <StatusBadge status={t.status} /> },
  ]

  return (
    <>
      <PageHeader
        description="Stock sent between branches. Stock leaves this branch when a transfer is dispatched and arrives when the other branch receives it."
        actions={canCreate && <Button variant="primary" icon={Plus} onClick={() => navigate('/inventory/transfers/new')}>New transfer</Button>}
      />
      <Toolbar>
        <SearchInput value={q} onChange={filter(setQ)} placeholder="Search number or note" />
        <FilterSelect
          label="Direction"
          value={direction}
          onChange={filter(setDirection)}
          options={[
            { value: '', label: 'All' },
            { value: 'out', label: 'Outgoing' },
            { value: 'in', label: 'Incoming' },
          ]}
        />
        <FilterSelect
          label="Status"
          value={status}
          onChange={filter(setStatus)}
          options={[
            { value: '', label: 'All' },
            { value: 'draft', label: 'Draft' },
            { value: 'dispatched', label: 'In transit' },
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
        empty={search || direction || status ? 'No transfers match these filters.' : 'No transfers to or from this branch yet.'}
        sort={sort}
        onSort={(k) => setSort(nextSort(sort, k))}
        pagination={list.data && { page, limit: LIMIT, total: list.data.total, onPage: setPage }}
        onRowClick={(t) => navigate(`/inventory/transfers/${t.id}`)}
      />
    </>
  )
}

let seq = 0

export function NewTransferPage() {
  return <TransferForm />
}

export function EditTransferPage() {
  const { id } = useParams()
  const doc = useBranchQuery(['transfer', id], `/inventory/transfers/${id}`)
  if (doc.error) return <ErrorNote error={doc.error} />
  if (!doc.data) return null
  return <TransferForm transfer={doc.data} />
}

function TransferForm({ transfer }) {
  const navigate = useNavigate()
  const branchId = useSession((s) => s.branchId)
  const qc = useQueryClient()
  const { branches } = useBranchNames()
  const [head, setHead] = useState({ to_branch_id: transfer?.to_branch_id ?? '', note: transfer?.note ?? '' })
  const [lines, setLines] = useState(() =>
    (transfer?.lines ?? []).map((l) => ({ key: ++seq, product: { id: l.product_id, sku: l.sku, name: l.name, unit: l.unit }, qty: qtyInput(l.qty) })),
  )
  const [touched, setTouched] = useState(false)

  const add = (p) => {
    const existing = lines.find((l) => l.product.id === p.id)
    if (existing) return setLines(lines.map((l) => (l === existing ? { ...l, qty: String((Number(l.qty) || 0) + 1) } : l)))
    setLines([...lines, { key: ++seq, product: p, qty: '1' }])
  }
  const qtys = lines.map((l) => parseQty(l.qty))
  const invalid = qtys.some((q) => !(q > 0))

  const save = useMutation({
    mutationFn: () =>
      api(transfer ? `/inventory/transfers/${transfer.id}` : '/inventory/transfers', {
        method: transfer ? 'PUT' : 'POST',
        body: { ...head, lines: lines.map((l, i) => ({ product_id: l.product.id, qty: qtys[i] })) },
      }),
    onSuccess: (t) => {
      qc.invalidateQueries({ queryKey: ['inventory', branchId] })
      navigate(`/inventory/transfers/${t.id}`, { replace: true })
    },
  })
  const errors = save.error?.fields ?? {}
  const submit = () => {
    setTouched(true)
    if (!invalid && lines.length) save.mutate()
  }
  const destinations = branches.filter((b) => b.id !== branchId && b.status === 'active')

  return (
    <>
      <PageHeader description={transfer ? <span className="font-mono text-[13px]">{transfer.number}</span> : 'Prepare the products to send. Stock does not move until you dispatch the transfer.'} />
      <div className="flex flex-col gap-4">
        <Panel>
          <div className="grid grid-cols-3 gap-4">
            <Select
              label="Send to"
              value={head.to_branch_id}
              error={errors.to_branch_id}
              onChange={(e) => setHead({ ...head, to_branch_id: e.target.value })}
              options={[{ value: '', label: 'Choose a branch' }, ...destinations.map((b) => ({ value: b.id, label: `${b.name} (${b.code})` }))]}
            />
            <Input className="col-span-2" label="Note" optional value={head.note} error={errors.note} onChange={(e) => setHead({ ...head, note: e.target.value })} />
          </div>
          {!destinations.length && <p className="mt-2 text-xs text-ink-muted">You don't have access to another active branch to send to.</p>}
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
            { key: 'qty', header: 'Qty to send', align: 'right', width: 140, cell: (l, set) => <NumberCell label={`Quantity of ${l.product.name}`} value={l.qty} invalid={touched && !(parseQty(l.qty) > 0)} onChange={(qty) => set({ qty })} /> },
          ]}
        />
        {!lines.length && <p className="text-sm text-ink-secondary">Scan or search for the products to send.</p>}
        {touched && invalid && <p className="text-sm text-danger">Enter a quantity above zero for every line.</p>}
        <ErrorNote error={save.error && !Object.keys(errors).length ? save.error : null} />
        <div className="flex items-center justify-end gap-2 border-t border-border pt-4">
          <Button onClick={() => navigate(transfer ? `/inventory/transfers/${transfer.id}` : '/inventory/transfers')}>Cancel</Button>
          <Button variant="primary" disabled={!lines.length} loading={save.isPending} onClick={submit}>Save draft</Button>
        </div>
      </div>
    </>
  )
}

export function TransferPage() {
  const { id } = useParams()
  const navigate = useNavigate()
  const branchId = useSession((s) => s.branchId)
  const canManage = useCan(PERM.transfers)
  const qc = useQueryClient()
  const { data: company } = useCompany()
  const tz = company?.timezone
  const { label } = useBranchNames()
  const [confirm, setConfirm] = useState(null) // 'dispatch' | 'cancel'
  const [receiving, setReceiving] = useState(false)
  const doc = useBranchQuery(['transfer', id], `/inventory/transfers/${id}`)
  const pdf = useMutation({ mutationFn: () => download(`/inventory/transfers/${id}/pdf`) })
  const t = doc.data
  if (doc.error) return <ErrorNote error={doc.error} />
  if (!t) return null
  const outgoing = t.from_branch_id === branchId
  const canEdit = canManage && outgoing && t.status === 'draft'
  const canReceive = canManage && !outgoing && t.status === 'dispatched'
  const refresh = () => qc.invalidateQueries({ queryKey: ['inventory', branchId] })

  return (
    <>
      <PageHeader
        description={
          <span className="flex items-center gap-2">
            <span className="font-mono text-[13px]">{t.number}</span> <StatusBadge status={t.status} />
          </span>
        }
        actions={
          !receiving && (
            <div className="flex gap-2">
              <Button icon={FileDown} loading={pdf.isPending} onClick={() => pdf.mutate()}>Download slip</Button>
              {canEdit && (
                <>
                  <Button variant="danger-ghost" icon={Ban} onClick={() => setConfirm('cancel')}>Cancel transfer</Button>
                  <Button icon={Pencil} onClick={() => navigate(`/inventory/transfers/${t.id}/edit`)}>Edit</Button>
                  <Button variant="primary" icon={Send} onClick={() => setConfirm('dispatch')}>Dispatch</Button>
                </>
              )}
              {canReceive && <Button variant="primary" icon={PackageCheck} onClick={() => setReceiving(true)}>Receive</Button>}
            </div>
          )
        }
      />
      <div className="flex flex-col gap-4">
        <ErrorNote error={pdf.error} />
        {t.status === 'draft' && outgoing && <p className="text-sm text-ink-secondary">Draft. Stock has not left this branch. Print the slip to pick the items, then dispatch when they leave.</p>}
        {t.status === 'dispatched' && outgoing && <p className="text-sm text-warning">In transit. Waiting for {label(t.to_branch_id)} to receive it.</p>}
        {t.status === 'dispatched' && !outgoing && !receiving && <p className="text-sm text-warning">On the way from {label(t.from_branch_id)}. Receive it when it arrives and count what came.</p>}
        <Panel>
          <Facts
            items={[
              ['From', label(t.from_branch_id)],
              ['To', label(t.to_branch_id)],
              ['Created', `${formatDateTime(t.created_at, tz)} by ${t.created_by}`],
              t.dispatched_at && ['Dispatched', `${formatDateTime(t.dispatched_at, tz)} by ${t.dispatched_by}`],
              t.received_at && ['Received', `${formatDateTime(t.received_at, tz)} by ${t.received_by}`],
              t.cancelled_at && ['Cancelled', `${formatDateTime(t.cancelled_at, tz)} by ${t.cancelled_by}`],
              t.status !== 'draft' && t.status !== 'cancelled' && ['Value sent', formatMoney(t.value)],
              t.status === 'received' && t.discrepancies > 0 && ['Difference', `${t.discrepancies} ${t.discrepancies === 1 ? 'line' : 'lines'}, ${t.shortage >= 0 ? 'short' : 'over'} by ${formatMoney(Math.abs(t.shortage))}`],
              t.note && ['Note', t.note],
              t.receive_note && ['Receiving note', t.receive_note],
            ]}
          />
        </Panel>
        {receiving ? (
          <ReceiveForm
            transfer={t}
            onCancel={() => setReceiving(false)}
            onDone={() => {
              setReceiving(false)
              refresh()
            }}
          />
        ) : (
          <TransferLines transfer={t} />
        )}
      </div>
      {confirm && <ConfirmModal transfer={t} action={confirm} destination={label(t.to_branch_id)} onClose={() => setConfirm(null)} onDone={refresh} />}
    </>
  )
}

function TransferLines({ transfer: t }) {
  const received = t.status === 'received'
  const costed = t.status !== 'draft' && t.status !== 'cancelled'
  return (
    <div className="rounded-md border border-border bg-surface">
      <table className="w-full text-sm">
        <thead>
          <tr className="bg-surface-muted text-left text-[11px] font-semibold tracking-[0.04em] text-ink-secondary uppercase">
            <th className="h-9 w-10 px-3">#</th>
            <th className="w-36 px-3">SKU</th>
            <th className="px-3">Product</th>
            <th className="w-20 px-3">Unit</th>
            <th className="w-28 px-3 text-right">Sent</th>
            {received && <th className="w-28 px-3 text-right">Received</th>}
            {costed && <th className="w-32 px-3 text-right">Unit cost</th>}
            {costed && <th className="w-36 px-3 text-right">Value sent</th>}
          </tr>
        </thead>
        <tbody>
          {t.lines.map((l, i) => {
            const diff = received && l.received !== l.qty
            return (
              <tr key={i} className="h-10 border-t border-border">
                <td className="tabular px-3 text-ink-muted">{i + 1}</td>
                <td className="px-3 font-mono text-[13px]">{l.sku}</td>
                <td className="px-3">{l.name}</td>
                <td className="px-3">{l.unit}</td>
                <td className="tabular px-3 text-right">{formatQty(l.qty)}</td>
                {received && <td className={`tabular px-3 text-right ${diff ? 'font-medium text-danger' : ''}`}>{formatQty(l.received)}</td>}
                {costed && <td className="tabular px-3 text-right">{formatMoney(l.unit_cost)}</td>}
                {costed && <td className="tabular px-3 text-right">{formatMoney(lineValue(l.qty, l.unit_cost))}</td>}
              </tr>
            )
          })}
        </tbody>
      </table>
    </div>
  )
}

function ReceiveForm({ transfer: t, onCancel, onDone }) {
  const [got, setGot] = useState(() => t.lines.map((l) => qtyInput(l.qty)))
  const [note, setNote] = useState('')
  const parsed = got.map(parseQty)
  const invalid = parsed.some((q) => !(q >= 0))
  const differs = parsed.filter((q, i) => q !== t.lines[i].qty).length
  const receive = useMutation({
    mutationFn: () => api(`/inventory/transfers/${t.id}/receive`, { method: 'POST', body: { note, lines: parsed.map((received) => ({ received })) } }),
    onSuccess: onDone,
  })
  const errors = receive.error?.fields ?? {}
  return (
    <>
      <div className="rounded-md border border-border bg-surface">
        <table className="w-full text-sm">
          <thead>
            <tr className="bg-surface-muted text-left text-[11px] font-semibold tracking-[0.04em] text-ink-secondary uppercase">
              <th className="h-9 w-10 px-3">#</th>
              <th className="w-36 px-3">SKU</th>
              <th className="px-3">Product</th>
              <th className="w-28 px-3 text-right">Sent</th>
              <th className="w-36 px-3 text-right">Received</th>
              <th className="w-28 px-3 text-right">Difference</th>
            </tr>
          </thead>
          <tbody>
            {t.lines.map((l, i) => {
              const d = parsed[i] >= 0 ? parsed[i] - l.qty : null
              const err = errors[`lines[${i}].received`]
              return (
                <tr key={i} className="border-t border-border align-top">
                  <td className="tabular px-3 py-2.5 text-ink-muted">{i + 1}</td>
                  <td className="px-3 py-2.5 font-mono text-[13px]">{l.sku}</td>
                  <td className="px-3 py-2.5">
                    {l.name} <span className="text-ink-muted">({l.unit})</span>
                    {err && <p className="mt-1 text-xs text-danger">{err}</p>}
                  </td>
                  <td className="tabular px-3 py-2.5 text-right">{formatQty(l.qty)}</td>
                  <td className="px-3 py-1.5">
                    <NumberCell label={`Quantity of ${l.name} received`} value={got[i]} invalid={!(parsed[i] >= 0) || !!err} onChange={(v) => setGot(got.map((x, j) => (j === i ? v : x)))} />
                  </td>
                  <td className={`tabular px-3 py-2.5 text-right ${d ? 'font-medium text-danger' : 'text-ink-muted'}`}>{d == null ? '–' : d > 0 ? `+${formatQty(d)}` : formatQty(d)}</td>
                </tr>
              )
            })}
          </tbody>
        </table>
      </div>
      <Textarea
        label="Receiving note"
        optional={!differs}
        hint={differs ? 'Required: explain why what arrived differs from what was sent.' : 'Anything worth recording about the delivery.'}
        value={note}
        error={errors.note}
        onChange={(e) => setNote(e.target.value)}
      />
      {invalid && <p className="text-sm text-danger">Enter the quantity received for every line. Enter 0 for items that did not arrive.</p>}
      <ErrorNote error={receive.error && !Object.keys(errors).length ? receive.error : null} />
      <div className="flex items-center justify-end gap-4 border-t border-border pt-4">
        {differs > 0 && <span className="text-sm text-danger">{differs} {differs === 1 ? 'line differs' : 'lines differ'} from what was sent</span>}
        <Button onClick={onCancel}>Back</Button>
        <Button variant="primary" disabled={invalid} loading={receive.isPending} onClick={() => receive.mutate()}>Confirm receipt</Button>
      </div>
    </>
  )
}

function ConfirmModal({ transfer: t, action, destination, onClose, onDone }) {
  const m = useMutation({
    mutationFn: () => api(`/inventory/transfers/${t.id}/${action}`, { method: 'POST' }),
    onSuccess: () => {
      onDone()
      onClose()
    },
  })
  const n = t.lines.length
  const dispatch = action === 'dispatch'
  return (
    <Modal
      open
      title={dispatch ? `Dispatch ${t.number} to ${destination}?` : `Cancel transfer ${t.number}?`}
      onClose={onClose}
      footer={
        <>
          <Button onClick={onClose}>Back</Button>
          <Button variant={dispatch ? 'primary' : 'danger'} loading={m.isPending} onClick={() => m.mutate()}>
            {dispatch ? 'Dispatch transfer' : 'Cancel transfer'}
          </Button>
        </>
      }
    >
      <div className="flex flex-col gap-3 text-sm">
        <p>
          {dispatch
            ? `Stock for ${n} ${n === 1 ? 'product' : 'products'} leaves this branch now and shows as in transit until ${destination} receives it. The transfer can't be changed after this.`
            : 'The draft is kept for the record but can no longer be dispatched. Stock does not change.'}
        </p>
        <ErrorNote error={m.error} />
      </div>
    </Modal>
  )
}
