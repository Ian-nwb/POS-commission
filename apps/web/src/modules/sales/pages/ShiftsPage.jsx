import { useState } from 'react'
import { useMutation } from '@tanstack/react-query'
import { useNavigate, useParams } from 'react-router'
import { FileDown } from 'lucide-react'
import { download } from '@/shared/api/client'
import { formatDateTime, formatMoney, useCompany } from '@/shared/lib/format'
import { useDebounced } from '@/shared/lib/forms'
import { StatusBadge } from '@/shared/ui/Badge'
import { Button } from '@/shared/ui/Button'
import { DataTable, nextSort, sortParam } from '@/shared/ui/DataTable'
import { ErrorNote, Facts, FilterSelect, PageHeader, Panel, SearchInput, Toolbar } from '@/shared/ui/Page'
import { DateRange, PlainTable, signedMoney, useRegisterNames, useSalesQuery } from '../shared'

const LIMIT = 25

export default function ShiftsPage() {
  const navigate = useNavigate()
  const { data: company } = useCompany()
  const registers = useRegisterNames()
  const [q, setQ] = useState('')
  const [range, setRange] = useState({ from: '', to: '' })
  const [status, setStatus] = useState('')
  const [registerId, setRegisterId] = useState('')
  const [sort, setSort] = useState({ key: 'opened_at', dir: 'desc' })
  const [page, setPage] = useState(1)
  const search = useDebounced(q)
  const filters = { q: search, ...range, status, register_id: registerId }
  const list = useSalesQuery(['shifts', filters, sort, page], '/sales/shifts', { ...filters, sort: sortParam(sort), page, limit: LIMIT }, { placeholderData: (p) => p })
  const reset = (fn) => (v) => {
    fn(v)
    setPage(1)
  }
  const tz = company?.timezone

  const columns = [
    { key: 'opened_at', header: 'Opened', sortable: true, cell: (s) => formatDateTime(s.opened_at, tz) },
    { key: 'closed_at', header: 'Closed', cell: (s) => (s.close ? formatDateTime(s.close.at, tz) : '') },
    { key: 'register_id', header: 'Register', cell: (s) => registers[s.register_id] ?? '' },
    { key: 'cashier', header: 'Cashier', cell: (s) => s.cashier.name },
    { key: 'opening_float', header: 'Opening float', align: 'right', cell: (s) => formatMoney(s.opening_float) },
    { key: 'counted', header: 'Counted cash', align: 'right', cell: (s) => (s.close ? formatMoney(s.close.counted_cash) : '') },
    { key: 'status', header: 'Status', cell: (s) => <StatusBadge status={s.status} /> },
  ]

  return (
    <>
      <PageHeader description="Cashier shifts of this branch. Open a shift for its X-reading, or its Z-reading once closed." />
      <Toolbar>
        <SearchInput value={q} onChange={reset(setQ)} placeholder="Search cashier" />
        <DateRange {...range} onChange={reset(setRange)} />
        <FilterSelect
          label="Register"
          value={registerId}
          onChange={reset(setRegisterId)}
          options={[{ value: '', label: 'All' }, ...Object.entries(registers).map(([value, label]) => ({ value, label }))]}
        />
        <FilterSelect label="Status" value={status} onChange={reset(setStatus)} options={[{ value: '', label: 'All' }, { value: 'open', label: 'Open' }, { value: 'closed', label: 'Closed' }]} />
      </Toolbar>
      <DataTable
        columns={columns}
        rows={list.data?.data}
        loading={list.isLoading}
        error={list.error}
        empty={search || range.from || range.to || status || registerId ? 'No shifts match these filters.' : 'No shifts synced in this branch yet.'}
        sort={sort}
        onSort={(k) => setSort(nextSort(sort, k))}
        pagination={list.data && { page, limit: LIMIT, total: list.data.total, onPage: setPage }}
        onRowClick={(s) => navigate(`/sales/shifts/${s.id}`)}
      />
    </>
  )
}

const MOVE = { cash_in: 'Cash in', cash_out: 'Cash out', drop: 'Cash drop' }

export function ShiftPage() {
  const { id } = useParams()
  const { data: company } = useCompany()
  const tz = company?.timezone
  const doc = useSalesQuery(['shift', id], `/sales/shifts/${id}`)
  const pdf = useMutation({ mutationFn: () => download(`/sales/shifts/${id}/reading`) })
  if (doc.error) return <ErrorNote error={doc.error} />
  if (!doc.data) return null
  const { shift: s, reading: r, cash_movements: moves } = doc.data
  const z = r.kind === 'Z'
  const rows = [
    { label: 'Gross sales', count: r.sales_count, amount: r.gross },
    r.exempted !== 0 && { label: 'Tax exemptions', amount: -r.exempted },
    { label: 'Discounts', amount: -r.discounts },
    r.rounding !== 0 && { label: 'Rounding', amount: r.rounding },
    { label: 'Net sales', count: r.sales_count, amount: r.net_sales, strong: true },
    { label: 'Tax included', amount: r.tax },
    { label: 'Voided sales', count: r.void_count, amount: r.void_total },
    { label: 'Returns', count: r.return_count, amount: -r.refund_total },
    ...r.payments.map((p) => ({ label: `Payments: ${p.name}`, count: p.count, amount: p.amount })),
    ...r.refunds.map((p) => ({ label: `Refunds: ${p.name}`, count: p.count, amount: -p.amount })),
  ].filter(Boolean)
  const drawer = [
    { label: 'Opening float', amount: r.opening_float },
    { label: 'Cash in', amount: r.cash_in },
    { label: 'Cash out', amount: -r.cash_out },
    { label: 'Cash drops', amount: -r.drops },
    { label: 'Expected cash in drawer', amount: r.expected_cash, strong: true },
    z && { label: 'Counted cash', amount: r.counted_cash },
    z && { label: 'Over/short', amount: r.over_short, strong: true, signed: true },
  ].filter(Boolean)
  const figure = [
    { key: 'label', header: 'Item' },
    { key: 'count', header: 'Count', align: 'right', width: 90 },
    { key: 'amount', header: 'Amount', align: 'right', width: 150, cell: (x) => (x.signed ? signedMoney(x.amount) : formatMoney(x.amount)) },
  ]

  return (
    <>
      <PageHeader
        description={
          <span className="flex items-center gap-2">
            {r.register_name} · {s.cashier.name} <StatusBadge status={s.status} />
          </span>
        }
        actions={<Button icon={FileDown} loading={pdf.isPending} onClick={() => pdf.mutate()}>Download {z ? 'Z-reading' : 'X-reading'}</Button>}
      />
      <div className="flex flex-col gap-4">
        <ErrorNote error={pdf.error} />
        {!z && <p className="text-sm text-ink-secondary">The shift is still open. This X-reading covers what the register has synced so far.</p>}
        <Panel>
          <Facts
            items={[
              ['Opened', formatDateTime(s.opened_at, tz)],
              ['Closed', s.close && `${formatDateTime(s.close.at, tz)} by ${s.close.by.name}`],
              z && s.close.approved_by && ['Over/short signed off by', s.close.approved_by.name],
              z && s.close.note && ['Note', s.close.note],
            ]}
          />
        </Panel>
        <div className="grid grid-cols-2 items-start gap-4">
          <section className="flex flex-col gap-2">
            <h3 className="text-[15px] font-semibold">{z ? 'Z-reading' : 'X-reading'}</h3>
            <PlainTable columns={figure} rows={rows} />
          </section>
          <section className="flex flex-col gap-2">
            <h3 className="text-[15px] font-semibold">Cash drawer</h3>
            <PlainTable columns={figure.filter((c) => c.key !== 'count')} rows={drawer} />
            {z && s.close.denominations?.length > 0 && (
              <PlainTable
                columns={[
                  { key: 'value', header: 'Denomination', align: 'right', cell: (d) => formatMoney(d.value) },
                  { key: 'count', header: 'Count', align: 'right' },
                  { key: 'total', header: 'Total', align: 'right', cell: (d) => formatMoney(d.value * d.count) },
                ]}
                rows={s.close.denominations}
              />
            )}
          </section>
        </div>
        <section className="flex flex-col gap-2">
          <h3 className="text-[15px] font-semibold">Cash movements</h3>
          <PlainTable
            columns={[
              { key: 'at', header: 'Time', width: 200, cell: (m) => formatDateTime(m.at, tz) },
              { key: 'type', header: 'Type', width: 140, cell: (m) => MOVE[m.type] ?? m.type },
              { key: 'reason', header: 'Reason' },
              { key: 'by', header: 'By', width: 160, cell: (m) => m.by.name },
              { key: 'amount', header: 'Amount', align: 'right', width: 150, cell: (m) => formatMoney(m.type === 'cash_in' ? m.amount : -m.amount) },
            ]}
            rows={moves}
            empty="No cash in, cash out or drops in this shift."
          />
        </section>
      </div>
    </>
  )
}
