import { useQuery } from '@tanstack/react-query'
import { api } from '@/shared/api/client'
import { formatMoney } from '@/shared/lib/format'
import { DataTable } from '@/shared/ui/DataTable'
import { Figure, PageHeader } from '@/shared/ui/Page'

// Company-wide: every branch the user can access, whatever branch is selected.
export default function ValuationPage() {
  const list = useQuery({ queryKey: ['inventory', 'valuation'], queryFn: () => api('/inventory/valuation') })
  const rows = list.data?.data ?? []
  const total = rows.reduce((n, r) => n + r.value, 0)
  const transit = rows.reduce((n, r) => n + r.in_transit_value, 0)

  return (
    <>
      <PageHeader description="Stock on hand at average cost, per branch, for every branch you can access. Stock in transit is valued at the cost it was sent with. Products below zero are left out of the value." />
      <div className="mb-4 grid max-w-3xl grid-cols-3 gap-4">
        <Figure label="Stock on hand" value={formatMoney(total)} />
        <Figure label="In transit" value={formatMoney(transit)} />
        <Figure label="Total" value={formatMoney(total + transit)} />
      </div>
      <DataTable
        columns={[
          { key: 'branch_code', header: 'Code', mono: true, width: 100 },
          { key: 'branch_name', header: 'Branch' },
          { key: 'products', header: 'Products in stock', align: 'right' },
          { key: 'negative', header: 'Below zero', align: 'right', cell: (r) => (r.negative ? <span className="text-danger">{r.negative}</span> : '') },
          { key: 'in_transit_value', header: 'Incoming in transit', align: 'right', cell: (r) => (r.in_transit_value ? formatMoney(r.in_transit_value) : '') },
          { key: 'value', header: 'Value on hand', align: 'right', cell: (r) => formatMoney(r.value) },
        ]}
        rows={list.data?.data}
        rowKey={(r) => r.branch_id}
        loading={list.isLoading}
        error={list.error}
        empty="No stock in any branch yet."
      />
    </>
  )
}
