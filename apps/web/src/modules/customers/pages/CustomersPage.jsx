import { useState } from 'react'
import { useQuery } from '@tanstack/react-query'
import { useNavigate } from 'react-router'
import { Plus } from 'lucide-react'
import { api } from '@/shared/api/client'
import { useCan } from '@/shared/auth/session'
import { formatMoney } from '@/shared/lib/format'
import { useDebounced } from '@/shared/lib/forms'
import { Badge } from '@/shared/ui/Badge'
import { Button } from '@/shared/ui/Button'
import { DataTable, nextSort, sortParam } from '@/shared/ui/DataTable'
import { FilterSelect, PageHeader, SearchInput, Toolbar } from '@/shared/ui/Page'
import { PERM } from '../perms'
import { CustomerDrawer } from './CustomerForm'

const LIMIT = 25

export default function CustomersPage() {
  const navigate = useNavigate()
  const canManage = useCan(PERM.manage)
  const [q, setQ] = useState('')
  const [owing, setOwing] = useState('')
  const [sort, setSort] = useState({ key: 'name', dir: 'asc' })
  const [page, setPage] = useState(1)
  const [creating, setCreating] = useState(false)
  const search = useDebounced(q)
  const query = { q: search, owing, sort: sortParam(sort), page, limit: LIMIT }
  const list = useQuery({ queryKey: ['customers', 'list', query], queryFn: () => api('/customers', { query }), placeholderData: (p) => p })

  const columns = [
    { key: 'name', header: 'Name', sortable: true, cell: (c) => <span className="font-medium">{c.name}</span> },
    { key: 'phone', header: 'Phone' },
    { key: 'credit_limit', header: 'Credit limit', sortable: true, align: 'right', cell: (c) => (c.credit_limit ? formatMoney(c.credit_limit) : <span className="text-ink-muted">No credit</span>) },
    { key: 'balance', header: 'Balance', sortable: true, align: 'right', cell: (c) => <Balance c={c} /> },
    { key: 'active', header: 'Status', cell: (c) => (c.active ? <Badge tone="accent">Active</Badge> : <Badge>Inactive</Badge>) },
  ]

  return (
    <>
      <PageHeader
        description="Customers who buy on credit, such as contractors. Registers can charge sales to these accounts up to each credit limit."
        actions={canManage && <Button variant="primary" icon={Plus} onClick={() => setCreating(true)}>New customer</Button>}
      />
      <Toolbar>
        <SearchInput
          value={q}
          onChange={(v) => {
            setQ(v)
            setPage(1)
          }}
          placeholder="Search name, phone or tax ID"
        />
        <FilterSelect
          label="Show"
          value={owing}
          onChange={(v) => {
            setOwing(v)
            setPage(1)
          }}
          options={[
            { value: '', label: 'All customers' },
            { value: 'true', label: 'With a balance' },
          ]}
        />
      </Toolbar>
      <DataTable
        columns={columns}
        rows={list.data?.data}
        loading={list.isLoading}
        error={list.error}
        empty={search || owing ? 'No customers match these filters.' : 'No customer accounts yet.'}
        sort={sort}
        onSort={(k) => setSort(nextSort(sort, k))}
        pagination={list.data && { page, limit: LIMIT, total: list.data.total, onPage: setPage }}
        onRowClick={(c) => navigate(`/customers/${c.id}`)}
      />
      {creating && <CustomerDrawer onClose={() => setCreating(false)} onSaved={(c) => navigate(`/customers/${c.id}`)} />}
    </>
  )
}

// Balance shows what is owed, flagged when it is over the limit; a negative balance is credit.
export function Balance({ c }) {
  if (c.balance < 0) return <span className="tabular">{formatMoney(-c.balance)} credit</span>
  return (
    <span className="inline-flex items-center gap-2">
      {c.balance > c.credit_limit && <Badge tone="danger">Over limit</Badge>}
      <span className="tabular">{formatMoney(c.balance)}</span>
    </span>
  )
}
