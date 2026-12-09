import { useId, useState } from 'react'
import { useMutation, useQueryClient } from '@tanstack/react-query'
import { Ban, Upload } from 'lucide-react'
import { api } from '@/shared/api/client'
import { useBranchQuery } from '@/shared/api/branch'
import { useSession } from '@/shared/auth/session'
import { formatDateTime, useCompany } from '@/shared/lib/format'
import { Badge } from '@/shared/ui/Badge'
import { Button } from '@/shared/ui/Button'
import { DataTable } from '@/shared/ui/DataTable'
import { Input } from '@/shared/ui/form'
import { Modal } from '@/shared/ui/Overlay'
import { ErrorNote, PageHeader } from '@/shared/ui/Page'

function syncState(r) {
  if (!r.device) return <Badge>Not set up</Badge>
  if (!r.device.last_push_at && !r.device.last_pull_at) return <Badge tone="accent">Waiting for first sync</Badge>
  if (r.device.pending > 0 && r.stale) return <Badge tone="danger">{r.device.pending} not synced</Badge>
  if (r.stale) return <Badge tone="warning">Not syncing</Badge>
  if (r.device.pending > 0) return <Badge tone="warning">{r.device.pending} waiting</Badge>
  return <Badge tone="success">Synced</Badge>
}

export default function RegistersPage() {
  const { data: company } = useCompany()
  const tz = company?.timezone
  const regs = useBranchQuery('possync', ['registers'], '/possync/registers', undefined, { refetchInterval: 30_000 })
  const [revoke, setRevoke] = useState(null)
  const [importing, setImporting] = useState(false)
  const lastSync = (d) => {
    const t = [d?.last_push_at, d?.last_pull_at].filter(Boolean).sort().at(-1)
    return t ? formatDateTime(t, tz) : ''
  }

  return (
    <>
      <PageHeader
        description="Counter PCs set up as registers in this branch, and how recently each one synced. Registers that haven't synced for 4 hours are flagged. To set up a PC, open /pos on it and sign in as a manager."
        actions={<Button icon={Upload} onClick={() => setImporting(true)}>Import emergency export</Button>}
      />
      <DataTable
        columns={[
          { key: 'code', header: 'Register', cell: (r) => `${r.register.name} (${r.register.code})` },
          { key: 'device', header: 'Device', cell: (r) => r.device?.name ?? <span className="text-ink-muted">None</span> },
          { key: 'sync', header: 'Sync', cell: syncState },
          { key: 'last', header: 'Last sync', cell: (r) => lastSync(r.device) },
          { key: 'shift', header: 'Open shift', cell: (r) => (r.open_shift ? `${r.open_shift.cashier_name} since ${formatDateTime(r.open_shift.opened_at, tz)}` : '') },
          { key: 'version', header: 'App version', mono: true, cell: (r) => r.device?.app_version },
          {
            key: 'storage',
            header: 'Storage',
            cell: (r) => r.device?.persisted === false && <Badge tone="warning">Not persistent</Badge>,
          },
          {
            key: 'actions',
            header: '',
            align: 'right',
            cell: (r) => r.device && <Button size="sm" variant="danger-ghost" icon={Ban} onClick={() => setRevoke(r)}>Revoke</Button>,
          },
        ]}
        rows={regs.data?.data}
        rowKey={(r) => r.register.id}
        loading={regs.isLoading}
        error={regs.error}
        empty="This branch has no registers. Add one in Settings, Branches."
      />
      {revoke && <RevokeModal row={revoke} onClose={() => setRevoke(null)} />}
      {importing && <ImportExportModal onClose={() => setImporting(false)} />}
    </>
  )
}

function useRefresh() {
  const branchId = useSession((s) => s.branchId)
  const qc = useQueryClient()
  return () => qc.invalidateQueries({ queryKey: ['possync', branchId] })
}

function RevokeModal({ row, onClose }) {
  const refresh = useRefresh()
  const m = useMutation({
    mutationFn: () => api(`/possync/devices/${row.device.id}/revoke`, { method: 'POST' }),
    onSuccess: () => {
      refresh()
      onClose()
    },
  })
  const pending = row.device.pending
  return (
    <Modal
      open
      title={`Revoke ${row.device.name}?`}
      onClose={onClose}
      footer={
        <>
          <Button onClick={onClose}>Cancel</Button>
          <Button variant="danger" loading={m.isPending} onClick={() => m.mutate()}>Revoke device</Button>
        </>
      }
    >
      <div className="flex flex-col gap-3 text-sm">
        <p>The PC stops syncing as register {row.register.code} immediately. Use this for a lost, replaced or stolen PC.</p>
        {pending > 0 && (
          <p className="text-danger">
            It last reported {pending} records not yet synced. Download an emergency export on the PC first if you still have it, then import it here.
          </p>
        )}
        <ErrorNote error={m.error} />
      </div>
    </Modal>
  )
}

function ImportExportModal({ onClose }) {
  const id = useId()
  const branchId = useSession((s) => s.branchId)
  const qc = useQueryClient()
  const [file, setFile] = useState(null)
  const m = useMutation({
    mutationFn: () => {
      const body = new FormData()
      body.append('file', file)
      return api('/possync/import', { method: 'POST', body })
    },
    onSuccess: () => qc.invalidateQueries({ queryKey: ['sales', branchId] }),
  })
  const r = m.data
  return (
    <Modal
      open
      title="Import emergency export"
      onClose={onClose}
      footer={
        r ? (
          <Button variant="primary" onClick={onClose}>Done</Button>
        ) : (
          <>
            <Button onClick={onClose}>Cancel</Button>
            <Button variant="primary" disabled={!file} loading={m.isPending} onClick={() => m.mutate()}>Import file</Button>
          </>
        )
      }
    >
      {r ? (
        <div className="flex flex-col gap-2 text-sm">
          <p>
            {r.accepted} records added, {r.duplicate} were already on the server.
          </p>
          {r.retry > 0 && <p className="text-warning">{r.retry} records depend on records that aren't on the server yet. Import the remaining exports from this register, then import this file again.</p>}
          <p className="text-ink-secondary">Records that didn't check out are in Sync exceptions.</p>
        </div>
      ) : (
        <div className="flex flex-col gap-3">
          <p className="text-sm text-ink-secondary">
            Upload the file a register downloads when it can't sync. It is checked against the register it came from, and records already on the server are skipped, so importing twice is safe.
          </p>
          <div className="flex flex-col gap-1.5">
            <label htmlFor={id} className="text-[13px] font-medium text-ink-secondary">Export file</label>
            <input
              id={id}
              type="file"
              accept=".json,application/json"
              onChange={(e) => {
                setFile(e.target.files?.[0] ?? null)
                m.reset()
              }}
              className="text-sm file:mr-3 file:h-8 file:rounded-sm file:border file:border-border-strong file:bg-surface file:px-3 file:text-sm file:text-ink"
            />
          </div>
          <ErrorNote error={m.error && (m.error.fields?.file ? new Error(m.error.fields.file) : m.error)} />
        </div>
      )}
    </Modal>
  )
}
