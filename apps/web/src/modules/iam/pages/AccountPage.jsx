import { useState } from 'react'
import { useForm } from 'react-hook-form'
import { zodResolver } from '@hookform/resolvers/zod'
import { z } from 'zod'
import { api } from '@/shared/api/client'
import { useSession } from '@/shared/auth/session'
import { applyApiErrors } from '@/shared/lib/forms'
import { Button } from '@/shared/ui/Button'
import { Input } from '@/shared/ui/form'
import { ErrorNote, Panel } from '@/shared/ui/Page'

const schema = z
  .object({
    current_password: z.string().min(1, 'Required.'),
    new_password: z.string().min(10, 'Must be at least 10 characters.'),
    confirm: z.string(),
  })
  .refine((v) => v.new_password === v.confirm, { path: ['confirm'], message: 'Passwords don’t match.' })

export default function AccountPage() {
  const user = useSession((s) => s.user)
  const [saved, setSaved] = useState(false)
  const [formError, setFormError] = useState(null)
  const { register, handleSubmit, setError, reset, formState } = useForm({ resolver: zodResolver(schema) })
  const { errors, isSubmitting } = formState

  const submit = handleSubmit(async ({ current_password, new_password }) => {
    setSaved(false)
    setFormError(null)
    try {
      await api('/iam/me/password', { method: 'POST', body: { current_password, new_password } })
      reset()
      setSaved(true)
    } catch (err) {
      setFormError(applyApiErrors(err, setError, ['current_password', 'new_password']))
    }
  })

  return (
    <div className="flex max-w-xl flex-col gap-4">
      <Panel title="Profile">
        <dl className="grid grid-cols-[140px_1fr] gap-y-2 text-sm">
          <dt className="text-ink-secondary">Name</dt>
          <dd>{user?.name}</dd>
          <dt className="text-ink-secondary">Username</dt>
          <dd className="font-mono text-[13px]">{user?.username}</dd>
        </dl>
      </Panel>
      <form onSubmit={submit}>
        <Panel
          title="Change password"
          footer={
            <>
              {saved && <span className="mr-auto self-center text-sm text-success">Password changed.</span>}
              <Button type="submit" variant="primary" loading={isSubmitting}>Change password</Button>
            </>
          }
        >
          <ErrorNote error={formError} />
          <div className="flex flex-col gap-4">
            <Input label="Current password" type="password" autoComplete="current-password" error={errors.current_password?.message} {...register('current_password')} />
            <Input label="New password" type="password" autoComplete="new-password" hint="At least 10 characters." error={errors.new_password?.message} {...register('new_password')} />
            <Input label="Confirm new password" type="password" autoComplete="new-password" error={errors.confirm?.message} {...register('confirm')} />
          </div>
        </Panel>
      </form>
    </div>
  )
}
