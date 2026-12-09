import { useCan, useSession } from '@/shared/auth/session'
import { StatusBadge } from '@/shared/ui/Badge'
import { Input, Select } from '@/shared/ui/form'
import { useBranches } from '@/app/queries'
import { CrudPage } from '@/shared/ui/CrudPage'
import { PERM } from '../perms'

const columns = [
  { key: 'code', header: 'Code', sortable: true, mono: true, width: 90 },
  { key: 'name', header: 'Name', sortable: true },
  { key: 'status', header: 'Status', sortable: true, cell: (r) => <StatusBadge status={r.status} /> },
]

export default function RegistersPage() {
  const canManage = useCan(PERM.registers)
  const branchId = useSession((s) => s.branchId)
  const { data: branches } = useBranches()
  const branch = branches?.data.find((b) => b.id === branchId)

  if (!branchId) return <p className="text-sm text-ink-secondary">Create a branch first. Registers belong to a branch.</p>
  return (
    <CrudPage
      key={branchId}
      queryKey={['org', 'registers', branchId]}
      path="/org/registers"
      description={`Checkout counters at ${branch?.name ?? 'this branch'}. Switch branch at the top right to manage another branch.`}
      columns={columns}
      defaultSort={{ key: 'code', dir: 'asc' }}
      empty="No registers at this branch yet."
      noun="register"
      canManage={canManage}
      initial={(r) => r ?? { code: '', name: '', status: 'active' }}
      toBody={(v) => ({ code: v.code, name: v.name, status: v.status })}
      Form={RegisterForm}
    />
  )
}

function RegisterForm({ value: v, set, errors, isNew }) {
  return (
    <>
      <div className="grid grid-cols-[120px_1fr] gap-4">
        <Input label="Code" hint="Printed on receipt numbers." maxLength={6} value={v.code} error={errors.code} onChange={(e) => set({ code: e.target.value.toUpperCase() })} placeholder="e.g. R01" />
        <Input label="Name" placeholder="e.g. Counter 1" value={v.name} error={errors.name} onChange={(e) => set({ name: e.target.value })} />
      </div>
      {!isNew && (
        <Select
          label="Status"
          value={v.status}
          options={[{ value: 'active', label: 'Active' }, { value: 'archived', label: 'Archived' }]}
          onChange={(e) => set({ status: e.target.value })}
        />
      )}
    </>
  )
}
