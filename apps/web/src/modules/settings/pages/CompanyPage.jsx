import { useState } from 'react'
import { useMutation, useQueryClient } from '@tanstack/react-query'
import { api } from '@/shared/api/client'
import { useCan } from '@/shared/auth/session'
import { useCompany } from '@/shared/lib/format'
import { Button } from '@/shared/ui/Button'
import { Checkbox, Input, Select, Textarea } from '@/shared/ui/form'
import { ErrorNote, Panel } from '@/shared/ui/Page'
import { PERM } from '../perms'
import { TIMEZONES } from './timezones'

export default function CompanyPage() {
  const company = useCompany()
  if (company.isLoading) return <p className="text-sm text-ink-muted">Loading…</p>
  if (company.error) return <ErrorNote error={company.error} />
  return <CompanyForm key={company.data.updated_at} company={company.data} />
}

function CompanyForm({ company }) {
  const canManage = useCan(PERM.settings)
  const qc = useQueryClient()
  const [v, setV] = useState(company)
  const [saved, setSaved] = useState(false)
  const set = (patch) => { setSaved(false); setV((x) => ({ ...x, ...patch })) }
  const setReceipt = (patch) => set({ receipt: { ...v.receipt, ...patch } })
  const save = useMutation({
    mutationFn: () => api('/org/company', { method: 'PUT', body: v }),
    onSuccess: (data) => {
      qc.setQueryData(['org', 'company'], data)
      setSaved(true)
    },
  })
  const e = save.error?.fields ?? {}
  const field = (name) => ({ value: v[name] ?? '', onChange: (ev) => set({ [name]: ev.target.value }), error: e[name], disabled: !canManage })

  return (
    <form onSubmit={(ev) => { ev.preventDefault(); save.mutate() }} className="flex max-w-3xl flex-col gap-4">
      {save.error && Object.keys(e).length === 0 && <ErrorNote error={save.error} />}
      <Panel title="Business profile" description="Shown on receipts and printed documents.">
        <div className="grid grid-cols-2 gap-4">
          <Input label="Business name" {...field('name')} />
          <Input label="Registered name" optional {...field('legal_name')} />
          <Input label="Tax ID" optional {...field('tax_id')} />
          <Input label="Phone" optional {...field('phone')} />
          <Input label="Email" optional type="email" {...field('email')} />
          <Textarea label="Address" optional className="col-span-2" rows={2} {...field('address')} />
        </div>
      </Panel>
      <Panel title="Money and time">
        <div className="grid grid-cols-2 gap-4">
          <Input label="Currency" hint="3-letter code, e.g. PHP." maxLength={3} {...field('currency')} onChange={(ev) => set({ currency: ev.target.value.toUpperCase() })} />
          <Select label="Default timezone" hint="New branches start with this timezone." options={TIMEZONES.map((t) => ({ value: t, label: t }))} {...field('timezone')} />
          <Checkbox
            className="col-span-2"
            label="Prices include tax"
            hint="Shelf prices already include tax; receipts show the tax portion."
            checked={v.tax_inclusive}
            disabled={!canManage}
            onChange={(ev) => set({ tax_inclusive: ev.target.checked })}
          />
        </div>
      </Panel>
      <Panel
        title="Receipts"
        footer={
          canManage && (
            <>
              {saved && <span className="mr-auto self-center text-sm text-success">Settings saved.</span>}
              <Button type="submit" variant="primary" loading={save.isPending}>Save settings</Button>
            </>
          )
        }
      >
        <div className="grid grid-cols-2 gap-4">
          <Textarea label="Header text" optional hint="Printed below the business name." rows={2} value={v.receipt.header} error={e['receipt.header']} disabled={!canManage} onChange={(ev) => setReceipt({ header: ev.target.value })} />
          <Textarea label="Footer text" optional hint="e.g. return policy." rows={2} value={v.receipt.footer} error={e['receipt.footer']} disabled={!canManage} onChange={(ev) => setReceipt({ footer: ev.target.value })} />
          <Select
            label="Paper width"
            value={v.receipt.paper_width}
            disabled={!canManage}
            onChange={(ev) => setReceipt({ paper_width: Number(ev.target.value) })}
            options={[{ value: 80, label: '80 mm' }, { value: 58, label: '58 mm' }]}
          />
          <Checkbox className="self-end" label="Show tax breakdown" checked={v.receipt.show_tax_breakdown} disabled={!canManage} onChange={(ev) => setReceipt({ show_tax_breakdown: ev.target.checked })} />
        </div>
      </Panel>
    </form>
  )
}
