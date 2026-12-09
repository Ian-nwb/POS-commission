import { useState } from 'react'
import { useMutation } from '@tanstack/react-query'
import { useNavigate, useParams } from 'react-router'
import { FileDown, TriangleAlert } from 'lucide-react'
import { download } from '@/shared/api/client'
import { useCan } from '@/shared/auth/session'
import { formatDateTime, formatMoney, formatPercentBP, formatQty, useCompany } from '@/shared/lib/format'
import { useDebounced } from '@/shared/lib/forms'
import { Badge, StatusBadge } from '@/shared/ui/Badge'
import { Button } from '@/shared/ui/Button'
import { DataTable, nextSort, sortParam } from '@/shared/ui/DataTable'
import { ErrorNote, ExportButtons, Facts, FilterSelect, PageHeader, Panel, SearchInput, Toolbar } from '@/shared/ui/Page'
import { PERM } from '../perms'
import { DateRange, PlainTable, exceptionLabel, useRegisterNames, useSalesQuery } from '../shared'

const LIMIT = 25

export default function SalesPage() {
  const navigate = useNavigate()
  const { data: company } = useCompany()
  const registers = useRegisterNames()
  const [q, setQ] = useState('')
  const [range, setRange] = useState({ from: '', to: '' })
  const [status, setStatus] = useState('')
  const [flagged, setFlagged] = useState('')
  const [sort, setSort] = useState({ key: 'at', dir: 'desc' })
  const [page, setPage] = useState(1)
  const search = useDebounced(q)
  const filters = { q: search, ...range, status, flagged }
  const list = useSalesQuery(['sales', filters, sort, page], '/sales/sales', { ...filters, sort: sortParam(sort), page, limit: LIMIT }, { placeholderData: (p) => p })
  const reset = (fn) => (v) => {
    fn(v)
    setPage(1)
  }

  const columns = [
    { key: 'number', header: 'Receipt', sortable: true, mono: true, width: 170 },
    { key: 'at', header: 'Date', sortable: true, cell: (s) => formatDateTime(s.at, company?.timezone) },
    { key: 'register_id', header: 'Register', cell: (s) => registers[s.register_id] ?? '' },
    { key: 'cashier', header: 'Cashier', cell: (s) => s.cashier.name },
    { key: 'lines', header: 'Items', align: 'right', cell: (s) => s.lines.length },
    { key: 'total', header: 'Total', sortable: true, align: 'right', cell: (s) => formatMoney(s.total) },
    { key: 'status', header: 'Status', cell: (s) => <StatusBadge status={s.status} /> },
    {
      key: 'exception_codes',
      header: '',
      width: 40,
      cell: (s) =>
        s.exception_codes?.length > 0 && (
          <span title={s.exception_codes.map((c) => exceptionLabel[c] ?? c).join(', ')} className="text-warning">
            <TriangleAlert size={16} aria-label="Has sync exceptions" />
          </span>
        ),
    },
  ]

  return (
    <>
      <PageHeader description="Sales synced from the registers of this branch. Dates are in the branch's timezone." />
      <Toolbar right={<ExportButtons path="/sales/sales/export" query={filters} />}>
        <SearchInput value={q} onChange={reset(setQ)} placeholder="Search receipt, cashier, SKU or customer" />
        <DateRange {...range} onChange={reset(setRange)} />
        <FilterSelect
          label="Status"
          value={status}
          onChange={reset(setStatus)}
          options={[{ value: '', label: 'All' }, { value: 'completed', label: 'Completed' }, { value: 'voided', label: 'Voided' }]}
        />
        <FilterSelect label="Show" value={flagged} onChange={reset(setFlagged)} options={[{ value: '', label: 'All sales' }, { value: 'true', label: 'With sync exceptions' }]} />
      </Toolbar>
      <DataTable
        columns={columns}
        rows={list.data?.data}
        loading={list.isLoading}
        error={list.error}
        empty={search || range.from || range.to || status || flagged ? 'No sales match these filters.' : 'No sales synced in this branch yet.'}
        sort={sort}
        onSort={(k) => setSort(nextSort(sort, k))}
        pagination={list.data && { page, limit: LIMIT, total: list.data.total, onPage: setPage }}
        onRowClick={(s) => navigate(`/sales/history/${s.id}`)}
      />
    </>
  )
}

export function SalePage() {
  const { id } = useParams()
  const navigate = useNavigate()
  const canExceptions = useCan(PERM.exceptions)
  const { data: company } = useCompany()
  const tz = company?.timezone
  const registers = useRegisterNames()
  const doc = useSalesQuery(['sale', id], `/sales/sales/${id}`)
  const pdf = useMutation({ mutationFn: () => download(`/sales/sales/${id}/receipt`) })
  if (doc.error) return <ErrorNote error={doc.error} />
  if (!doc.data) return null
  const { sale: s, returns, exceptions } = doc.data
  const discounts = [...(s.discounts ?? []), ...s.lines.flatMap((l) => l.discounts ?? [])]

  return (
    <>
      <PageHeader
        description={
          <span className="flex items-center gap-2">
            <span className="font-mono text-[13px]">{s.number}</span> <StatusBadge status={s.status} />
          </span>
        }
        actions={<Button icon={FileDown} loading={pdf.isPending} onClick={() => pdf.mutate()}>Download receipt copy</Button>}
      />
      <div className="flex flex-col gap-4">
        <ErrorNote error={pdf.error} />
        {s.void && (
          <p className="text-sm text-danger">
            Voided {formatDateTime(s.void.at, tz)} by {s.void.by.name}, approved by {s.void.approved_by.name}: {s.void.reason}
          </p>
        )}
        <Panel>
          <Facts
            items={[
              ['Date', formatDateTime(s.at, tz)],
              ['Register', registers[s.register_id]],
              ['Cashier', s.cashier.name],
              ['Synced', formatDateTime(s.received_at, tz)],
              s.customer && ['Customer', [s.customer.name, s.customer.tax_id].filter(Boolean).join(' · ')],
              s.customer?.address && ['Customer address', s.customer.address],
            ]}
          />
        </Panel>
        <PlainTable
          columns={[
            { key: 'sku', header: 'SKU', mono: true, width: 140 },
            {
              key: 'name',
              header: 'Product',
              cell: (l) => (
                <span className="flex items-center gap-2">
                  {l.name}
                  {l.tax_exempt && <Badge>Tax exempt</Badge>}
                  {l.override != null && <Badge tone="warning">Price override</Badge>}
                  {l.returned_qty > 0 && <Badge tone="warning">Returned {formatQty(l.returned_qty)}</Badge>}
                </span>
              ),
            },
            { key: 'qty', header: 'Qty', align: 'right', width: 110, cell: (l) => `${formatQty(l.qty)} ${l.unit}` },
            { key: 'unit_price', header: 'Price', align: 'right', width: 120, cell: (l) => formatMoney(l.unit_price) },
            { key: 'discount', header: 'Discount', align: 'right', width: 120, cell: (l) => formatMoney(l.line_discount + l.order_discount) },
            { key: 'tax', header: 'Tax', align: 'right', width: 110, cell: (l) => `${formatMoney(l.tax)} (${formatPercentBP(l.tax_rate_bp)})` },
            { key: 'total', header: 'Amount', align: 'right', width: 130, cell: (l) => formatMoney(l.total) },
          ]}
          rows={s.lines}
        />
        <div className="grid grid-cols-2 gap-4">
          <Panel title="Payments">
            <PlainTable
              columns={[
                { key: 'name', header: 'Method' },
                { key: 'reference', header: 'Reference', mono: true },
                { key: 'amount', header: 'Amount', align: 'right', cell: (p) => formatMoney(p.amount) },
              ]}
              rows={[...s.payments, ...(s.change ? [{ name: 'Change given', amount: -s.change }] : [])]}
            />
            {discounts.length > 0 && (
              <ul className="mt-3 flex flex-col gap-1 text-sm text-ink-secondary">
                {discounts.map((d, i) => (
                  <li key={i}>
                    {d.name}
                    {d.reference && ` · ref ${d.reference}`}
                    {d.approved_by && ` · approved by ${d.approved_by.name}`}
                  </li>
                ))}
              </ul>
            )}
          </Panel>
          <Panel title="Totals">
            <dl className="tabular grid grid-cols-[1fr_auto] gap-y-1.5 text-sm">
              <dt className="text-ink-secondary">Subtotal</dt>
              <dd className="text-right">{formatMoney(s.subtotal)}</dd>
              {s.exempted !== 0 && (
                <>
                  <dt className="text-ink-secondary">Tax exemption</dt>
                  <dd className="text-right">{formatMoney(-s.exempted)}</dd>
                </>
              )}
              <dt className="text-ink-secondary">Discounts</dt>
              <dd className="text-right">{formatMoney(-s.discount)}</dd>
              {s.rounding !== 0 && (
                <>
                  <dt className="text-ink-secondary">Rounding</dt>
                  <dd className="text-right">{formatMoney(s.rounding)}</dd>
                </>
              )}
              <dt className="text-ink-secondary">Tax included</dt>
              <dd className="text-right">{formatMoney(s.tax)}</dd>
              <dt className="border-t border-border pt-1.5 font-semibold">Total</dt>
              <dd className="border-t border-border pt-1.5 text-right text-[15px] font-semibold">{formatMoney(s.total)}</dd>
            </dl>
          </Panel>
        </div>
        {returns.length > 0 && (
          <section className="flex flex-col gap-2">
            <h3 className="text-[15px] font-semibold">Returns</h3>
            <PlainTable
              columns={[
                { key: 'number', header: 'Return', mono: true, width: 170 },
                { key: 'at', header: 'Date', cell: (r) => formatDateTime(r.at, tz) },
                { key: 'items', header: 'Items', cell: (r) => r.lines.map((l) => `${l.name} x ${formatQty(l.qty)}`).join(', ') },
                { key: 'approved_by', header: 'Approved by', cell: (r) => r.approved_by.name },
                { key: 'reason', header: 'Reason' },
                { key: 'refund_total', header: 'Refund', align: 'right', cell: (r) => formatMoney(r.refund_total) },
              ]}
              rows={returns}
            />
          </section>
        )}
        {exceptions.length > 0 && (
          <section className="flex flex-col gap-2">
            <h3 className="text-[15px] font-semibold">Sync exceptions</h3>
            <PlainTable
              columns={[
                { key: 'code', header: 'Problem', width: 200, cell: (e) => exceptionLabel[e.code] ?? e.code },
                { key: 'details', header: 'Details', cell: (e) => e.details?.join('; ') || e.message },
                { key: 'status', header: 'Status', width: 110, cell: (e) => <StatusBadge status={e.status} /> },
              ]}
              rows={exceptions}
            />
            {canExceptions && (
              <div>
                <Button onClick={() => navigate('/sales/exceptions')}>Open sync exceptions</Button>
              </div>
            )}
          </section>
        )}
      </div>
    </>
  )
}
