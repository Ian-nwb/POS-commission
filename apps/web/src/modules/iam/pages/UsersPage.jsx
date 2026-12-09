import { useState } from 'react'
import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query'
import { useForm, useWatch } from 'react-hook-form'
import { zodResolver } from '@hookform/resolvers/zod'
import { z } from 'zod'
import { KeyRound, Plus } from 'lucide-react'
import { api } from '@/shared/api/client'
import { useCan, useSession } from '@/shared/auth/session'
import { formatDateTime, useCompany } from '@/shared/lib/format'
import { applyApiErrors, useDebounced } from '@/shared/lib/forms'
import { Button } from '@/shared/ui/Button'
import { Badge, StatusBadge } from '@/shared/ui/Badge'
import { DataTable, nextSort, sortParam } from '@/shared/ui/DataTable'
import { Checkbox, FormSection, Input, Select } from '@/shared/ui/form'
import { Drawer, Modal } from '@/shared/ui/Overlay'
import { ErrorNote, ExportButtons, FilterSelect, PageHeader, SearchInput, Toolbar } from '@/shared/ui/Page'
import { useBranches } from '@/app/queries'
import { PERM } from '../perms'

export function useRoles() {
  return useQuery({ queryKey: ['iam', 'roles'], queryFn: () => api('/iam/roles') })
}

export default function UsersPage() {
  const canManage = useCan(PERM.usersManage)
  const [q, setQ] = useState('')
  const [status, setStatus] = useState('active')
  const [sort, setSort] = useState({ key: 'name', dir: 'asc' })
  const [page, setPage] = useState(1)
  const [editing, setEditing] = useState(null) // null | 'new' | user
  const search = useDebounced(q)
  const query = { q: search, status, sort: sortParam(sort), page, limit: 25 }

  const users = useQuery({ queryKey: ['iam', 'users', query], queryFn: () => api('/iam/users', { query }), placeholderData: (prev) => prev })
  const { data: roles } = useRoles()
  const { data: branches } = useBranches()
  const { data: company } = useCompany()
  const roleName = Object.fromEntries((roles?.data ?? []).map((r) => [r.id, r.name]))
  const branchCode = Object.fromEntries((branches?.data ?? []).map((b) => [b.id, b.code]))

  const columns = [
    { key: 'username', header: 'Username', sortable: true, mono: true },
    { key: 'name', header: 'Name', sortable: true },
    { key: 'role', header: 'Role', cell: (u) => roleName[u.role_id] ?? '' },
    { key: 'branches', header: 'Branches', cell: (u) => (u.all_branches ? 'All' : u.branch_ids.map((id) => branchCode[id] ?? '–').join(', ')) },
    { key: 'pin', header: 'PIN', cell: (u) => (u.has_pin ? <Badge>Set</Badge> : <span className="text-ink-muted">Not set</span>) },
    { key: 'last_login_at', header: 'Last sign-in', sortable: true, cell: (u) => formatDateTime(u.last_login_at, company?.timezone) },
    { key: 'status', header: 'Status', sortable: true, cell: (u) => <StatusBadge status={u.status} /> },
  ]

  return (
    <>
      <PageHeader
        description="People who can sign in, their role and which branches they work in."
        actions={canManage && <Button variant="primary" icon={Plus} onClick={() => setEditing('new')}>New user</Button>}
      />
      <Toolbar right={<ExportButtons path="/iam/users/export" query={{ q: search, status, sort: sortParam(sort) }} />}>
        <SearchInput value={q} onChange={(v) => { setQ(v); setPage(1) }} placeholder="Search name or username" />
        <FilterSelect
          label="Status"
          value={status}
          onChange={(v) => { setStatus(v); setPage(1) }}
          options={[{ value: 'active', label: 'Active' }, { value: 'archived', label: 'Archived' }, { value: '', label: 'All' }]}
        />
      </Toolbar>
      <DataTable
        columns={columns}
        rows={users.data?.data}
        loading={users.isLoading}
        error={users.error}
        empty={q ? 'No users match this search.' : 'No users yet.'}
        sort={sort}
        onSort={(k) => setSort(nextSort(sort, k))}
        pagination={users.data && { page, limit: 25, total: users.data.total, onPage: setPage }}
        onRowClick={canManage ? setEditing : undefined}
      />
      {editing && <UserDrawer user={editing === 'new' ? null : editing} roles={roles?.data ?? []} branches={branches?.data ?? []} onClose={() => setEditing(null)} />}
    </>
  )
}

const createSchema = z.object({
  username: z.string().trim().min(3, 'Must be at least 3 characters.').max(60),
  name: z.string().trim().min(1, 'Required.').max(120),
  password: z.string().min(10, 'Must be at least 10 characters.'),
  pin: z.union([z.literal(''), z.string().regex(/^\d{4,6}$/, 'Use 4 to 6 digits.')]),
  role_id: z.string().min(1, 'Required.'),
  all_branches: z.boolean(),
  branch_ids: z.array(z.string()),
  status: z.string(),
})
const editSchema = createSchema.extend({ username: z.string(), password: z.string(), pin: z.string() })

function UserDrawer({ user, roles, branches, onClose }) {
  const isNew = !user
  const principal = useSession((s) => s.principal)
  const qc = useQueryClient()
  const [formError, setFormError] = useState(null)
  const [secret, setSecret] = useState(null) // 'password' | 'pin'
  const { register, handleSubmit, control, setError, formState } = useForm({
    resolver: zodResolver(isNew ? createSchema : editSchema),
    defaultValues: {
      username: user?.username ?? '',
      name: user?.name ?? '',
      password: '',
      pin: '',
      role_id: user?.role_id ?? '',
      all_branches: user?.all_branches ?? false,
      branch_ids: user?.branch_ids ?? [],
      status: user?.status ?? 'active',
    },
  })
  const { errors, isSubmitting } = formState
  const allBranches = useWatch({ control, name: 'all_branches' })
  const isSelf = user?.id === principal?.user_id

  const save = handleSubmit(async (v) => {
    setFormError(null)
    const body = isNew
      ? { username: v.username, name: v.name, password: v.password, pin: v.pin, role_id: v.role_id, all_branches: v.all_branches, branch_ids: v.all_branches ? [] : v.branch_ids }
      : { name: v.name, role_id: v.role_id, all_branches: v.all_branches, branch_ids: v.all_branches ? [] : v.branch_ids, status: v.status }
    try {
      await api(isNew ? '/iam/users' : `/iam/users/${user.id}`, { method: isNew ? 'POST' : 'PUT', body })
      await qc.invalidateQueries({ queryKey: ['iam', 'users'] })
      onClose()
    } catch (err) {
      setFormError(applyApiErrors(err, setError, Object.keys(body)))
    }
  })

  return (
    <Drawer
      open
      title={isNew ? 'New user' : `Edit ${user.name}`}
      onClose={onClose}
      footer={
        <>
          {!isNew && (
            <div className="mr-auto flex gap-1">
              <Button variant="ghost" icon={KeyRound} onClick={() => setSecret('password')}>Reset password</Button>
              <Button variant="ghost" onClick={() => setSecret('pin')}>{user.has_pin ? 'Change PIN' : 'Set PIN'}</Button>
            </div>
          )}
          <Button onClick={onClose}>Cancel</Button>
          <Button variant="primary" loading={isSubmitting} onClick={save}>{isNew ? 'Create user' : 'Save changes'}</Button>
        </>
      }
    >
      <form onSubmit={save} className="flex flex-col gap-6">
        <ErrorNote error={formError} />
        <FormSection title="Details">
          <Input label="Full name" error={errors.name?.message} {...register('name')} />
          {isNew ? (
            <Input label="Username" hint="Used to sign in. Letters and digits." autoComplete="off" error={errors.username?.message} {...register('username')} />
          ) : (
            <Input label="Username" value={user.username} disabled readOnly />
          )}
          {isNew && (
            <div className="grid grid-cols-2 gap-4">
              <Input label="Password" type="password" autoComplete="new-password" hint="At least 10 characters." error={errors.password?.message} {...register('password')} />
              <Input label="PIN" optional inputMode="numeric" hint="4–6 digits, for approvals at the POS." autoComplete="off" error={errors.pin?.message} {...register('pin')} />
            </div>
          )}
        </FormSection>
        <FormSection title="Access">
          <Select
            label="Role"
            disabled={isSelf}
            error={errors.role_id?.message}
            options={[{ value: '', label: 'Select a role' }, ...roles.map((r) => ({ value: r.id, label: r.name }))]}
            {...register('role_id')}
          />
          {principal?.all_branches && (
            <Checkbox label="All branches" hint="Includes branches added later." disabled={isSelf} {...register('all_branches')} />
          )}
          {!allBranches && (
            <div className="flex flex-col gap-1.5">
              <span className="text-[13px] font-medium text-ink-secondary">Branches</span>
              {branches.length === 0 && <p className="text-sm text-ink-muted">Create a branch first in Settings, Branches.</p>}
              <div className="grid grid-cols-2 gap-2">
                {branches.map((b) => (
                  <Checkbox key={b.id} label={`${b.name} (${b.code})`} value={b.id} {...register('branch_ids')} />
                ))}
              </div>
              {errors.branch_ids && <p className="text-xs text-danger">{errors.branch_ids.message}</p>}
            </div>
          )}
          {!isNew && (
            <Select
              label="Status"
              disabled={isSelf}
              hint="Archived users can't sign in."
              options={[{ value: 'active', label: 'Active' }, { value: 'archived', label: 'Archived' }]}
              {...register('status')}
            />
          )}
        </FormSection>
      </form>
      {secret && <SecretModal user={user} kind={secret} onClose={() => setSecret(null)} />}
    </Drawer>
  )
}

function SecretModal({ user, kind, onClose }) {
  const qc = useQueryClient()
  const [value, setValue] = useState('')
  const isPin = kind === 'pin'
  const m = useMutation({
    mutationFn: () => api(`/iam/users/${user.id}/${isPin ? 'pin' : 'password'}`, { method: 'POST', body: isPin ? { pin: value } : { password: value } }),
    onSuccess: () => {
      qc.invalidateQueries({ queryKey: ['iam', 'users'] })
      onClose()
    },
  })
  const fieldError = m.error?.fields?.[isPin ? 'pin' : 'password']
  return (
    <Modal
      open
      title={isPin ? `Set PIN for ${user.name}` : `Reset password for ${user.name}`}
      onClose={onClose}
      footer={
        <>
          <Button onClick={onClose}>Cancel</Button>
          <Button variant="primary" loading={m.isPending} onClick={() => m.mutate()}>{isPin ? 'Set PIN' : 'Reset password'}</Button>
        </>
      }
    >
      {!isPin && <p className="mb-3">They will be signed out everywhere and must use the new password.</p>}
      {m.error && !fieldError && <ErrorNote error={m.error} />}
      <Input
        label={isPin ? 'New PIN' : 'New password'}
        type="password"
        inputMode={isPin ? 'numeric' : undefined}
        autoComplete="new-password"
        hint={isPin ? '4–6 digits.' : 'At least 10 characters.'}
        error={fieldError}
        value={value}
        onChange={(e) => setValue(e.target.value)}
      />
    </Modal>
  )
}
