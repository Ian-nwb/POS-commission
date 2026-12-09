import { useState } from 'react'
import { useMutation, useQueryClient } from '@tanstack/react-query'
import { useNavigate } from 'react-router'
import { api } from '@/shared/api/client'
import { useSession } from '@/shared/auth/session'
import { formatDateTime, useCompany } from '@/shared/lib/format'
import { useDebounced } from '@/shared/lib/forms'
import { StatusBadge } from '@/shared/ui/Badge'
import { Button } from '@/shared/ui/Button'
import { DataTable } from '@/shared/ui/DataTable'
import { Textarea } from '@/shared/ui/form'
import { Drawer } from '@/shared/ui/Overlay'
import { ErrorNote, Facts, FilterSelect, PageHeader, SearchInput, Toolbar } from '@/shared/ui/Page'
import { EXCEPTION_CODES, exceptionLabel, recordLabel, useRegisterNames, useSalesQuery } from '../shared'

const LIMIT = 25

export default function ExceptionsPage() {
  const { data: company } = useCompany()
  const registers = useRegisterNames()
  const [q, setQ] = useState('')
  const [status, setStatus] = useState('open')
  const [code, setCode] = useState('')
  const [page, setPage] = useState(1)
  const [open, setOpen] = useState(null)
  const search = useDebounced(q)
  const filters = { q: search, status, code }
  const list = useSalesQuery(['exceptions', filters, page], '/sales/exceptions', { ...filters, page, limit: LIMIT }, { placeholderData: (p) => p })
  const reset = (fn) => (v) => {
    fn(v)
    setPage(1)
  }

  return (
    <>
      <PageHeader description="Records from the registers that didn't check out on the server. They were saved as the register sent them; review each one with the cashier and resolve it with a note." />
      <Toolbar>
        <SearchInput value={q} onChange={reset(setQ)} placeholder="Search record number or detail" />
        <FilterSelect label="Status" value={status} onChange={reset(setStatus)} options={[{ value: 'open', label: 'Open' }, { value: 'resolved', label: 'Resolved' }, { value: '', label: 'All' }]} />
        <FilterSelect label="Problem" value={code} onChange={reset(setCode)} options={[{ value: '', label: 'All' }, ...EXCEPTION_CODES]} />
      </Toolbar>
      <DataTable
        columns={[
          { key: 'created_at', header: 'Received', cell: (e) => formatDateTime(e.created_at, company?.timezone) },
          { key: 'code', header: 'Problem', cell: (e) => exceptionLabel[e.code] ?? e.code },
          { key: 'record_type', header: 'Record', cell: (e) => recordLabel[e.record_type] ?? e.record_type },
          { key: 'record_no', header: 'Number', mono: true },
          { key: 'register_id', header: 'Register', cell: (e) => registers[e.register_id] ?? '' },
          { key: 'details', header: 'Details', cell: (e) => <span className="line-clamp-1">{e.details?.join('; ') || e.message}</span> },
          { key: 'status', header: 'Status', cell: (e) => <StatusBadge status={e.status} /> },
        ]}
        rows={list.data?.data}
        loading={list.isLoading}
        error={list.error}
        empty={status === 'open' && !search && !code ? 'No open sync exceptions. Every synced record checked out.' : 'No sync exceptions match these filters.'}
        pagination={list.data && { page, limit: LIMIT, total: list.data.total, onPage: setPage }}
        onRowClick={(e) => setOpen(e)}
      />
      {open && <ExceptionDrawer exception={open} register={registers[open.register_id]} onClose={() => setOpen(null)} />}
    </>
  )
}

function ExceptionDrawer({ exception: e, register, onClose }) {
  const navigate = useNavigate()
  const branchId = useSession((s) => s.branchId)
  const { data: company } = useCompany()
  const tz = company?.timezone
  const qc = useQueryClient()
  const [note, setNote] = useState('')
  const resolve = useMutation({
    mutationFn: () => api(`/sales/exceptions/${e.id}/resolve`, { method: 'POST', body: { note } }),
    onSuccess: () => {
      qc.invalidateQueries({ queryKey: ['sales', branchId] })
      onClose()
    },
  })
  const isOpen = e.status === 'open'
  return (
    <Drawer
      open
      width={640}
      title={exceptionLabel[e.code] ?? e.code}
      onClose={onClose}
      footer={
        isOpen && (
          <>
            <Button onClick={onClose}>Cancel</Button>
            <Button variant="primary" loading={resolve.isPending} onClick={() => resolve.mutate()}>Resolve exception</Button>
          </>
        )
      }
    >
      <div className="flex flex-col gap-5">
        <p className="text-sm">{e.message}</p>
        <Facts
          items={[
            ['Record', `${recordLabel[e.record_type] ?? e.record_type} ${e.record_no}`.trim()],
            ['Register', register],
            ['Received', formatDateTime(e.created_at, tz)],
            ['Status', <StatusBadge key="s" status={e.status} />],
            e.resolved_by && ['Resolved', `${formatDateTime(e.resolved_at, tz)} by ${e.resolved_by.name}`],
          ]}
        />
        {e.details?.length > 0 && (
          <section>
            <h3 className="mb-1.5 text-[13px] font-medium text-ink-secondary">Details</h3>
            <ul className="flex list-disc flex-col gap-1 pl-5 text-sm">
              {e.details.map((d, i) => (
                <li key={i}>{d}</li>
              ))}
            </ul>
          </section>
        )}
        {e.record_type === 'sale' && e.code !== 'invalid_record' && (
          <div>
            <Button onClick={() => navigate(`/sales/history/${e.record_id}`)}>Open sale</Button>
          </div>
        )}
        {e.raw_payload && (
          <section>
            <h3 className="mb-1.5 text-[13px] font-medium text-ink-secondary">Record as received</h3>
            <pre className="max-h-64 overflow-auto rounded-sm border border-border bg-surface-muted p-3 font-mono text-xs whitespace-pre-wrap">{e.raw_payload}</pre>
          </section>
        )}
        {e.note && !isOpen && (
          <section>
            <h3 className="mb-1.5 text-[13px] font-medium text-ink-secondary">Resolution note</h3>
            <p className="text-sm">{e.note}</p>
          </section>
        )}
        {isOpen && (
          <>
            <Textarea
              label="Resolution note"
              hint="What was checked and what was done, e.g. price tag was outdated, cashier briefed."
              value={note}
              error={resolve.error?.fields?.note}
              onChange={(ev) => setNote(ev.target.value)}
            />
            <ErrorNote error={resolve.error && !resolve.error.fields?.note ? resolve.error : null} />
          </>
        )}
      </div>
    </Drawer>
  )
}
