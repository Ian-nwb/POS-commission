import { useState } from 'react'
import { Link } from 'react-router'
import { useQuery } from '@tanstack/react-query'
import { api } from '@/shared/api/client'
import { useBranches } from '@/app/queries'
import { formatDateTime, formatMoney, useCompany } from '@/shared/lib/format'
import { DataTable } from '@/shared/ui/DataTable'
import { ErrorNote, Figure, FilterSelect, Toolbar } from '@/shared/ui/Page'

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
