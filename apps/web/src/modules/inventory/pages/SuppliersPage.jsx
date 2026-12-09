import { useCan } from '@/shared/auth/session'
import { Badge } from '@/shared/ui/Badge'
import { CrudPage } from '@/shared/ui/CrudPage'
import { Checkbox, Input, Textarea } from '@/shared/ui/form'
import { PERM } from '../perms'

const columns = [
  { key: 'name', header: 'Name', sortable: true, cell: (s) => <span className="font-medium">{s.name}</span> },
  { key: 'contact_person', header: 'Contact' },
  { key: 'phone', header: 'Phone' },
  { key: 'email', header: 'Email' },
  { key: 'active', header: 'Status', cell: (s) => (s.active ? <Badge tone="accent">Active</Badge> : <Badge>Inactive</Badge>) },
]

const FIELDS = ['name', 'contact_person', 'phone', 'email', 'address', 'tax_id', 'active']

export default function SuppliersPage() {
  return (
    <CrudPage
      queryKey={['inventory', 'suppliers']}
      path="/inventory/suppliers"
      description="Companies you receive stock from. Shared by all branches."
      columns={columns}
      defaultSort={{ key: 'name', dir: 'asc' }}
      empty="No suppliers yet."
      noun="supplier"
      canManage={useCan(PERM.suppliers)}
      initial={(s) => s ?? { name: '', contact_person: '', phone: '', email: '', address: '', tax_id: '', active: true }}
      toBody={(v) => Object.fromEntries(FIELDS.map((f) => [f, v[f]]))}
      Form={SupplierForm}
    />
  )
}

function SupplierForm({ value: v, set, errors }) {
  const field = (name) => ({ value: v[name], error: errors[name], onChange: (e) => set({ [name]: e.target.value }) })
  return (
    <>
      <Input label="Name" {...field('name')} />
      <div className="grid grid-cols-2 gap-4">
        <Input label="Contact person" optional {...field('contact_person')} />
        <Input label="Phone" optional {...field('phone')} />
        <Input label="Email" optional type="email" {...field('email')} />
        <Input label="Tax ID" optional {...field('tax_id')} />
      </div>
      <Textarea label="Address" optional rows={2} {...field('address')} />
      <Checkbox label="Active" hint="Inactive suppliers can't be chosen for new stock ins." checked={v.active} onChange={(e) => set({ active: e.target.checked })} />
    </>
  )
}
