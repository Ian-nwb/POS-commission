import { useNavigate } from 'react-router'
import { formatDateTime, formatMoney, formatQty, useCompany } from '@/shared/lib/format'
import { useCan } from '@/shared/auth/session'
import { Button } from '@/shared/ui/Button'
import { DataTable } from '@/shared/ui/DataTable'
import { ExportButtons, PageHeader, Toolbar } from '@/shared/ui/Page'
import { PERM } from '../perms'
import { useBranchQuery } from '../shared'
import { stockBadge } from './StockPage'

export default function ReorderPage() {
  const navigate = useNavigate()
  const canReceive = useCan(PERM.stockIn)
  const { data: company } = useCompany()
  const list = useBranchQuery(['reorder'], '/inventory/reorder')

  const columns = [
    { key: 'sku', header: 'SKU', mono: true, width: 140 },
    { key: 'name', header: 'Product', cell: (r) => <span className="font-medium">{r.name}</span> },
    { key: 'qty', header: 'On hand', align: 'right', cell: (r) => `${formatQty(r.qty)} ${r.unit}` },
    { key: 'reorder_point', header: 'Reorder at', align: 'right', cell: (r) => formatQty(r.reorder_point) },
    { key: 'suggested', header: 'Suggested order', align: 'right', cell: (r) => <span className="font-medium">{formatQty(r.suggested)}</span> },
    { key: 'last_cost', header: 'Last cost', align: 'right', cell: (r) => (r.last_cost == null ? '' : formatMoney(r.last_cost)) },
    { key: 'last_supplier', header: 'Last supplier' },
    { key: 'last_received', header: 'Last received', cell: (r) => formatDateTime(r.last_received, company?.timezone) },
    { key: 'state', header: '', width: 90, cell: stockBadge },
  ]

  return (
    <>
      <PageHeader
        description="Products at or below their reorder point in this branch. Suggested order is the usual order quantity, or enough to get back to the reorder point."
        actions={canReceive && <Button onClick={() => navigate('/inventory/stock-ins/new')}>New stock in</Button>}
      />
      <Toolbar right={<ExportButtons path="/inventory/reorder/export" />} />
      <DataTable
        columns={columns}
        rows={list.data?.data}
        rowKey={(r) => r.product_id}
        loading={list.isLoading}
        error={list.error}
        empty="Nothing to reorder. Set a reorder point on a product's stock card to track it here."
      />
    </>
  )
}
