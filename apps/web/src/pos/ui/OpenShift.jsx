import { useState } from 'react'
import { parseMoney } from '@/shared/lib/format'
import { openShift } from '../records'
import { usePos } from '../store'
import { PosButton, PosInput, Step } from './kit'

export default function OpenShift() {
  const cashier = usePos((s) => s.cashier)
  const signOut = usePos((s) => s.signOut)
  const [float, setFloat] = useState('')
  const [busy, setBusy] = useState(false)
  const amount = parseMoney(float || '0')
  const submit = async (e) => {
    e.preventDefault()
    if (!(amount >= 0)) return
    setBusy(true)
    const shift = await openShift({ cashierId: cashier.id, float: amount })
    usePos.setState({ shift })
  }
  return (
    <Step title="Open shift" description="Count the cash in the drawer before you start.">
      <form className="flex flex-col gap-4" onSubmit={submit}>
        <PosInput label="Opening float" inputMode="decimal" placeholder="e.g. 2,000.00" autoFocus value={float} error={amount >= 0 ? null : 'Enter an amount, e.g. 2000.00.'} onChange={(e) => setFloat(e.target.value)} />
        <div className="flex gap-2">
          <PosButton type="submit" variant="primary" className="flex-1" disabled={busy || !(amount >= 0)}>Open shift</PosButton>
          <PosButton onClick={signOut}>Sign out</PosButton>
        </div>
      </form>
    </Step>
  )
}
