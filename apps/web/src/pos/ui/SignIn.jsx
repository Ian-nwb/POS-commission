import { useState } from 'react'
import { PERM, checkPin, hasPerm, usePos } from '../store'
import { PinPad, Step } from './kit'

// SignIn: cashiers pick their name and enter their PIN, checked against the cached hash (works offline).
export default function SignIn() {
  const setup = usePos((s) => s.setup)
  const shift = usePos((s) => s.shift)
  const [user, setUser] = useState(null)
  const [error, setError] = useState(null)
  const [busy, setBusy] = useState(false)
  const users = (setup?.users ?? []).filter((u) => u.active && hasPerm(u, PERM.sell))
  const shiftOwner = shift && setup.users.find((u) => u.id === shift.cashier_id)

  const submit = async (pin, reset) => {
    setBusy(true)
    const ok = await checkPin(user, pin)
    setBusy(false)
    if (!ok) {
      setError('Wrong PIN.')
      return reset()
    }
    if (shift && shift.cashier_id !== user.id && !hasPerm(user, PERM.shift)) {
      setError(`${shiftOwner?.name ?? 'Another cashier'} has the open shift on this register. Only they or a manager can sign in until it's closed.`)
      return reset()
    }
    usePos.setState({ cashier: user })
  }

  if (!users.length) {
    return <Step title="No cashiers yet" description="No user with permission to sell has been synced to this register. Check that cashiers are assigned to this branch, then wait for the next sync." />
  }
  if (!user) {
    return (
      <Step title="Sign in" description={shift ? `Shift open by ${shiftOwner?.name ?? 'another cashier'}.` : 'Choose your name.'} wide>
        <div className="grid grid-cols-3 gap-2">
          {users.map((u) => (
            <button key={u.id} type="button" onClick={() => (setUser(u), setError(null))} className="h-14 rounded-sm border border-border-strong bg-surface px-3 text-left text-base font-medium hover:bg-surface-muted">
              {u.name}
            </button>
          ))}
        </div>
      </Step>
    )
  }
  return (
    <Step title={user.name} description={user.pin_hash ? 'Enter your PIN.' : 'You have no PIN yet. Ask a manager to set one in the back office, then wait for the next sync.'}>
      <div className="flex flex-col items-center gap-4">
        {user.pin_hash && <PinPad busy={busy} error={error} onSubmit={submit} />}
        <button type="button" className="text-sm text-accent hover:underline" onClick={() => (setUser(null), setError(null))}>Not {user.name}?</button>
      </div>
    </Step>
  )
}
