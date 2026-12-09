import { useState } from 'react'
import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query'
import { useNavigate } from 'react-router'
import { CheckCheck } from 'lucide-react'
import { api } from '@/shared/api/client'
import { useBranches } from '@/app/queries'
import { useSession } from '@/shared/auth/session'
import { formatDateTime, useCompany } from '@/shared/lib/format'
import { Badge } from '@/shared/ui/Badge'
import { Button } from '@/shared/ui/Button'
import { DataTable } from '@/shared/ui/DataTable'
import { ErrorNote, FilterSelect, PageHeader, Toolbar } from '@/shared/ui/Page'

const LIMIT = 25

const kindLabel = {
  low_stock: 'Low stock',
  transfer_incoming: 'Incoming transfer',
  transfer_received: 'Transfer difference',
  register_stale: 'Register not syncing',
  sync_exception: 'Sync exception',
}

export default function NotificationsPage() {
  const navigate = useNavigate()
  const qc = useQueryClient()
  const setBranch = useSession((s) => s.setBranch)
  const { data: company } = useCompany()
  const { data: branches } = useBranches()
  const code = Object.fromEntries((branches?.data ?? []).map((b) => [b.id, b.code]))
  const [show, setShow] = useState('unread')
  const [page, setPage] = useState(1)
  const query = { unread: show === 'unread' ? 'true' : '', page, limit: LIMIT }
  const list = useQuery({ queryKey: ['notifications', query], queryFn: () => api('/org/notifications', { query }), placeholderData: (p) => p })
  const refresh = () => qc.invalidateQueries({ queryKey: ['notifications'] })
  const readAll = useMutation({ mutationFn: () => api('/org/notifications/read', { method: 'POST' }), onSuccess: refresh })
  const open = useMutation({
    mutationFn: (n) => (n.read ? null : api(`/org/notifications/${n.id}/read`, { method: 'POST' })),
    onSuccess: (_, n) => {
      refresh()
      // Links are branch pages: open them in the notification's branch.
      setBranch(n.branch_id)
      navigate(n.link)
    },
  })

  return (
    <>
      <PageHeader
        description="Alerts for the branches you work in: low stock, incoming transfers, registers that stopped syncing and sync exceptions. Opening one switches to its branch."
        actions={<Button icon={CheckCheck} loading={readAll.isPending} onClick={() => readAll.mutate()}>Mark all read</Button>}
      />
      <Toolbar>
        <FilterSelect
          label="Show"
          value={show}
          onChange={(v) => {
            setShow(v)
            setPage(1)
          }}
          options={[
            { value: 'unread', label: 'Unread' },
            { value: 'all', label: 'All' },
          ]}
        />
      </Toolbar>
      <ErrorNote error={readAll.error ?? open.error} />
      <DataTable
        columns={[
          { key: 'created_at', header: 'Time', width: 170, cell: (n) => formatDateTime(n.created_at, company?.timezone) },
          { key: 'branch', header: 'Branch', mono: true, width: 90, cell: (n) => code[n.branch_id] ?? '' },
          { key: 'kind', header: 'Type', width: 180, cell: (n) => <Badge tone={n.kind === 'low_stock' || n.kind === 'transfer_incoming' ? 'warning' : 'danger'}>{kindLabel[n.kind] ?? n.kind}</Badge> },
          {
            key: 'title',
            header: 'Notification',
            cell: (n) => (
              <div className="py-1.5">
                <p className={n.read ? 'text-ink-secondary' : 'font-medium'}>{n.title}</p>
                <p className="text-xs text-ink-muted">{n.body}</p>
              </div>
            ),
          },
        ]}
        rows={list.data?.data}
        loading={list.isLoading}
        error={list.error}
        empty={show === 'unread' ? 'No unread notifications.' : 'No notifications in the last 90 days.'}
        pagination={list.data && { page, limit: LIMIT, total: list.data.total, onPage: setPage }}
        onRowClick={(n) => open.mutate(n)}
      />
    </>
  )
}
