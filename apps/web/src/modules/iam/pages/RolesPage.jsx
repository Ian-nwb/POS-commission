import { useState } from 'react'
import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query'
import { Plus } from 'lucide-react'
import { api } from '@/shared/api/client'
import { useCan } from '@/shared/auth/session'
import { Button } from '@/shared/ui/Button'
import { Badge } from '@/shared/ui/Badge'
import { DataTable } from '@/shared/ui/DataTable'
import { Checkbox, FormSection, Input } from '@/shared/ui/form'
import { Drawer, Modal } from '@/shared/ui/Overlay'
import { ErrorNote, PageHeader } from '@/shared/ui/Page'
import { PERM } from '../perms'
import { useRoles } from './UsersPage'

const moduleLabel = { iam: 'Users and access', org: 'Company and branches' }

export default function RolesPage() {
  const canManage = useCan(PERM.rolesManage)
  const roles = useRoles()
  const [editing, setEditing] = useState(null)

  const columns = [
    { key: 'name', header: 'Role', cell: (r) => <span className="font-medium">{r.name}</span> },
    { key: 'description', header: 'Description', cell: (r) => <span className="text-ink-secondary">{r.description}</span> },
    {
      key: 'permissions',
      header: 'Permissions',
      align: 'right',
      cell: (r) => (r.permissions.includes('*') ? 'All' : r.permissions.length),
    },
    { key: 'system', header: 'Type', cell: (r) => (r.system ? <Badge>Built-in</Badge> : <Badge tone="accent">Custom</Badge>) },
  ]

  return (
    <>
      <PageHeader
        description="Roles decide what people can do. Branch access is set per user."
        actions={canManage && <Button variant="primary" icon={Plus} onClick={() => setEditing('new')}>New role</Button>}
      />
      <DataTable
        columns={columns}
        rows={roles.data?.data}
        loading={roles.isLoading}
        error={roles.error}
        empty="No roles yet."
        onRowClick={canManage ? setEditing : undefined}
      />
      {editing && <RoleDrawer role={editing === 'new' ? null : editing} onClose={() => setEditing(null)} />}
    </>
  )
}

function RoleDrawer({ role, onClose }) {
  const isNew = !role
  const isOwner = role?.key === 'owner'
  const qc = useQueryClient()
  const perms = useQuery({ queryKey: ['iam', 'permissions'], queryFn: () => api('/iam/permissions') })
  const [form, setForm] = useState({ name: role?.name ?? '', description: role?.description ?? '', permissions: role?.permissions ?? [] })
  const [confirmDelete, setConfirmDelete] = useState(false)

  const done = () => {
    qc.invalidateQueries({ queryKey: ['iam', 'roles'] })
    onClose()
  }
  const save = useMutation({
    mutationFn: () => api(isNew ? '/iam/roles' : `/iam/roles/${role.id}`, { method: isNew ? 'POST' : 'PUT', body: form }),
    onSuccess: done,
  })
  const remove = useMutation({ mutationFn: () => api(`/iam/roles/${role.id}`, { method: 'DELETE' }), onSuccess: done })

  const groups = Object.groupBy(perms.data?.data ?? [], (p) => p.module)
  const toggle = (key) =>
    setForm((f) => ({ ...f, permissions: f.permissions.includes(key) ? f.permissions.filter((p) => p !== key) : [...f.permissions, key] }))

  return (
    <Drawer
      open
      title={isNew ? 'New role' : isOwner ? role.name : `Edit ${role.name}`}
      onClose={onClose}
      footer={
        isOwner ? (
          <Button onClick={onClose}>Close</Button>
        ) : (
          <>
            {!isNew && !role.system && (
              <Button variant="danger-ghost" className="mr-auto" onClick={() => setConfirmDelete(true)}>Delete role</Button>
            )}
            <Button onClick={onClose}>Cancel</Button>
            <Button variant="primary" loading={save.isPending} onClick={() => save.mutate()}>{isNew ? 'Create role' : 'Save changes'}</Button>
          </>
        )
      }
    >
      {isOwner ? (
        <p className="text-sm text-ink-secondary">The Owner role always has every permission in every branch. It can't be changed.</p>
      ) : (
        <div className="flex flex-col gap-6">
          <ErrorNote error={save.error && !save.error.fields?.name ? save.error : null} />
          <FormSection title="Details">
            <Input label="Name" value={form.name} error={save.error?.fields?.name} onChange={(e) => setForm({ ...form, name: e.target.value })} />
            <Input label="Description" optional value={form.description} onChange={(e) => setForm({ ...form, description: e.target.value })} />
          </FormSection>
          <FormSection title="Permissions">
            {perms.isLoading && <p className="text-sm text-ink-muted">Loading permissions…</p>}
            {Object.entries(groups).map(([mod, list]) => (
              <div key={mod} className="flex flex-col gap-2">
                <p className="text-[13px] font-medium text-ink-secondary">{moduleLabel[mod] ?? mod}</p>
                {list.map((p) => (
                  <Checkbox key={p.key} label={p.label} hint={p.key} checked={form.permissions.includes(p.key)} onChange={() => toggle(p.key)} />
                ))}
              </div>
            ))}
          </FormSection>
        </div>
      )}
      <Modal
        open={confirmDelete}
        title={`Delete role ${role?.name}?`}
        onClose={() => setConfirmDelete(false)}
        footer={
          <>
            <Button onClick={() => setConfirmDelete(false)}>Cancel</Button>
            <Button variant="danger" loading={remove.isPending} onClick={() => remove.mutate()}>Delete role</Button>
          </>
        }
      >
        {remove.error ? <ErrorNote error={remove.error} /> : 'This can’t be undone. Roles still assigned to users can’t be deleted.'}
      </Modal>
    </Drawer>
  )
}
