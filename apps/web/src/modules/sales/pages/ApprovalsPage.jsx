import { useState } from 'react'
import { formatDateTime, formatMoney, useCompany } from '@/shared/lib/format'
import { useDebounced } from '@/shared/lib/forms'
import { DataTable, nextSort, sortParam } from '@/shared/ui/DataTable'
import { ExportButtons, FilterSelect, PageHeader, SearchInput, Toolbar } from '@/shared/ui/Page'
import { APPROVAL_ACTIONS, DateRange, approvalLabel, useSalesQuery } from '../shared'

const LIMIT = 25

export default function ApprovalsPage() {
  const { data: company } = useCompany()
  const [q, setQ] = useState('')
  const [range, setRange] = useState({ from: '', to: '' })
  const [action, setAction] = useState('')
  const [sort, setSort] = useState({ key: 'at', dir: 'desc' })
  const [page, setPage] = useState(1)
  const search = useDebounced(q)
  const filters = { q: search, ...range, action }
  const list = useSalesQuery(['approvals', filters, sort, page], '/sales/approvals', { ...filters, sort: sortParam(sort), page, limit: LIMIT }, { placeholderData: (p) => p })
  const reset = (fn) => (v) => {
    fn(v)
    setPage(1)
  }

  return (
    <>
      <PageHeader description="Every manager approval given on the registers: price overrides, discounts, voids, returns and cash over/short sign-offs." />
      <Toolbar right={<ExportButtons path="/sales/approvals/export" query={filters} />}>
        <SearchInput value={q} onChange={reset(setQ)} placeholder="Search record, person or detail" />
        <DateRange {...range} onChange={reset(setRange)} />
        <FilterSelect label="Action" value={action} onChange={reset(setAction)} options={[{ value: '', label: 'All' }, ...APPROVAL_ACTIONS]} />
      </Toolbar>
      <DataTable
        columns={[
          { key: 'at', header: 'Date', sortable: true, cell: (a) => formatDateTime(a.at, company?.timezone) },
          { key: 'action', header: 'Action', cell: (a) => approvalLabel[a.action] ?? a.action },
          { key: 'record_no', header: 'Record', mono: true },
          { key: 'approver', header: 'Approved by', cell: (a) => a.approver.name },
          { key: 'cashier', header: 'Cashier', cell: (a) => a.cashier.name },
          { key: 'amount', header: 'Amount', sortable: true, align: 'right', cell: (a) => formatMoney(a.amount) },
          { key: 'detail', header: 'Detail' },
        ]}
        rows={list.data?.data}
        loading={list.isLoading}
        error={list.error}
        empty={search || range.from || range.to || action ? 'No approvals match these filters.' : 'No approvals recorded in this branch yet.'}
        sort={sort}
        onSort={(k) => setSort(nextSort(sort, k))}
        pagination={list.data && { page, limit: LIMIT, total: list.data.total, onPage: setPage }}
      />
    </>
  )
}
