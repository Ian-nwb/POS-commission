import { useState } from 'react'
import { Link } from 'react-router'
import { keepPreviousData, useQuery } from '@tanstack/react-query'
import { api } from '@/shared/api/client'
import { useBranches } from '@/app/queries'
import { formatDateTime, formatMoney, useCompany } from '@/shared/lib/format'
import { DataTable } from '@/shared/ui/DataTable'
import { ErrorNote, Figure, FilterSelect, Toolbar } from '@/shared/ui/Page'
import { BarList, ChartPanel, ChartState, ColumnChart } from '../charts'
import { addDays } from '../dates'
import { sortValue } from '../sort'

const short = (date) => new Date(`${date}T00:00:00Z`).toLocaleDateString('en-GB', { day: '2-digit', month: 'short', timeZone: 'UTC' })
const num = (v) => sortValue(v ?? '', true)
const money2 = (n) => n.toLocaleString('en-US', { minimumFractionDigits: 2, maximumFractionDigits: 2 })

// useReport loads one report for the dashboard's 14 days and returns its body rows as objects keyed by header.
function useReport(key, from, to, branch, need) {
  const q = useQuery({
    queryKey: ['reporting', 'dashboard', key, from, to, branch],
    queryFn: () => api(`/reporting/reports/${key}`, { query: { from, to, branch } }),
    enabled: !!from,
    placeholderData: keepPreviousData,
    refetchInterval: 60_000,
  })
  const t = q.data
  const rows = t ? t.rows.slice(0, t.rows.length - (t.totals ?? 0)).map((r) => Object.fromEntries(t.columns.map((c, i) => [c.header, r[i]]))) : null
  // A renamed column would otherwise leave its chart silently empty.
  const missing = t && need.filter((h) => !t.columns.some((c) => c.header === h))
  const error = q.error || (missing?.length ? new Error(`The ${t.title} report no longer has the column ${missing.join(', ')}.`) : null)
  return { rows: error ? [] : rows, loading: q.isLoading || !from, error }
}

// bars turns report rows into BarList rows, largest first; past `limit` the rest fold into "Other".
function bars(rows, label, value, tip, limit) {
  const sorted = (rows ?? []).map((r) => ({ key: r[label], label: r[label], value: num(r[value]), text: r[value], tip: tip(r) })).sort((a, b) => b.value - a.value)
  if (!limit || sorted.length <= limit) return sorted
  const rest = sorted.slice(limit - 1)
  const other = rest.reduce((n, r) => n + r.value, 0)
  return [...sorted.slice(0, limit - 1), { key: 'other', label: `Other (${rest.length})`, value: other, text: money2(other), tip: '' }]
}

// hourData fills every hour between the first and last with sales, so quiet hours show as gaps.
function hourData(rows) {
  const byHour = new Map((rows ?? []).map((r) => [parseInt(r.Hour, 10), r]))
  if (!byHour.size) return []
  const first = Math.min(...byHour.keys())
  return Array.from({ length: Math.max(...byHour.keys()) - first + 1 }, (_, i) => {
    const h = String(first + i).padStart(2, '0')
    const r = byHour.get(first + i)
    return {
      key: h,
      label: `${h}:00`,
      value: r ? num(r['Net sales']) : 0,
      title: `${h}:00–${h}:59`,
      tip: r ? [[r['Net sales'], 'Net sales'], [r.Sales, 'Sales'], [r['Share of sales'], 'Share of sales']] : [['0.00', 'Net sales']],
    }
  })
}

const day = (date) => new Date(`${date}T00:00:00Z`).toLocaleDateString('en-GB', { weekday: 'short', day: '2-digit', month: 'short', timeZone: 'UTC' })

export default function DashboardPage() {
  const [branch, setBranch] = useState('')
  const { data: branches } = useBranches()
  const { data: company } = useCompany()
  const q = useQuery({
    queryKey: ['reporting', 'dashboard', branch],
    queryFn: () => api('/reporting/dashboard', { query: { branch } }),
    refetchInterval: 60_000,
  })
  const d = q.data
  const fig = (label, k, fmt) => (
    <Figure label={label} value={d ? fmt(d.today[k]) : '–'} note={d && `Yesterday: ${fmt(d.yesterday[k])}`} />
  )
  const count = (n) => n.toLocaleString('en-US')

  // The charts cover the same 14 days as the table below.
  const to = d?.date
  const from = to && addDays(to, -13)
  const link = (key) => `/reports/${key}?${new URLSearchParams({ period: 'custom', from: from ?? '', to: to ?? '', ...(branch && { branch }) })}`
  const hours = useReport('sales-by-hour', from, to, branch, ['Hour', 'Net sales', 'Sales', 'Share of sales'])
  const payments = useReport('sales-by-payment', from, to, branch, ['Method', 'Net', 'Payments'])
  const products = useReport('sales-by-product', from, to, branch, ['Product', 'Net sales', 'Qty sold', 'Share'])
  const categories = useReport('sales-by-category', from, to, branch, ['Category', 'Net sales', 'Qty sold', 'Share'])
  const days = (d?.days ?? []).map((x) => ({
    key: x.date,
    label: short(x.date),
    value: x.net / 100,
    muted: x.date === d.date,
    title: x.date === d.date ? `${day(x.date)}, so far` : day(x.date),
    tip: [[formatMoney(x.net), 'Net sales'], [formatMoney(x.profit), 'Gross profit'], [count(x.sales), 'Sales'], [formatMoney(x.avg), 'Average sale']],
  }))
  const chart = (r, el) => (r.loading ? <ChartState loading height={200} /> : r.rows?.length ? el : <ChartState empty="No sales in these 14 days." height={200} />)

  return (
    <>
      <Toolbar right={<Link to="/reports" className="text-[13px] font-medium text-accent hover:underline">All reports</Link>}>
        <FilterSelect
          label="Branch"
          value={branch}
          onChange={setBranch}
          options={[{ value: '', label: 'All branches' }, ...(branches?.data ?? []).map((b) => ({ value: b.id, label: `${b.name} (${b.code})` }))]}
        />
        {d && <span className="text-[13px] text-ink-muted">Today is {day(d.date)} · refreshes every minute</span>}
      </Toolbar>
      <ErrorNote error={q.error} />
      <div className="mb-6 grid grid-cols-2 gap-4 xl:grid-cols-4">
        {fig('Net sales today', 'net', formatMoney)}
        {fig('Sales', 'sales', count)}
        {fig('Average sale', 'avg', formatMoney)}
        {fig('Gross profit', 'profit', formatMoney)}
      </div>
      <div className="mb-6 flex flex-col gap-4">
        <ChartPanel title="Net sales, last 14 days" description="Today's column is lighter because the day isn't over." to={link('sales-summary')}>
          {q.isLoading ? <ChartState loading height={220} /> : <ColumnChart data={days} height={220} label="Net sales per day for the last 14 days" />}
        </ChartPanel>
        <div className="grid gap-4 xl:grid-cols-2">
          <ChartPanel title="Busy hours" description="Net sales by hour of day, last 14 days." to={link('sales-by-hour')}>
            {chart(hours, <ColumnChart data={hourData(hours.rows)} height={200} label="Net sales by hour of day" />)}
          </ChartPanel>
          <ChartPanel title="Payment methods" description="Net received per method, last 14 days." to={link('sales-by-payment')}>
            {chart(payments, <BarList rows={bars(payments.rows, 'Method', 'Net', (r) => `${r.Payments} payments`)} />)}
          </ChartPanel>
          <ChartPanel title="Top products" description="By net sales, last 14 days." to={link('sales-by-product')}>
            {chart(products, <BarList rows={bars(products.rows, 'Product', 'Net sales', (r) => `${r['Qty sold']} sold, ${r.Share} of net sales`).slice(0, 8)} />)}
          </ChartPanel>
          <ChartPanel title="Sales by category" description="By net sales, last 14 days." to={link('sales-by-category')}>
            {chart(categories, <BarList rows={bars(categories.rows, 'Category', 'Net sales', (r) => `${r['Qty sold']} sold, ${r.Share} of net sales`, 8)} />)}
          </ChartPanel>
        </div>
        <ErrorNote error={hours.error || payments.error || products.error || categories.error} />
      </div>
      <div className="grid gap-6 xl:grid-cols-2">
        <section>
          <h2 className="mb-2 text-[15px] font-semibold">Today by branch</h2>
          <DataTable
            columns={[
              { key: 'branch', header: 'Branch' },
              { key: 'sales', header: 'Sales', align: 'right' },
              { key: 'avg', header: 'Avg sale', align: 'right', cell: (r) => formatMoney(r.avg) },
              { key: 'net', header: 'Net sales', align: 'right', cell: (r) => formatMoney(r.net) },
              { key: 'profit', header: 'Gross profit', align: 'right', cell: (r) => formatMoney(r.profit) },
            ]}
            rows={d?.branches}
            rowKey={(r) => r.branch_id}
            loading={q.isLoading}
            empty="No sales yet today."
          />
        </section>
        <section>
          <h2 className="mb-2 text-[15px] font-semibold">Open shifts</h2>
          <DataTable
            columns={[
              { key: 'branch', header: 'Branch' },
              { key: 'register', header: 'Register' },
              { key: 'cashier', header: 'Cashier' },
              { key: 'opened_at', header: 'Opened', cell: (r) => formatDateTime(r.opened_at, company?.timezone) },
            ]}
            rows={d?.open_shifts}
            rowKey={(r) => `${r.register}-${r.opened_at}`}
            loading={q.isLoading}
            empty="No shifts are open."
          />
        </section>
        <section className="xl:col-span-2">
          <h2 className="mb-2 text-[15px] font-semibold">Last 14 days</h2>
          <DataTable
            columns={[
              { key: 'date', header: 'Date', cell: (r) => day(r.date) },
              { key: 'sales', header: 'Sales', align: 'right' },
              { key: 'avg', header: 'Avg sale', align: 'right', cell: (r) => formatMoney(r.avg) },
              { key: 'net', header: 'Net sales', align: 'right', cell: (r) => formatMoney(r.net) },
              { key: 'profit', header: 'Gross profit', align: 'right', cell: (r) => formatMoney(r.profit) },
              { key: 'total', header: 'Collected', align: 'right', cell: (r) => formatMoney(r.total) },
            ]}
            rows={d && [...d.days].reverse()}
            rowKey={(r) => r.date}
            loading={q.isLoading}
          />
        </section>
      </div>
      <p className="mt-3 text-xs text-ink-muted">
        Net sales exclude tax and are after returns. Gross profit is net sales minus the cost of stock sold; products that don't track stock count at zero cost.
      </p>
    </>
  )
}
