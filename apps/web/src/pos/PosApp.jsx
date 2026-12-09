import { useEffect, useState } from 'react'
import { HardDrive, LogOut, WifiOff } from 'lucide-react'
import { useRegisterSW } from 'virtual:pwa-register/react'
import { Modal } from '@/shared/ui/Overlay'
import { loadDevice, loadSetup, openShift } from './data'
import { usePos } from './store'
import { loadEngine } from './engine'
import { startSync, useSync } from './sync'
import { PosButton } from './ui/kit'
import Setup from './ui/Setup'
import SignIn from './ui/SignIn'
import OpenShift from './ui/OpenShift'
import Sell from './ui/Sell'
import { ApprovalModal } from './ui/Approval'

// Persistent storage keeps the browser from evicting unsynced sales. The POS won't sell without
// it; during development the check can be skipped.
async function storageGranted() {
  if (await navigator.storage?.persisted?.()) return true
  return (await navigator.storage?.persist?.()) ?? false
}

export default function PosApp() {
  const [boot, setBoot] = useState({ state: 'loading' })
  const device = usePos((s) => s.device)
  const cashier = usePos((s) => s.cashier)
  const shift = usePos((s) => s.shift)
  const lastSyncAt = useSync((s) => s.lastSyncAt)

  useEffect(() => {
    document.title = 'POS'
    ;(async () => {
      try {
        const persisted = await storageGranted()
        useSync.setState({ persisted })
        if (!persisted && !(import.meta.env.DEV && sessionStorage.getItem('pos.skipStorage'))) return setBoot({ state: 'storage' })
        // Load the pricing engine now, while the network may still be there, not at the first sale.
        await loadEngine()
        const device = await loadDevice()
        if (device) {
          usePos.setState({ device, setup: await loadSetup(), shift: await openShift() })
          startSync()
        }
        setBoot({ state: 'ready' })
      } catch (e) {
        setBoot({ state: 'error', error: e })
      }
    })()
  }, [])

  // Settings, users and prices change on the server: pick them up after every sync.
  useEffect(() => {
    if (lastSyncAt && device) loadSetup().then((setup) => usePos.setState({ setup }))
  }, [lastSyncAt, device])

  useLeaveGuard()

  if (boot.state === 'loading') return <Shell><p className="p-8 text-ink-muted">Starting the till…</p></Shell>
  if (boot.state === 'error') return <Shell><Problem title="The till couldn't start" body={`${boot.error.name}: ${boot.error.message}. Run the register check to see what this PC is missing.`} /></Shell>
  if (boot.state === 'storage') return <Shell><StorageProblem /></Shell>
  return (
    <Shell>
      {device && <Header />}
      {device && <OfflineGuard />}
      {!device ? <Setup /> : !cashier ? <SignIn /> : !shift ? <OpenShift /> : <Sell />}
      <ApprovalModal />
    </Shell>
  )
}

function Shell({ children }) {
  return <div className="flex h-screen flex-col bg-canvas text-base text-ink">{children}</div>
}

function Problem({ title, body, children }) {
  return (
    <div className="flex flex-1 items-start justify-center p-8">
      <section role="alert" className="max-w-xl rounded-md border border-border bg-surface p-6">
        <h1 className="text-lg font-semibold">{title}</h1>
        <p className="mt-2 text-sm text-ink-secondary">{body}</p>
        {children}
      </section>
    </div>
  )
}

function StorageProblem() {
  return (
    <Problem
      title="This browser won't keep the till's data safe"
      body="The browser didn't grant persistent storage, so it could delete unsynced sales when the disk fills up. Open the POS from the installed app in the POS Edge profile (see the setup guide), or ask a manager to run the register check."
    >
      <div className="mt-4 flex gap-2">
        <a href="/pos/check" className="inline-flex h-11 items-center rounded-sm border border-border-strong px-4 text-[15px] font-medium hover:bg-surface-muted">Run register check</a>
        {import.meta.env.DEV && (
          <PosButton
            variant="ghost"
            onClick={() => {
              sessionStorage.setItem('pos.skipStorage', '1')
              location.reload()
            }}
          >
            Continue for testing
          </PosButton>
        )}
      </div>
    </Problem>
  )
}

function useClock() {
  const [now, setNow] = useState(() => new Date())
  useEffect(() => {
    const t = setInterval(() => setNow(new Date()), 15_000)
    return () => clearInterval(t)
  }, [])
  return now
}

export function SyncChip() {
  const { online, syncing, pending, error, revoked } = useSync()
  let tone = 'bg-surface-muted text-ink-secondary'
  let text = pending ? `Online · ${pending} to sync` : 'Online'
  if (revoked) (tone = 'bg-danger text-white'), (text = 'Register revoked')
  else if (!online) (tone = 'bg-danger text-white'), (text = `Offline · ${pending} unsynced`)
  else if (error) (tone = 'bg-danger-subtle text-danger'), (text = 'Sync error')
  else if (syncing) (tone = 'bg-accent-subtle text-accent'), (text = 'Syncing…')
  return (
    <span role="status" title={error ?? undefined} className={`inline-flex h-6 items-center rounded-sm px-2 text-xs font-medium ${tone}`}>
      {text}
    </span>
  )
}

// useUpdates installs a new version only between shifts with nothing left to sync, so a reload
// never lands mid-sale. Checks hourly.
function useUpdates() {
  const shift = usePos((s) => s.shift)
  const pending = useSync((s) => s.pending)
  const {
    needRefresh: [ready],
    updateServiceWorker,
  } = useRegisterSW({ onRegisteredSW: (_url, reg) => reg && setInterval(() => reg.update(), 60 * 60_000) })
  useEffect(() => {
    if (ready && !shift && pending === 0) updateServiceWorker(true)
  }, [ready, shift, pending, updateServiceWorker])
  return ready
}

function Header() {
  const setup = usePos((s) => s.setup)
  const cashier = usePos((s) => s.cashier)
  const shift = usePos((s) => s.shift)
  const now = useClock()
  const updateReady = useUpdates()
  if (!setup) return null
  const time = now.toLocaleTimeString('en-GB', { hour: '2-digit', minute: '2-digit', hour12: false, timeZone: setup.branch.timezone })
  return (
    <header className="flex h-10 shrink-0 items-center gap-4 border-b border-border bg-surface px-4 text-[13px] text-ink-secondary">
      <span className="font-semibold text-ink">{setup.branch.name}</span>
      <span>{setup.register.name} ({setup.register.code})</span>
      {cashier && <span>Cashier: <span className="text-ink">{cashier.name}</span></span>}
      <span>{shift ? 'Shift open' : 'No open shift'}</span>
      {updateReady && <span>Update ready, installs after shift close</span>}
      <span className="ml-auto tabular">{time}</span>
      <SyncChip />
      <a href="/" className="inline-flex items-center gap-1.5 hover:text-ink">
        <LogOut size={16} aria-hidden /> Back office
      </a>
    </header>
  )
}

const REMIND_EVERY = 15 * 60_000

// OfflineGuard: the acknowledge-to-continue dialog, then the pinned banner, while sales exist
// only on this PC and there's no connection.
function OfflineGuard() {
  const { online, pending, pendingSales, offlineSince } = useSync()
  const remindAt = usePos((s) => s.remindOffline)
  const [ackAt, setAckAt] = useState(0)
  const [synced, setSynced] = useState(false)
  const [now, setNow] = useState(() => Date.now())
  const atRisk = !online && pending > 0

  useEffect(() => {
    const t = setInterval(() => setNow(Date.now()), 30_000)
    return () => clearInterval(t)
  }, [])
  // Once data was at risk, confirm when the server has everything, then forget the acknowledgement.
  useEffect(() => {
    let hadRisk = false
    let timer
    return useSync.subscribe((s) => {
      if (!s.online && s.pending > 0) {
        hadRisk = true
        setSynced(false)
      } else if (hadRisk && s.online && s.pending === 0) {
        hadRisk = false
        setAckAt(0)
        setSynced(true)
        clearTimeout(timer)
        timer = setTimeout(() => setSynced(false), 4000)
      }
    })
  }, [])

  const showDialog = atRisk && (!ackAt || now - ackAt > REMIND_EVERY || remindAt > ackAt)
  const mins = offlineSince ? Math.max(1, Math.round((now - offlineSince) / 60_000)) : 0
  const what = pendingSales ? `${pendingSales} ${pendingSales === 1 ? 'sale' : 'sales'}` : `${pending} ${pending === 1 ? 'record' : 'records'}`

  return (
    <>
      {atRisk && ackAt > 0 && (
        <div role="alert" className="flex h-9 shrink-0 items-center gap-2 bg-danger px-4 text-sm font-medium text-white">
          <WifiOff size={16} aria-hidden />
          Offline for {mins} min · {what} not yet synced · Do not clear browser data
        </div>
      )}
      {synced && (
        <div role="status" className="flex h-9 shrink-0 items-center gap-2 bg-success px-4 text-sm font-medium text-white">
          <HardDrive size={16} aria-hidden /> All sales synced
        </div>
      )}
      <Modal
        open={showDialog}
        dismissible={false}
        icon={<WifiOff size={20} className="text-danger" aria-hidden />}
        title="No internet connection"
        onClose={() => {}}
        footer={<PosButton variant="primary" onClick={() => (setAckAt(Date.now()), setNow(Date.now()))}>I understand</PosButton>}
      >
        <p className="text-sm">
          {what} {pendingSales === 1 || (!pendingSales && pending === 1) ? 'is' : 'are'} saved only on this computer. Do not clear browsing data, reset the browser, or sign out of this Windows account until they sync, or they will be lost. Selling can continue.
        </p>
      </Modal>
    </>
  )
}

// The browser's "Leave site?" prompt while anything is unsynced.
function useLeaveGuard() {
  const pending = useSync((s) => s.pending)
  useEffect(() => {
    if (!pending) return
    const onLeave = (e) => e.preventDefault()
    addEventListener('beforeunload', onLeave)
    return () => removeEventListener('beforeunload', onLeave)
  }, [pending])
}
