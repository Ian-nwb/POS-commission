import { useState } from 'react'
import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query'
import { useParams } from 'react-router'
import { FileDown, HandCoins, Pencil } from 'lucide-react'
import { api, download } from '@/shared/api/client'
import { useCan } from '@/shared/auth/session'
import { formatDateTime, formatMoney, parseMoney, useCompany } from '@/shared/lib/format'
import { Badge } from '@/shared/ui/Badge'
import { Button } from '@/shared/ui/Button'
import { DataTable } from '@/shared/ui/DataTable'
import { Input, Select } from '@/shared/ui/form'
import { Drawer } from '@/shared/ui/Overlay'
import { ErrorNote, Facts, PageHeader, Panel } from '@/shared/ui/Page'
import { PERM } from '../perms'
import { CustomerDrawer } from './CustomerForm'
import { Balance } from './CustomersPage'

const LIMIT = 25
const TYPE = { charge: 'Charge', void: 'Void', return: 'Return', payment: 'Payment' }

export default function CustomerPage() {
  const { id } = useParams()
  const { data: company } = useCompany()
  const canManage = useCan(PERM.manage)
  const canPay = useCan(PERM.payments)
  const [page, setPage] = useState(1)
  const [drawer, setDrawer] = useState(null) // 'edit' | 'pay'
  const doc = useQuery({ queryKey: ['customers', 'one', id], queryFn: () => api(`/customers/${id}`) })
  const entries = useQuery({
    queryKey: ['customers', 'entries', id, page],
    queryFn: () => api(`/customers/${id}/entries`, { query: { page, limit: LIMIT } }),
    placeholderData: (p) => p,
  })
  const pdf = useMutation({ mutationFn: () => download(`/customers/${id}/statement`) })
  const c = doc.data
  if (doc.error) return <ErrorNote error={doc.error} />
  if (!c) return null
  const tz = company?.timezone
  const available = c.credit_limit - c.balance

  return (
    <>
      <PageHeader
        description={
          <span className="flex items-center gap-2">
            {c.name} {!c.active && <Badge>Inactive</Badge>}
          </span>
        }
        actions={
          <>
            <Button icon={FileDown} loading={pdf.isPending} onClick={() => pdf.mutate()}>Statement PDF</Button>
            {canManage && <Button icon={Pencil} onClick={() => setDrawer('edit')}>Edit</Button>}
            {canPay && <Button variant="primary" icon={HandCoins} onClick={() => setDrawer('pay')}>Record payment</Button>}
          </>
        }
      />
      <div className="flex flex-col gap-4">
        <ErrorNote error={pdf.error} />
        <Panel>
          <Facts
            items={[
              ['Balance', <Balance key="b" c={c} />],
              ['Credit limit', c.credit_limit ? formatMoney(c.credit_limit) : 'No credit'],
              ['Credit left', c.credit_limit ? formatMoney(Math.max(available, 0)) : '–'],
              ['Phone', c.phone],
              ['Email', c.email],
              ['Tax ID', c.tax_id],
              ['Address', c.address],
              c.note && ['Note', c.note],
            ]}
          />
        </Panel>
        <section>
          <h2 className="mb-2 text-[15px] font-semibold">Statement</h2>
          <DataTable
            columns={[
              { key: 'at', header: 'Date', cell: (e) => formatDateTime(e.at, tz) },
              { key: 'type', header: 'Type', cell: (e) => TYPE[e.type] },
              { key: 'ref_no', header: 'Document', mono: true },
              { key: 'details', header: 'Details', cell: (e) => [e.method, e.reference, e.note, e.user_name && `by ${e.user_name}`].filter(Boolean).join(' · ') },
              { key: 'charge', header: 'Charges', align: 'right', cell: (e) => (e.amount > 0 ? formatMoney(e.amount) : '') },
              { key: 'credit', header: 'Payments and credits', align: 'right', cell: (e) => (e.amount < 0 ? formatMoney(-e.amount) : '') },
              { key: 'balance_after', header: 'Balance', align: 'right', cell: (e) => formatMoney(e.balance_after) },
            ]}
            rows={entries.data?.data}
            rowKey={(e) => e.id}
            loading={entries.isLoading}
            error={entries.error}
            empty="Nothing charged or paid yet."
            pagination={entries.data && { page, limit: LIMIT, total: entries.data.total, onPage: setPage }}
          />
          <p className="mt-2 text-xs text-ink-muted">
            Charges come from sales charged to this account at the registers; voids and returns credit them back. Balance is after each entry, in date order.
          </p>
        </section>
      </div>
      {drawer === 'edit' && <CustomerDrawer customer={c} onClose={() => setDrawer(null)} />}
      {drawer === 'pay' && <PaymentDrawer customer={c} onClose={() => setDrawer(null)} />}
    </>
  )
}

function PaymentDrawer({ customer: c, onClose }) {
  const qc = useQueryClient()
  const methods = useQuery({ queryKey: ['org', 'payment-methods'], queryFn: () => api('/org/payment-methods') })
  const options = (methods.data?.data ?? []).filter((m) => m.active && m.kind !== 'account')
  const [v, setV] = useState({ amount: '', method_id: '', reference: '', note: '' })
  const method = options.find((m) => m.id === v.method_id)
  const amount = parseMoney(v.amount)
  const save = useMutation({
    mutationFn: () => api(`/customers/${c.id}/payments`, { method: 'POST', body: { ...v, amount } }),
    onSuccess: () => {
      qc.invalidateQueries({ queryKey: ['customers'] })
      onClose()
    },
  })
  const errors = save.error?.fields ?? {}
  const submit = (e) => {
    e?.preventDefault()
    if (amount > 0) save.mutate()
  }
  return (
    <Drawer
      open
      title={`Record payment from ${c.name}`}
      onClose={onClose}
      footer={
        <>
          <Button onClick={onClose}>Cancel</Button>
          <Button variant="primary" loading={save.isPending} disabled={!(amount > 0)} onClick={submit}>Record payment</Button>
        </>
      }
    >
      <form onSubmit={submit} className="flex flex-col gap-4">
        <ErrorNote error={save.error && !Object.keys(errors).length ? save.error : null} />
        <p className="text-sm text-ink-secondary">
          Owes <span className="tabular font-semibold text-ink">{formatMoney(c.balance)}</span>. The payment is recorded in the branch selected at the top of the page.
        </p>
        <div className="grid grid-cols-2 gap-4">
          <Input label="Amount" inputMode="decimal" autoFocus value={v.amount} error={errors.amount} onChange={(e) => setV({ ...v, amount: e.target.value })} />
          <Select
            label="Paid by"
            value={v.method_id}
            error={errors.method_id}
            onChange={(e) => setV({ ...v, method_id: e.target.value })}
            options={[{ value: '', label: 'Choose a method' }, ...options.map((m) => ({ value: m.id, label: m.name }))]}
          />
        </div>
        <Input
          label="Reference"
          optional={!method?.requires_reference}
          hint="Check, deposit slip or transaction number."
          value={v.reference}
          error={errors.reference}
          onChange={(e) => setV({ ...v, reference: e.target.value })}
        />
        <Input label="Note" optional value={v.note} error={errors.note} onChange={(e) => setV({ ...v, note: e.target.value })} />
        <button type="submit" hidden />
      </form>
    </Drawer>
  )
}
