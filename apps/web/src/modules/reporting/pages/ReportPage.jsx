import { useState } from 'react'
import { Link, useParams, useSearchParams } from 'react-router'
import { keepPreviousData, useQuery } from '@tanstack/react-query'
import { ChevronLeft } from 'lucide-react'
import { api } from '@/shared/api/client'
import { can, useSession } from '@/shared/auth/session'
import { useBranches } from '@/app/queries'
import { useCompany } from '@/shared/lib/format'
import { useCategories } from '@/modules/catalog/queries'
import { DateRange } from '@/modules/sales/shared'
import { DataTable, nextSort } from '@/shared/ui/DataTable'
import { ExportButtons, FilterSelect, Toolbar } from '@/shared/ui/Page'
import { PERM, REPORTS } from '../reports'
import { PRESETS, presetRange, today } from '../dates'
import { useAllowed } from './ReportsPage'
import { sortReport } from '../sort'

export default function ReportPage() {
  const { key } = useParams()
  const allowed = useAllowed()
  const def = REPORTS.find((r) => r.key === key && !r.to)
  if (!def) return <p className="text-sm text-ink-secondary">There is no report called {key}.</p>
  if (!allowed(def)) return <p className="text-sm text-ink-secondary">You don't have access to this report. Ask an owner or manager for access.</p>
  return <Report key={def.key} def={def} />
}

const DAYS = [30, 60, 90, 180, 365].map((d) => ({ value: String(d), label: `${d} days` }))

function Report({ def }) {
  const [params, setParams] = useSearchParams()
  const { data: company } = useCompany()
  const has = (f) => def.filters.includes(f)
  const get = (k, fallback = '') => params.get(k) ?? fallback
  const set = (patch) =>
    setParams(
      (p) => {
        const n = new URLSearchParams(p)
        for (const [k, v] of Object.entries(patch)) v ? n.set(k, v) : n.delete(k)
        return n
      },
      { replace: true },
    )

  const now = today(company?.timezone)
  const period = get('period', 'month')
  const [from, to] = presetRange(period, now) ?? [get('from', now), get('to', now)]
  const branch = get('branch')
  const query = {
    from: has('dates') ? from : undefined,
    to: has('dates') ? to : undefined,
    branch,
    register: has('register') ? get('register') : undefined,
    cashier: has('cashier') ? get('cashier') : undefined,
    category: has('category') ? get('category') : undefined,
    group: def.groupBy ? get('group', def.groupBy[0][0]) : undefined,
    days: has('days') ? get('days', '30') : undefined,
  }
  const path = `${def.api}/${def.key}`
  const report = useQuery({
    queryKey: ['reports', path, query],
    queryFn: () => api(path, { query }),
    enabled: !!company,
    placeholderData: keepPreviousData,
  })

  return (
    <>
      <div className="mb-4 flex items-start justify-between gap-4">
        <div>
          <Link to="/reports" className="mb-1 inline-flex items-center gap-1 text-[13px] text-ink-secondary hover:text-ink">
            <ChevronLeft size={16} aria-hidden /> Reports
          </Link>
          <h2 className="text-[15px] font-semibold">{def.title}</h2>
          <p className="text-sm text-ink-secondary">{def.description}</p>
        </div>
        <ExportButtons path={path} query={query} />
      </div>
      <Toolbar>
        {has('dates') && (
          <>
            <FilterSelect
              label="Period"
              value={period}
              onChange={(v) => set(v === 'custom' ? { period: v, from, to } : { period: v, from: '', to: '' })}
              options={PRESETS.map(([value, label]) => ({ value, label }))}
            />
            {period === 'custom' && <DateRange from={from} to={to} onChange={(r) => set(r)} />}
          </>
        )}
        <BranchFilter value={branch} onChange={(v) => set({ branch: v, register: '' })} />
        {has('register') && branch && <RegisterFilter branch={branch} value={get('register')} onChange={(v) => set({ register: v })} />}
        {has('cashier') && <CashierFilter branch={branch} value={get('cashier')} onChange={(v) => set({ cashier: v })} />}
        {has('category') && <CategoryFilter value={get('category')} onChange={(v) => set({ category: v })} />}
        {def.groupBy && <FilterSelect label="Group by" value={query.group} onChange={(v) => set({ group: v })} options={def.groupBy.map(([value, label]) => ({ value, label }))} />}
        {has('days') && <FilterSelect label="No sales in" value={query.days} onChange={(v) => set({ days: v })} options={DAYS} />}
      </Toolbar>
      <ReportTable key={JSON.stringify(query)} report={report} />
    </>
  )
}

const PAGE = 100

// ReportTable shows rows in the server's order until a column is sorted; totals stay last.
function ReportTable({ report }) {
  const [page, setPage] = useState(1)
  const [sort, setSort] = useState(null)
  const t = report.data
  const j = sort ? Number(sort.key.slice(1)) : -1
  const ordered = sort && t ? sortReport(t.rows, t.totals, j, sort.dir, t.columns[j]?.right) : (t?.rows ?? [])
  const rows = ordered.map((r, i) => ({ id: i, ...Object.fromEntries(r.map((v, j) => [`c${j}`, v])) }))
  // Show what's wrong with a filter (e.g. a reversed date range), not just "Some fields are invalid".
  const error = report.error?.fields ? new Error(Object.values(report.error.fields).join(' ')) : report.error
  const columns = (t?.columns ?? [{ header: '' }]).map((c, j) => ({ key: `c${j}`, header: c.header, align: c.right ? 'right' : undefined, sortable: true }))
  return (
    <>
      <DataTable
        columns={columns}
        rows={rows.slice((page - 1) * PAGE, page * PAGE)}
        loading={report.isLoading || (!t && !error)}
        error={error}
        sort={sort}
        onSort={(k) => (setSort(nextSort(sort, k)), setPage(1))}
        empty="Nothing to report for these filters."
        pagination={rows.length > PAGE ? { page, limit: PAGE, total: rows.length, onPage: setPage } : undefined}
      />
      {t?.notes?.map((n) => (
        <p key={n} className="mt-2 text-xs text-ink-muted">{n}</p>
      ))}
    </>
  )
}

function BranchFilter({ value, onChange }) {
  const { data } = useBranches()
  return (
    <FilterSelect
      label="Branch"
      value={value}
      onChange={onChange}
      options={[{ value: '', label: 'All branches' }, ...(data?.data ?? []).map((b) => ({ value: b.id, label: `${b.name} (${b.code})` }))]}
    />
  )
}

function RegisterFilter({ branch, value, onChange }) {
  const { data } = useQuery({ queryKey: ['org', branch, 'registers'], queryFn: () => api('/org/registers', { branch }) })
  return (
    <FilterSelect
      label="Register"
      value={value}
      onChange={onChange}
      options={[{ value: '', label: 'All' }, ...(data?.data ?? []).map((r) => ({ value: r.id, label: `${r.name} (${r.code})` }))]}
    />
  )
}

// Cashiers come from the report data, so people who left still appear. Needs reporting.view.
function CashierFilter({ branch, value, onChange }) {
  const principal = useSession((s) => s.principal)
  const allowed = can(principal, PERM.reports)
  const { data } = useQuery({
    queryKey: ['reporting', 'cashiers', branch],
    queryFn: () => api('/reporting/cashiers', { query: { branch } }),
    enabled: allowed,
  })
  if (!allowed) return null
  return (
    <FilterSelect
      label="Cashier"
      value={value}
      onChange={onChange}
      options={[{ value: '', label: 'All' }, ...(data?.data ?? []).map((c) => ({ value: c.id, label: c.name }))]}
    />
  )
}

function CategoryFilter({ value, onChange }) {
  const { data } = useCategories()
  return (
    <FilterSelect
      label="Category"
      value={value}
      onChange={onChange}
      options={[{ value: '', label: 'All' }, ...(data?.data ?? []).map((c) => ({ value: c.id, label: c.name }))]}
    />
  )
}
