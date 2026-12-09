import { useState } from 'react'
import { loadDevice, loadSetup } from '../data'
import { usePos } from '../store'
import { registerDevice, startSync } from '../sync'
import { PosButton, PosInput, Step } from './kit'

const API = '/api/v1'

async function call(path, { token, branch, method = 'GET', body } = {}) {
  let res
  try {
    res = await fetch(API + path, {
      method,
      headers: { 'Content-Type': 'application/json', ...(token && { Authorization: `Bearer ${token}` }), ...(branch && { 'X-Branch-ID': branch }) },
      body: body && JSON.stringify(body),
    })
  } catch {
    throw new Error('No connection to the server. Setting up a register needs internet.')
  }
  const data = await res.json().catch(() => ({}))
  if (!res.ok) throw Object.assign(new Error(data.error?.message ?? `Request failed (${res.status}).`), { fields: data.error?.fields ?? {} })
  return data
}

// Setup: a manager signs in on this PC, picks the branch and register, and the PC becomes that register.
export default function Setup() {
  const [step, setStep] = useState('login')
  const [creds, setCreds] = useState({ username: '', password: '' })
  const [token, setToken] = useState(null)
  const [branches, setBranches] = useState([])
  const [branch, setBranch] = useState('')
  const [registers, setRegisters] = useState(null)
  const [registerId, setRegisterId] = useState('')
  const [name, setName] = useState('')
  const [busy, setBusy] = useState(false)
  const [error, setError] = useState(null)

  const run = (fn) => async (arg) => {
    arg?.preventDefault?.()
    setBusy(true)
    setError(null)
    try {
      await fn(arg)
    } catch (err) {
      setError(err)
    } finally {
      setBusy(false)
    }
  }

  const login = run(async () => {
    const s = await call('/iam/auth/login', { method: 'POST', body: creds })
    const list = await call('/org/branches?limit=200', { token: s.access_token })
    setToken(s.access_token)
    setBranches(list.data.filter((b) => b.status === 'active'))
    setStep('register')
  })
  const pickBranch = run(async (id) => {
    setBranch(id)
    setRegisterId('')
    setRegisters(id ? (await call('/org/registers', { token, branch: id })).data.filter((r) => r.status === 'active') : null)
  })
  const finish = run(async () => {
    const reg = registers.find((r) => r.id === registerId)
    const res = await call('/possync/devices', { token, branch, method: 'POST', body: { register_id: registerId, name: name || `Counter PC ${reg.code}` } })
    await registerDevice({ token: res.token, device_id: res.device.id, register_id: registerId, branch_id: branch })
    // The manager's back-office session isn't needed on the counter PC.
    await fetch(`${API}/iam/auth/logout`, { method: 'POST' }).catch(() => {})
    usePos.setState({ device: await loadDevice(), setup: await loadSetup() })
    startSync()
  })

  if (step === 'login') {
    return (
      <Step title="Set up this PC as a register" description="A manager signs in once. This needs an internet connection.">
        <form className="flex flex-col gap-4" onSubmit={login}>
          <PosInput label="Username" autoComplete="off" value={creds.username} onChange={(e) => setCreds({ ...creds, username: e.target.value })} />
          <PosInput label="Password" type="password" autoComplete="off" value={creds.password} onChange={(e) => setCreds({ ...creds, password: e.target.value })} />
          {error && <p role="alert" className="text-sm text-danger">{error.message}</p>}
          <PosButton type="submit" variant="primary" disabled={busy || !creds.username || !creds.password}>Sign in</PosButton>
        </form>
      </Step>
    )
  }
  const select = 'h-10 w-full rounded-sm border border-border-strong bg-surface px-3 text-base'
  return (
    <Step title="Choose the register" description="This PC will sync as the register you choose. Each register can be set up on one PC at a time.">
      <form className="flex flex-col gap-4" onSubmit={finish}>
        <div className="flex flex-col gap-1.5">
          <label htmlFor="pos-branch" className="text-[13px] font-medium text-ink-secondary">Branch</label>
          <select id="pos-branch" className={select} value={branch} onChange={(e) => pickBranch(e.target.value)}>
            <option value="">Choose a branch</option>
            {branches.map((b) => (
              <option key={b.id} value={b.id}>{b.name} ({b.code})</option>
            ))}
          </select>
        </div>
        {registers && (
          <div className="flex flex-col gap-1.5">
            <label htmlFor="pos-register" className="text-[13px] font-medium text-ink-secondary">Register</label>
            <select id="pos-register" className={select} value={registerId} onChange={(e) => setRegisterId(e.target.value)}>
              <option value="">{registers.length ? 'Choose a register' : 'This branch has no registers'}</option>
              {registers.map((r) => (
                <option key={r.id} value={r.id}>{r.name} ({r.code})</option>
              ))}
            </select>
          </div>
        )}
        <PosInput label="Name of this PC" placeholder="e.g. Counter 1 PC" hint="Shown on the register status page." value={name} onChange={(e) => setName(e.target.value)} />
        {error && <p role="alert" className="text-sm text-danger">{error.message}</p>}
        <PosButton type="submit" variant="primary" disabled={busy || !registerId}>{busy ? 'Downloading products…' : 'Set up register'}</PosButton>
      </form>
    </Step>
  )
}
