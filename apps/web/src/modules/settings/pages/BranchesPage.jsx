import { useCan } from '@/shared/auth/session'
import { StatusBadge } from '@/shared/ui/Badge'
import { Input, Select, Textarea } from '@/shared/ui/form'
import { ExportButtons } from '@/shared/ui/Page'
import { useCompany } from '@/shared/lib/format'
import { CrudPage } from '@/shared/ui/CrudPage'
import { PERM } from '../perms'
import { TIMEZONES } from './timezones'

const columns = [
  { key: 'code', header: 'Code', sortable: true, mono: true, width: 90 },
  { key: 'name', header: 'Name', sortable: true },
  { key: 'address', header: 'Address', cell: (b) => <span className="text-ink-secondary">{b.address}</span> },
  { key: 'phone', header: 'Phone' },
  { key: 'timezone', header: 'Timezone', sortable: true },
  { key: 'status', header: 'Status', sortable: true, cell: (b) => <StatusBadge status={b.status} /> },
]

export default function BranchesPage() {
  const canManage = useCan(PERM.branches)
  const { data: company } = useCompany()
  return (
    <CrudPage
      queryKey={['org', 'branches', 'all']}
      invalidateKey={['org', 'branches']}
      path="/org/branches"
      listQuery={{ status: 'all' }}
      description="Stores and warehouses. Stock, sales and registers belong to a branch."
      columns={columns}
      defaultSort={{ key: 'name', dir: 'asc' }}
      empty="No branches yet. Add your first branch to start setting up registers and staff."
      noun="branch"
      canManage={canManage}
      toolbarRight={<ExportButtons path="/org/branches/export" />}
      initial={(b) => b ?? { code: '', name: '', address: '', phone: '', timezone: company?.timezone ?? 'UTC', status: 'active' }}
      toBody={(v, isNew) => ({ ...(isNew ? { code: v.code } : { status: v.status }), name: v.name, address: v.address, phone: v.phone, timezone: v.timezone })}
      Form={BranchForm}
    />
  )
}

function BranchForm({ value: v, set, errors, isNew }) {
  return (
    <>
      <div className="grid grid-cols-[120px_1fr] gap-4">
        <Input
          label="Code"
          hint={isNew ? '2–6 letters or digits.' : 'Can’t be changed.'}
          maxLength={6}
          disabled={!isNew}
          value={v.code}
          error={errors.code}
          onChange={(e) => set({ code: e.target.value.toUpperCase() })}
        />
        <Input label="Name" placeholder="e.g. Makati" value={v.name} error={errors.name} onChange={(e) => set({ name: e.target.value })} />
      </div>
      <Textarea label="Address" optional rows={2} value={v.address} error={errors.address} onChange={(e) => set({ address: e.target.value })} />
      <Input label="Phone" optional value={v.phone} error={errors.phone} onChange={(e) => set({ phone: e.target.value })} />
      <Select
        label="Timezone"
        hint="Receipts and reports for this branch use this timezone."
        value={v.timezone}
        error={errors.timezone}
        options={TIMEZONES.map((t) => ({ value: t, label: t }))}
        onChange={(e) => set({ timezone: e.target.value })}
      />
      {!isNew && (
        <Select
          label="Status"
          hint="Archived branches are hidden and can't be assigned to users."
          value={v.status}
          options={[{ value: 'active', label: 'Active' }, { value: 'archived', label: 'Archived' }]}
          onChange={(e) => set({ status: e.target.value })}
        />
      )}
    </>
  )
}
