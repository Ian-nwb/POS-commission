import { useState } from 'react'
import { useMutation } from '@tanstack/react-query'
import { useNavigate } from 'react-router'
import { FileDown } from 'lucide-react'
import { download } from '@/shared/api/client'
import { formatDateTime, formatMoney, useCompany } from '@/shared/lib/format'
import { StatusBadge } from '@/shared/ui/Badge'
import { Button } from '@/shared/ui/Button'
import { DataTable } from '@/shared/ui/DataTable'
import { ErrorNote, PageHeader, Toolbar } from '@/shared/ui/Page'
import { PlainTable, signedMoney, today, useSalesQuery } from '../shared'

export default function DaySummaryPage() {
  const { data: company } = useCompany()
  const tz = company?.timezone
  const [date, setDate] = useState(() => today(tz))
  const navigate = useNavigate()
  const day = useSalesQuery(['day', date], '/sales/day-summary', { date }, { enabled: !!date, placeholderData: (p) => p })
  const pdf = useMutation({ mutationFn: () => download('/sales/day-summary/pdf', { date }) })
  const d = day.data
  const money = (v) => (v == null ? '' : formatMoney(v))

  return (
    <>
      <PageHeader
        description="Every shift opened on the business date in this branch, with totals by payment method."
        actions={<Button icon={FileDown} disabled={!d} loading={pdf.isPending} onClick={() => pdf.mutate()}>Download PDF</Button>}
      />
      <Toolbar>
        <label className="flex items-center gap-2 text-[13px] text-ink-secondary">
          Business date
          <input type="date" value={date} onChange={(e) => setDate(e.target.value)} className="h-8 rounded-sm border border-border-strong bg-surface px-2 text-sm text-ink" />
        </label>
      </Toolbar>
      <ErrorNote error={pdf.error} />
      {d && d.open_shifts > 0 && (
        <p className="mb-3 text-sm text-warning">
          {d.open_shifts === 1 ? '1 shift is' : `${d.open_shifts} shifts are`} still open. Totals can change until every shift is closed and synced.
        </p>
      )}
      <div className="flex flex-col gap-4">
        <DataTable
          columns={[
            { key: 'register', header: 'Register' },
            { key: 'cashier', header: 'Cashier' },
            { key: 'opened_at', header: 'Opened', cell: (s) => formatDateTime(s.opened_at, tz) },
            { key: 'closed_at', header: 'Closed', cell: (s) => (s.closed_at ? formatDateTime(s.closed_at, tz) : <StatusBadge status="open" />) },
            { key: 'net_sales', header: 'Net sales', align: 'right', cell: (s) => money(s.net_sales) },
            { key: 'expected_cash', header: 'Expected cash', align: 'right', cell: (s) => money(s.expected_cash) },
            { key: 'counted_cash', header: 'Counted', align: 'right', cell: (s) => money(s.counted_cash) },
            { key: 'over_short', header: 'Over/short', align: 'right', cell: (s) => (s.over_short == null ? '' : signedMoney(s.over_short)) },
          ]}
          rows={d?.shifts}
          rowKey={(s) => s.shift_id}
          loading={day.isLoading}
          error={day.error}
          empty="No shifts were opened in this branch on this date."
          onRowClick={(s) => navigate(`/sales/shifts/${s.shift_id}`)}
        />
        {d && d.shifts.length > 0 && (
          <div className="grid grid-cols-2 items-start gap-4">
            <PlainTable
              columns={[
                { key: 'label', header: 'Item' },
                { key: 'count', header: 'Count', align: 'right', width: 90 },
                { key: 'amount', header: 'Amount', align: 'right', width: 150 },
              ]}
              rows={[
                { label: 'Net sales', count: d.sales_count, amount: formatMoney(d.net_sales), strong: true },
                { label: 'Tax included', amount: formatMoney(d.tax) },
                { label: 'Discounts', amount: formatMoney(d.discounts) },
                { label: 'Voided sales', count: d.void_count, amount: formatMoney(d.void_total) },
                { label: 'Returns', count: d.return_count, amount: formatMoney(-d.refund_total) },
                { label: 'Over/short of closed shifts', amount: signedMoney(d.over_short), strong: true },
              ]}
            />
            <PlainTable
              columns={[
                { key: 'name', header: 'Payment method' },
                { key: 'count', header: 'Count', align: 'right', width: 90 },
                { key: 'amount', header: 'Amount', align: 'right', width: 150, cell: (p) => formatMoney(p.amount) },
              ]}
              rows={d.payments}
              empty="No payments."
            />
          </div>
        )}
      </div>
    </>
  )
}
