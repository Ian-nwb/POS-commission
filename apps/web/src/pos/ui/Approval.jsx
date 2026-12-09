import { useState } from 'react'
import { Modal } from '@/shared/ui/Overlay'
import { checkPin, hasPerm, usePos } from '../store'
import { PinPad } from './kit'

// ApprovalModal: a manager picks their name and enters their PIN to approve an action.
export function ApprovalModal() {
  const approval = usePos((s) => s.approval)
  const setup = usePos((s) => s.setup)
  const close = usePos((s) => s.closeApproval)
  const [user, setUser] = useState(null)
  const [error, setError] = useState(null)
  if (!approval) return null
  const managers = setup.users.filter((u) => u.active && u.pin_hash && hasPerm(u, approval.perm))
  const done = (u) => {
    setUser(null)
    setError(null)
    close(u)
  }
  return (
    <Modal open title={approval.title} onClose={() => done(null)}>
      {!managers.length ? (
        <p className="text-sm">No one on this register can approve this. A manager needs the permission and a PIN, synced to this register.</p>
      ) : !user ? (
        <div className="flex flex-col gap-2">
          <p className="text-sm text-ink-secondary">Manager approval needed.</p>
          {managers.map((u) => (
            <button key={u.id} type="button" onClick={() => setUser(u)} className="h-11 rounded-sm border border-border-strong px-3 text-left text-[15px] font-medium hover:bg-surface-muted">
              {u.name}
            </button>
          ))}
        </div>
      ) : (
        <div className="flex justify-center">
          <PinPad
            label={`${user.name}'s PIN`}
            error={error}
            onSubmit={async (pin, reset) => {
              if (await checkPin(user, pin)) return done(user)
              setError('Wrong PIN.')
              reset()
            }}
          />
        </div>
      )}
    </Modal>
  )
}
