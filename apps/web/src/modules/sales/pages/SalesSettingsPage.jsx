import { useState } from 'react'
import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query'
import { api } from '@/shared/api/client'
import { useCan } from '@/shared/auth/session'
import { moneyInput, parseMoney } from '@/shared/lib/format'
import { Button } from '@/shared/ui/Button'
import { Input } from '@/shared/ui/form'
import { ErrorNote, Panel } from '@/shared/ui/Page'
import { PERM } from '../perms'

export default function SalesSettingsPage() {
  const settings = useQuery({ queryKey: ['sales', 'settings'], queryFn: () => api('/sales/settings') })
  if (settings.isLoading) return <p className="text-sm text-ink-muted">Loading…</p>
  if (settings.error) return <ErrorNote error={settings.error} />
  return <SettingsForm key={settings.data.updated_at} settings={settings.data} />
}

function SettingsForm({ settings }) {
  const canManage = useCan(PERM.settings)
  const qc = useQueryClient()
  const [threshold, setThreshold] = useState(moneyInput(settings.over_short_threshold))
  const [saved, setSaved] = useState(false)
  const value = parseMoney(threshold)
  const save = useMutation({
    mutationFn: () => api('/sales/settings', { method: 'PUT', body: { over_short_threshold: value } }),
    onSuccess: (data) => {
      qc.setQueryData(['sales', 'settings'], data)
      setSaved(true)
    },
  })
  const error = !(value >= 0) ? 'Enter an amount, e.g. 100.00.' : save.error?.fields?.over_short_threshold
  return (
    <form
      className="max-w-3xl"
      onSubmit={(e) => {
        e.preventDefault()
        if (value >= 0) save.mutate()
      }}
    >
      <Panel
        title="Shift close"
        description="Applies to all branches. Registers pick up changes at their next sync."
        footer={
          canManage && (
            <>
              {saved && <span className="mr-auto self-center text-sm text-success">Saved.</span>}
              <Button type="submit" variant="primary" loading={save.isPending}>Save settings</Button>
            </>
          )
        }
      >
        <div className="flex flex-col gap-4">
          <Input
            className="w-64"
            label="Manager sign-off above"
            hint="Cash over or short at close by more than this needs a manager's PIN. Enter 0 to require it for any difference."
            inputMode="decimal"
            value={threshold}
            error={error}
            disabled={!canManage}
            onChange={(e) => {
              setSaved(false)
              setThreshold(e.target.value)
            }}
          />
          {save.error && !save.error.fields?.over_short_threshold && <ErrorNote error={save.error} />}
        </div>
      </Panel>
    </form>
  )
}
