import { useState } from 'react'
import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query'
import { useNavigate, useParams } from 'react-router'
import { Check, FileDown, Plus, X } from 'lucide-react'
import { api, download } from '@/shared/api/client'
import { useCan, useSession } from '@/shared/auth/session'
import { formatDateTime, formatMoney, parseQty, useCompany } from '@/shared/lib/format'
import { useDebounced } from '@/shared/lib/forms'
import { StatusBadge } from '@/shared/ui/Badge'
import { Button } from '@/shared/ui/Button'
import { DataTable, nextSort, sortParam } from '@/shared/ui/DataTable'
import { Input, Select, Textarea } from '@/shared/ui/form'
import { Modal } from '@/shared/ui/Overlay'
import { ErrorNote, FilterSelect, PageHeader, Panel, SearchInput, Toolbar } from '@/shared/ui/Page'
import { ProductPicker } from '@/shared/ui/ProductPicker'
import { PERM } from '../perms'
import { DocumentLines, Facts, LineEditor, NumberCell, REASONS, lineValue, reasonLabel, signedQty, useBranchQuery } from '../shared'

const LIMIT = 25

export default function AdjustmentsPage() {
  const canCreate = useCan(PERM.adjust)
  const canApprove = useCan(PERM.approve)
  const navigate = useNavigate()
  const { data: company } = useCompany()
  const [q, setQ] = useState('')
  const [status, setStatus] = useState(canApprove ? 'pending' : '')
  const [sort, setSort] = useState({ key: 'created_at', dir: 'desc' })
  const [page, setPage] = useState(1)
  const search = useDebounced(q)
  const query = { q: search, status, sort: sortParam(sort), page, limit: LIMIT }
  const list = useBranchQuery(['adjustments', query], '/inventory/adjustments', query, { placeholderData: (p) => p })

  const columns = [
    { key: 'number', header: 'Number', sortable: true, mono: true, width: 130 },
    { key: 'created_at', header: 'Date', sortable: true, cell: (a) => formatDateTime(a.created_at, company?.timezone) },
    { key: 'reason', header: 'Reason', cell: (a) => reasonLabel[a.reason] ?? a.reason },
    { key: 'lines', header: 'Items', align: 'right', cell: (a) => a.lines.length },
    { key: 'value', header: 'Value', sortable: true, align: 'right', cell: (a) => formatMoney(a.value) },
    { key: 'created_by', header: 'By' },
    { key: 'status', header: 'Status', cell: (a) => <StatusBadge status={a.status} /> },
  ]

  return (
    <>
      <PageHeader
        description="Stock written off or found outside a count. Adjustments above the approval limit wait for a manager."
        actions={canCreate && <Button variant="primary" icon={Plus} onClick={() => navigate('/inventory/adjustments/new')}>New adjustment</Button>}
      />
      <Toolbar>
        <SearchInput
          value={q}
          onChange={(v) => {
            setQ(v)
            setPage(1)
          }}
          placeholder="Search number, note or person"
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
            { value: 'pending', label: 'Pending approval' },
            { value: 'posted', label: 'Posted' },
            { value: 'rejected', label: 'Rejected' },
          ]}
        />
      </Toolbar>
      <DataTable
        columns={columns}
        rows={list.data?.data}
        loading={list.isLoading}
        error={list.error}
        empty={status === 'pending' ? 'No adjustments are waiting for approval.' : 'No adjustments match these filters.'}
        sort={sort}
        onSort={(k) => setSort(nextSort(sort, k))}
        pagination={list.data && { page, limit: LIMIT, total: list.data.total, onPage: setPage }}
        onRowClick={(a) => navigate(`/inventory/adjustments/${a.id}`)}
      />
    </>
  )
}

let seq = 0
const DIRECTIONS = [
  { value: '-1', label: 'Remove' },
  { value: '1', label: 'Add' },
]

export function NewAdjustmentPage() {
  const navigate = useNavigate()
  const branchId = useSession((s) => s.branchId)
  const qc = useQueryClient()
  const settings = useQuery({ queryKey: ['inventory', 'settings'], queryFn: () => api('/inventory/settings') })
  const [head, setHead] = useState({ reason: 'damaged', note: '' })
  const [lines, setLines] = useState([])
  const [touched, setTouched] = useState(false)
  const sign = String(REASONS.find((r) => r.value === head.reason)?.sign ?? -1)

  const add = (p) => !lines.some((l) => l.product.id === p.id) && setLines([...lines, { key: ++seq, product: p, dir: sign, qty: '1' }])
  const qtys = lines.map((l) => parseQty(l.qty))
  const invalid = qtys.some((q) => !(q > 0))

  const save = useMutation({
    mutationFn: () =>
      api('/inventory/adjustments', {
        method: 'POST',
        body: { ...head, lines: lines.map((l, i) => ({ product_id: l.product.id, qty: Number(l.dir) * qtys[i] })) },
      }),
    onSuccess: (a) => {
      qc.invalidateQueries({ queryKey: ['inventory', branchId] })
      navigate(`/inventory/adjustments/${a.id}`, { replace: true })
    },
  })
  const errors = save.error?.fields ?? {}
  const threshold = settings.data?.adjustment_approval_threshold

  return (
    <>
      <PageHeader description="Remove damaged, expired or lost stock, or add stock that was found." />
      <div className="flex flex-col gap-4">
        <Panel>
          <div className="grid grid-cols-[240px_1fr] gap-4">
            <Select
              label="Reason"
              value={head.reason}
              error={errors.reason}
              options={REASONS}
              onChange={(e) => {
                const next = String(REASONS.find((r) => r.value === e.target.value).sign)
                setHead({ ...head, reason: e.target.value })
                setLines(lines.map((l) => ({ ...l, dir: next }))) // reason sets the usual direction; lines can still be changed
              }}
            />
            <Input label="Note" optional placeholder="e.g. Crushed boxes from delivery DR-1002" value={head.note} error={errors.note} onChange={(e) => setHead({ ...head, note: e.target.value })} />
          </div>
          {threshold != null && (
            <p className="mt-4 text-xs text-ink-muted">
              {threshold === 0
                ? 'Every adjustment needs approval before stock changes.'
                : `Adjustments worth more than ${formatMoney(threshold)} at average cost need approval before stock changes.`}
            </p>
          )}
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
            {
              key: 'dir',
              header: 'Change',
              width: 130,
              cell: (l, set) => (
                <select aria-label={`Direction for ${l.product.name}`} value={l.dir} onChange={(e) => set({ dir: e.target.value })} className="h-8 w-full rounded-sm border border-border-strong bg-surface px-2 text-sm">
                  {DIRECTIONS.map((d) => (
                    <option key={d.value} value={d.value}>{d.label}</option>
                  ))}
                </select>
              ),
            },
            { key: 'qty', header: 'Qty', align: 'right', width: 120, cell: (l, set) => <NumberCell label={`Quantity of ${l.product.name}`} value={l.qty} invalid={touched && !(parseQty(l.qty) > 0)} onChange={(qty) => set({ qty })} /> },
          ]}
        />
        {!lines.length && <p className="text-sm text-ink-secondary">Scan or search for the products to adjust.</p>}
        {touched && invalid && <p className="text-sm text-danger">Enter a quantity above zero for every line.</p>}
        <ErrorNote error={save.error && !Object.keys(errors).length ? save.error : null} />
        <div className="flex justify-end gap-2 border-t border-border pt-4">
          <Button onClick={() => navigate('/inventory/adjustments')}>Cancel</Button>
          <Button
            variant="primary"
            disabled={!lines.length}
            loading={save.isPending}
            onClick={() => {
              setTouched(true)
              if (!invalid) save.mutate()
            }}
          >
            Save adjustment
          </Button>
        </div>
      </div>
    </>
  )
}

export function AdjustmentPage() {
  const { id } = useParams()
  const branchId = useSession((s) => s.branchId)
  const userId = useSession((s) => s.principal?.user_id)
  const canApprove = useCan(PERM.approve)
  const qc = useQueryClient()
  const { data: company } = useCompany()
  const tz = company?.timezone
  const [rejecting, setRejecting] = useState(false)
  const doc = useBranchQuery(['adjustment', id], `/inventory/adjustments/${id}`)
  const pdf = useMutation({ mutationFn: () => download(`/inventory/adjustments/${id}/pdf`) })
  const approve = useMutation({
    mutationFn: () => api(`/inventory/adjustments/${id}/approve`, { method: 'POST' }),
    onSuccess: () => qc.invalidateQueries({ queryKey: ['inventory', branchId] }),
  })
  const a = doc.data
  if (doc.error) return <ErrorNote error={doc.error} />
  if (!a) return null
  const decide = a.status === 'pending' && canApprove && a.created_by_id !== userId

  return (
    <>
      <PageHeader
        description={
          <span className="flex items-center gap-2">
            <span className="font-mono text-[13px]">{a.number}</span> <StatusBadge status={a.status} />
          </span>
        }
        actions={
          <div className="flex gap-2">
            <Button icon={FileDown} loading={pdf.isPending} onClick={() => pdf.mutate()}>Download PDF</Button>
            {decide && (
              <>
                <Button variant="danger-ghost" icon={X} onClick={() => setRejecting(true)}>Reject</Button>
                <Button variant="primary" icon={Check} loading={approve.isPending} onClick={() => approve.mutate()}>Approve and post</Button>
              </>
            )}
          </div>
        }
      />
      <div className="flex flex-col gap-4">
        <ErrorNote error={pdf.error ?? approve.error} />
        {a.status === 'pending' && !decide && (
          <p className="text-sm text-warning">Waiting for approval by a manager. Stock has not changed yet.</p>
        )}
        <Panel>
          <Facts
            items={[
              ['Reason', reasonLabel[a.reason] ?? a.reason],
              ['Created', formatDateTime(a.created_at, tz)],
              ['Created by', a.created_by],
              ['Value', formatMoney(a.value)],
              a.note && ['Note', a.note],
              a.decided_at && [a.status === 'rejected' ? 'Rejected' : 'Posted', `${formatDateTime(a.decided_at, tz)} by ${a.decided_by}`],
              a.reject_reason && ['Reject reason', a.reject_reason],
            ]}
          />
        </Panel>
        <DocumentLines lines={a.lines} qty={signedQty} totalLabel="Value" valueOf={(l) => lineValue(l.qty, l.unit_cost)} />
        {a.status === 'pending' && <p className="text-xs text-ink-muted">Costs are estimates at today's average cost; they are fixed when the adjustment is posted.</p>}
      </div>
      {rejecting && <RejectModal adjustment={a} onClose={() => setRejecting(false)} onDone={() => qc.invalidateQueries({ queryKey: ['inventory', branchId] })} />}
    </>
  )
}

function RejectModal({ adjustment, onClose, onDone }) {
  const [reason, setReason] = useState('')
  const reject = useMutation({
    mutationFn: () => api(`/inventory/adjustments/${adjustment.id}/reject`, { method: 'POST', body: { reason } }),
    onSuccess: () => {
      onDone()
      onClose()
    },
  })
  return (
    <Modal
      open
      title={`Reject adjustment ${adjustment.number}?`}
      onClose={onClose}
      footer={
        <>
          <Button onClick={onClose}>Cancel</Button>
          <Button variant="danger" loading={reject.isPending} onClick={() => reject.mutate()}>Reject adjustment</Button>
        </>
      }
    >
      <div className="flex flex-col gap-3">
        <p className="text-sm">Stock will not change. {adjustment.created_by} will see the reason.</p>
        <Textarea label="Reason" value={reason} error={reject.error?.fields?.reason} onChange={(e) => setReason(e.target.value)} />
        <ErrorNote error={reject.error && !reject.error.fields?.reason ? reject.error : null} />
      </div>
    </Modal>
  )
}
