import { useMemo, useState } from 'react'
import { useMutation, useQueryClient } from '@tanstack/react-query'
import { useNavigate, useParams } from 'react-router'
import { FileDown, Plus } from 'lucide-react'
import { api, download } from '@/shared/api/client'
import { useCan, useSession } from '@/shared/auth/session'
import { formatDateTime, formatMoney, formatQty, parseQty, qtyInput, useCompany } from '@/shared/lib/format'
import { StatusBadge } from '@/shared/ui/Badge'
import { Button } from '@/shared/ui/Button'
import { DataTable } from '@/shared/ui/DataTable'
import { Checkbox, Input, Select, Textarea } from '@/shared/ui/form'
import { Modal } from '@/shared/ui/Overlay'
import { ErrorNote, FilterSelect, PageHeader, Panel, SearchInput, Toolbar } from '@/shared/ui/Page'
import { ProductPicker } from '@/shared/ui/ProductPicker'
import { useCategories } from '@/modules/catalog/queries'
import { PERM } from '../perms'
import { Facts, lineValue, signedQty, useBranchQuery } from '../shared'

const LIMIT = 25

function useScopeLabel() {
  const { data: categories } = useCategories()
  const names = Object.fromEntries((categories?.data ?? []).map((c) => [c.id, c.name]))
  return (c) => (c.scope === 'category' ? `Category: ${names[c.category_id] ?? '–'}` : c.scope === 'location' ? `Location: ${c.location}` : 'All products')
}

export default function CountsPage() {
  const canManage = useCan(PERM.countsManage)
  const navigate = useNavigate()
  const { data: company } = useCompany()
  const scopeLabel = useScopeLabel()
  const [status, setStatus] = useState('')
  const [page, setPage] = useState(1)
  const [creating, setCreating] = useState(false)
  const query = { status, page, limit: LIMIT }
  const list = useBranchQuery(['counts', query], '/inventory/counts', query, { placeholderData: (p) => p })
  const hasOpen = list.data?.data.some((c) => c.status === 'open')

  const columns = [
    { key: 'number', header: 'Number', mono: true, width: 130 },
    { key: 'created_at', header: 'Started', cell: (c) => formatDateTime(c.created_at, company?.timezone) },
    { key: 'scope', header: 'Scope', cell: scopeLabel },
    { key: 'progress', header: 'Counted', align: 'right', cell: (c) => `${c.counted_count} of ${c.line_count}` },
    { key: 'created_by', header: 'Started by' },
    { key: 'posted_at', header: 'Posted', cell: (c) => formatDateTime(c.posted_at, company?.timezone) },
    { key: 'status', header: 'Status', cell: (c) => <StatusBadge status={c.status} /> },
  ]

  return (
    <>
      <PageHeader
        description="Physical stock counts. Posting a count corrects stock by the difference between counted and expected quantities."
        actions={canManage && <Button variant="primary" icon={Plus} disabled={hasOpen && !status} onClick={() => setCreating(true)}>Start count</Button>}
      />
      <Toolbar>
        <FilterSelect
          label="Status"
          value={status}
          onChange={(v) => {
            setStatus(v)
            setPage(1)
          }}
          options={[
            { value: '', label: 'All' },
            { value: 'open', label: 'Open' },
            { value: 'posted', label: 'Posted' },
            { value: 'cancelled', label: 'Cancelled' },
          ]}
        />
        {hasOpen && !status && <span className="text-xs text-ink-muted">A branch can have one open count at a time.</span>}
      </Toolbar>
      <DataTable
        columns={columns}
        rows={list.data?.data}
        loading={list.isLoading}
        error={list.error}
        empty={status ? 'No counts with this status.' : 'No stock counts in this branch yet.'}
        pagination={list.data && { page, limit: LIMIT, total: list.data.total, onPage: setPage }}
        onRowClick={(c) => navigate(`/inventory/counts/${c.id}`)}
      />
      {creating && <StartCountModal onClose={() => setCreating(false)} />}
    </>
  )
}

function StartCountModal({ onClose }) {
  const navigate = useNavigate()
  const branchId = useSession((s) => s.branchId)
  const qc = useQueryClient()
  const { data: categories } = useCategories()
  const [v, setV] = useState({ scope: 'all', category_id: '', location: '', note: '' })
  const start = useMutation({
    mutationFn: () => api('/inventory/counts', { method: 'POST', body: v }),
    onSuccess: (c) => {
      qc.invalidateQueries({ queryKey: ['inventory', branchId] })
      navigate(`/inventory/counts/${c.id}`)
    },
  })
  const errors = start.error?.fields ?? {}
  return (
    <Modal
      open
      title="Start stock count"
      onClose={onClose}
      footer={
        <>
          <Button onClick={onClose}>Cancel</Button>
          <Button variant="primary" loading={start.isPending} onClick={() => start.mutate()}>Start count</Button>
        </>
      }
    >
      <div className="flex flex-col gap-4">
        <p className="text-sm text-ink-secondary">Expected quantities are recorded now. Sales and deliveries after this point are not part of the count, so count soon after starting.</p>
        <Select
          label="Count"
          value={v.scope}
          onChange={(e) => setV({ ...v, scope: e.target.value })}
          options={[
            { value: 'all', label: 'All products' },
            { value: 'category', label: 'One category' },
            { value: 'location', label: 'One shelf location' },
          ]}
        />
        {v.scope === 'category' && (
          <Select
            label="Category"
            value={v.category_id}
            error={errors.category_id}
            onChange={(e) => setV({ ...v, category_id: e.target.value })}
            options={[{ value: '', label: 'Choose a category' }, ...(categories?.data ?? []).map((c) => ({ value: c.id, label: c.name }))]}
          />
        )}
        {v.scope === 'location' && <Input label="Location" placeholder="e.g. A1" value={v.location} error={errors.location} onChange={(e) => setV({ ...v, location: e.target.value })} />}
        <Textarea label="Note" optional value={v.note} error={errors.note} onChange={(e) => setV({ ...v, note: e.target.value })} />
        <ErrorNote error={start.error && !Object.keys(errors).length ? start.error : null} />
      </div>
    </Modal>
  )
}

export function CountPage() {
  const { id } = useParams()
  const navigate = useNavigate()
  const branchId = useSession((s) => s.branchId)
  const canManage = useCan(PERM.countsManage)
  const canPost = useCan(PERM.countsPost)
  const qc = useQueryClient()
  const { data: company } = useCompany()
  const tz = company?.timezone
  const scopeLabel = useScopeLabel()
  const doc = useBranchQuery(['count', id], `/inventory/counts/${id}`)
  const [edits, setEdits] = useState({}) // product_id -> input text
  const [q, setQ] = useState('')
  const [uncountedOnly, setUncountedOnly] = useState(false)
  const [confirm, setConfirm] = useState(null) // 'post' | 'cancel'
  const [note, setNote] = useState(null)

  const c = doc.data
  const open = c?.status === 'open'
  const editable = open && canManage
  const showExpected = canPost || !open // counters count blind; reviewers and closed counts see the variance

  const parsed = useMemo(() => Object.fromEntries(Object.entries(edits).map(([pid, s]) => [pid, s.trim() === '' ? null : parseQty(s)])), [edits])
  const badEdit = Object.values(parsed).some((v) => v !== null && !(v >= 0))
  const counted = (l) => (l.product_id in parsed ? parsed[l.product_id] : l.counted)

  const invalidate = () => qc.invalidateQueries({ queryKey: ['inventory', branchId] })
  const save = useMutation({
    mutationFn: () => api(`/inventory/counts/${id}/lines`, { method: 'PUT', body: { lines: Object.entries(parsed).map(([product_id, counted]) => ({ product_id, counted })) } }),
    onSuccess: async () => {
      await qc.invalidateQueries({ queryKey: ['inventory', branchId, 'count', id] })
      setEdits({})
    },
  })
  const pdf = useMutation({ mutationFn: (kind) => download(`/inventory/counts/${id}/${kind}`, kind === 'variance' ? { format: 'pdf' } : undefined) })
  const finish = useMutation({
    mutationFn: (action) => api(`/inventory/counts/${id}/${action}`, { method: 'POST' }),
    onSuccess: (_, action) => {
      invalidate()
      setConfirm(null)
      if (action === 'cancel') navigate('/inventory/counts')
    },
  })

  const rows = useMemo(() => {
    if (!c) return []
    const term = q.trim().toLowerCase()
    return c.lines.filter(
      (l) =>
        (!term || l.sku.toLowerCase().includes(term) || l.name.toLowerCase().includes(term) || l.location.toLowerCase().includes(term)) &&
        (!uncountedOnly || counted(l) == null),
    )
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [c, q, uncountedOnly])

  if (doc.error) return <ErrorNote error={doc.error} />
  if (!c) return null

  const lineErrors = save.error?.fields ?? {}
  const done = c.lines.filter((l) => counted(l) != null).length
  const dirty = Object.keys(edits).length > 0

  const columns = [
    { key: 'location', header: 'Location', width: 90 },
    { key: 'sku', header: 'SKU', mono: true, width: 140 },
    { key: 'name', header: 'Product', cell: (l) => <>{l.name} <span className="text-ink-muted">({l.unit})</span></> },
    showExpected && { key: 'expected', header: 'Expected', align: 'right', width: 110, cell: (l) => formatQty(l.expected) },
    {
      key: 'counted',
      header: 'Counted',
      align: 'right',
      width: 130,
      cell: (l) => {
        if (!editable) return counted(l) == null ? <span className="text-ink-muted">Not counted</span> : formatQty(counted(l))
        const i = c.lines.indexOf(l)
        const err = lineErrors[`lines[${Object.keys(parsed).indexOf(l.product_id)}].counted`]
        const value = l.product_id in edits ? edits[l.product_id] : qtyInput(l.counted)
        const bad = l.product_id in parsed && parsed[l.product_id] !== null && !(parsed[l.product_id] >= 0)
        return (
          <input
            id={`count-${l.product_id}`}
            inputMode="decimal"
            aria-label={`Counted quantity of ${l.name}`}
            aria-invalid={bad || !!err}
            title={err}
            value={value}
            data-row={i}
            onChange={(e) => setEdits({ ...edits, [l.product_id]: e.target.value })}
            onKeyDown={(e) => {
              if (e.key === 'Enter') {
                e.preventDefault()
                const next = e.currentTarget.closest('tr')?.nextElementSibling?.querySelector('input')
                next?.focus()
                next?.select()
              }
            }}
            className="tabular h-7 w-full rounded-sm border border-border-strong px-2 text-right text-sm aria-[invalid=true]:border-danger"
          />
        )
      },
    },
    showExpected && {
      key: 'variance',
      header: 'Variance',
      align: 'right',
      width: 110,
      cell: (l) => {
        const v = counted(l)
        if (v == null || Number.isNaN(v)) return ''
        const d = v - l.expected
        return <span className={d < 0 ? 'text-danger' : d > 0 ? 'text-success' : 'text-ink-muted'}>{d === 0 ? '0' : signedQty(d)}</span>
      },
    },
    showExpected && !open && { key: 'value', header: 'Value', align: 'right', width: 120, cell: (l) => (l.counted == null ? '' : formatMoney(lineValue(l.counted - l.expected, l.unit_cost))) },
  ].filter(Boolean)

  return (
    <>
      <PageHeader
        description={
          <span className="flex items-center gap-2">
            <span className="font-mono text-[13px]">{c.number}</span> <StatusBadge status={c.status} />
          </span>
        }
        actions={
          <div className="flex gap-2">
            <Button icon={FileDown} loading={pdf.isPending && pdf.variables === 'sheet'} onClick={() => pdf.mutate('sheet')}>Count sheet</Button>
            {showExpected && <Button icon={FileDown} loading={pdf.isPending && pdf.variables === 'variance'} onClick={() => pdf.mutate('variance')}>Variance report</Button>}
            {open && canManage && <Button variant="danger-ghost" onClick={() => setConfirm('cancel')}>Cancel count</Button>}
            {open && canPost && <Button variant="primary" disabled={dirty || done === 0} onClick={() => setConfirm('post')}>Post count</Button>}
          </div>
        }
      />
      <div className="flex flex-col gap-4">
        <ErrorNote error={pdf.error} />
        <Panel>
          <Facts
            items={[
              ['Scope', scopeLabel(c)],
              ['Started', `${formatDateTime(c.created_at, tz)} by ${c.created_by}`],
              ['Progress', `${done} of ${c.lines.length} counted`],
              c.posted_at && ['Posted', `${formatDateTime(c.posted_at, tz)} by ${c.posted_by}`],
              c.note && ['Note', c.note],
            ]}
          />
        </Panel>
        {editable && (
          <div className="flex items-end gap-4">
            <div className="w-96">
              <ProductPicker
                trackedOnly
                label="Find product"
                placeholder="Scan a barcode to jump to its line"
                onPick={(p) => {
                  setQ('')
                  setUncountedOnly(false)
                  setNote(c.lines.some((l) => l.product_id === p.id) ? null : `${p.name} is not part of this count.`)
                  setTimeout(() => {
                    const el = document.getElementById(`count-${p.id}`)
                    el?.focus()
                    el?.select()
                  })
                }}
              />
            </div>
            {note && <p className="pb-2 text-sm text-warning">{note}</p>}
          </div>
        )}
        <Toolbar
          right={
            editable && (
              <>
                {save.error && !Object.keys(lineErrors).length && <span className="text-xs text-danger">{save.error.message}</span>}
                {Object.keys(lineErrors).length > 0 && <span className="text-xs text-danger">Some quantities were not saved. Check the highlighted lines.</span>}
                {badEdit && <span className="text-xs text-danger">Quantities must be zero or more.</span>}
                <Button variant={dirty ? 'primary' : 'secondary'} disabled={!dirty || badEdit} loading={save.isPending} onClick={() => save.mutate()}>
                  Save counts{dirty ? ` (${Object.keys(edits).length})` : ''}
                </Button>
              </>
            )
          }
        >
          <SearchInput value={q} onChange={setQ} placeholder="Filter by name, SKU or location" />
          <Checkbox label="Not counted yet" checked={uncountedOnly} onChange={(e) => setUncountedOnly(e.target.checked)} />
        </Toolbar>
        <DataTable columns={columns} rows={rows} rowKey={(l) => l.product_id} empty="No lines match this filter." />
      </div>
      {confirm === 'post' && (
        <Modal
          open
          title={`Post count ${c.number}?`}
          onClose={() => setConfirm(null)}
          footer={
            <>
              <Button onClick={() => setConfirm(null)}>Back</Button>
              <Button variant="primary" loading={finish.isPending} onClick={() => finish.mutate('post')}>Post count</Button>
            </>
          }
        >
          <div className="flex flex-col gap-2 text-sm">
            <p>Stock for {done} counted products is corrected by its variance, valued at the average cost when posting.</p>
            {done < c.lines.length && <p>{c.lines.length - done} products were not counted and stay unchanged.</p>}
            <p>This can't be undone.</p>
            <ErrorNote error={finish.error} />
          </div>
        </Modal>
      )}
      {confirm === 'cancel' && (
        <Modal
          open
          title={`Cancel count ${c.number}?`}
          onClose={() => setConfirm(null)}
          footer={
            <>
              <Button onClick={() => setConfirm(null)}>Back</Button>
              <Button variant="danger" loading={finish.isPending} onClick={() => finish.mutate('cancel')}>Cancel count</Button>
            </>
          }
        >
          <div className="flex flex-col gap-2 text-sm">
            <p>The entered quantities are discarded and stock does not change.</p>
            <ErrorNote error={finish.error} />
          </div>
        </Modal>
      )}
    </>
  )
}
