import { useState } from 'react'
import { useMutation, useQueryClient } from '@tanstack/react-query'
import { api } from '@/shared/api/client'
import { moneyInput, parseMoney } from '@/shared/lib/format'
import { Button } from '@/shared/ui/Button'
import { Checkbox, Input, Textarea } from '@/shared/ui/form'
import { Drawer } from '@/shared/ui/Overlay'
import { ErrorNote } from '@/shared/ui/Page'

// CustomerDrawer creates a customer (no customer given) or edits one.
export function CustomerDrawer({ customer, onClose, onSaved }) {
  const qc = useQueryClient()
  const [v, setV] = useState(() => ({
    name: customer?.name ?? '',
    phone: customer?.phone ?? '',
    email: customer?.email ?? '',
    address: customer?.address ?? '',
    tax_id: customer?.tax_id ?? '',
    credit_limit: customer ? moneyInput(customer.credit_limit) : '0.00',
    note: customer?.note ?? '',
    active: customer?.active ?? true,
  }))
  const set = (patch) => setV({ ...v, ...patch })
  const limit = parseMoney(v.credit_limit)
  const save = useMutation({
    mutationFn: () => api(customer ? `/customers/${customer.id}` : '/customers', { method: customer ? 'PUT' : 'POST', body: { ...v, credit_limit: limit } }),
    onSuccess: (c) => {
      qc.invalidateQueries({ queryKey: ['customers'] })
      onSaved?.(c)
      onClose()
    },
  })
  const errors = save.error?.fields ?? {}
  const field = (name) => ({ value: v[name], error: errors[name], onChange: (e) => set({ [name]: e.target.value }) })
  const submit = (e) => {
    e?.preventDefault()
    if (limit >= 0) save.mutate()
  }

  return (
    <Drawer
      open
      title={customer ? 'Edit customer' : 'New customer'}
      onClose={onClose}
      footer={
        <>
          <Button onClick={onClose}>Cancel</Button>
          <Button variant="primary" loading={save.isPending} onClick={submit}>{customer ? 'Save changes' : 'Create customer'}</Button>
        </>
      }
    >
      <form onSubmit={submit} className="flex flex-col gap-4">
        <ErrorNote error={save.error && !Object.keys(errors).length ? save.error : null} />
        <Input label="Name" hint="As it should print on receipts and statements." {...field('name')} />
        <div className="grid grid-cols-2 gap-4">
          <Input label="Phone" optional {...field('phone')} />
          <Input label="Email" optional type="email" {...field('email')} />
          <Input label="Tax ID" optional {...field('tax_id')} />
          <Input
            label="Credit limit"
            inputMode="decimal"
            hint="The most they may owe. 0 means they can't be charged."
            {...field('credit_limit')}
            error={errors.credit_limit ?? (!(limit >= 0) ? 'Enter an amount, e.g. 50000.' : undefined)}
          />
        </div>
        <Textarea label="Address" optional rows={2} {...field('address')} />
        <Textarea label="Note" optional rows={2} hint="For staff only, e.g. payment terms." {...field('note')} />
        <Checkbox label="Active" hint="Inactive customers can't be charged at the registers." checked={v.active} onChange={(e) => set({ active: e.target.checked })} />
        <button type="submit" hidden />
      </form>
    </Drawer>
  )
}
