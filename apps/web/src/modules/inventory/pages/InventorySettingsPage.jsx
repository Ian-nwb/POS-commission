import { useState } from 'react'
import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query'
import { api } from '@/shared/api/client'
import { useCan } from '@/shared/auth/session'
import { moneyInput, parseMoney } from '@/shared/lib/format'
import { Button } from '@/shared/ui/Button'
import { Input } from '@/shared/ui/form'
import { ErrorNote, Panel } from '@/shared/ui/Page'
import { PERM } from '../perms'

export default function InventorySettingsPage() {
  const settings = useQuery({ queryKey: ['inventory', 'settings'], queryFn: () => api('/inventory/settings') })
  if (settings.isLoading) return <p className="text-sm text-ink-muted">Loading…</p>
  if (settings.error) return <ErrorNote error={settings.error} />
  return <SettingsForm key={settings.data.updated_at} settings={settings.data} />
}

function SettingsForm({ settings }) {
  const canManage = useCan(PERM.settings)
  const qc = useQueryClient()
  const [threshold, setThreshold] = useState(moneyInput(settings.adjustment_approval_threshold))
  const [saved, setSaved] = useState(false)
  const value = parseMoney(threshold)
  const save = useMutation({
    mutationFn: () => api('/inventory/settings', { method: 'PUT', body: { adjustment_approval_threshold: value } }),
    onSuccess: (data) => {
      qc.setQueryData(['inventory', 'settings'], data)
      setSaved(true)
    },
  })
  const error = !(value >= 0) ? 'Enter an amount, e.g. 500.00.' : save.error?.fields?.adjustment_approval_threshold
  return (
    <form
      className="max-w-3xl"
      onSubmit={(e) => {
        e.preventDefault()
        if (value >= 0) save.mutate()
      }}
    >
      <Panel
        title="Adjustment approval"
        description="Applies to all branches."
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
            label="Approval needed above"
            hint="Adjustment value at average cost. Enter 0 to require approval for every adjustment."
            inputMode="decimal"
            value={threshold}
            error={error}
            disabled={!canManage}
            onChange={(e) => {
              setSaved(false)
              setThreshold(e.target.value)
            }}
          />
          <p className="text-xs text-ink-muted">People with the approve permission post their own adjustments immediately.</p>
          {save.error && !save.error.fields?.adjustment_approval_threshold && <ErrorNote error={save.error} />}
        </div>
      </Panel>
    </form>
  )
}
