import { useState } from 'react'
import { Navigate, useLocation, useNavigate } from 'react-router'
import { Store } from 'lucide-react'
import { api, startSession } from '@/shared/api/client'
import { useSession } from '@/shared/auth/session'
import { Button } from '@/shared/ui/Button'
import { Input } from '@/shared/ui/form'
import { ErrorNote } from '@/shared/ui/Page'

export default function LoginPage() {
  const status = useSession((s) => s.status)
  const navigate = useNavigate()
  const from = useLocation().state?.from ?? '/'
  const [form, setForm] = useState({ username: '', password: '' })
  const [error, setError] = useState(null)
  const [busy, setBusy] = useState(false)

  if (status === 'authed') return <Navigate to={from} replace />

  const submit = async (e) => {
    e.preventDefault()
    setBusy(true)
    setError(null)
    try {
      startSession(await api('/iam/auth/login', { method: 'POST', body: form }))
      navigate(from, { replace: true })
    } catch (err) {
      setError(err)
    } finally {
      setBusy(false)
    }
  }

  return (
    <div className="flex min-h-screen items-center justify-center bg-canvas p-4">
      <form onSubmit={submit} className="w-full max-w-sm rounded-md border border-border bg-surface p-6">
        <div className="mb-6 flex items-center gap-2 text-accent">
          <Store size={20} aria-hidden />
          <span className="text-sm font-semibold text-ink">Point of sale and inventory</span>
        </div>
        <h1 className="mb-4 text-lg font-semibold">Sign in</h1>
        <ErrorNote error={error} />
        <div className="flex flex-col gap-4">
          <Input
            label="Username"
            autoComplete="username"
            autoFocus
            required
            value={form.username}
            onChange={(e) => setForm({ ...form, username: e.target.value })}
          />
          <Input
            label="Password"
            type="password"
            autoComplete="current-password"
            required
            value={form.password}
            onChange={(e) => setForm({ ...form, password: e.target.value })}
          />
          <Button type="submit" variant="primary" size="lg" loading={busy} className="mt-2 w-full">
            Sign in
          </Button>
        </div>
      </form>
    </div>
  )
}
