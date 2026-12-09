import { useCan } from '@/shared/auth/session'
import { Badge } from '@/shared/ui/Badge'
import { Checkbox, Input } from '@/shared/ui/form'
import { CrudPage } from '@/shared/ui/CrudPage'
import { PERM } from '../perms'

const columns = [
  { key: 'name', header: 'Name', sortable: true, cell: (c) => <span className="font-medium">{c.name}</span> },
  { key: 'active', header: 'Status', cell: (c) => (c.active ? <Badge tone="accent">Active</Badge> : <Badge>Inactive</Badge>) },
]

export default function CategoriesPage() {
  return (
    <CrudPage
      queryKey={['catalog', 'categories']}
      path="/catalog/categories"
      description="Group products for reports, counts and promos."
      columns={columns}
      defaultSort={{ key: 'name', dir: 'asc' }}
      empty="No categories yet."
      noun="category"
      canManage={useCan(PERM.products)}
      initial={(c) => c ?? { name: '', active: true }}
      toBody={(v) => ({ name: v.name, active: v.active })}
      Form={CategoryForm}
    />
  )
}

function CategoryForm({ value: v, set, errors }) {
  return (
    <>
      <Input label="Name" placeholder="e.g. Beverages" value={v.name} error={errors.name} onChange={(e) => set({ name: e.target.value })} />
      <Checkbox label="Active" hint="Inactive categories can't be chosen for new products." checked={v.active} onChange={(e) => set({ active: e.target.checked })} />
    </>
  )
}
