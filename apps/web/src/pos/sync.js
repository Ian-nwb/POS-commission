// Background sync: pushes the outbox to the server in order and pulls the change feed into the
// local copy. The till never waits on it; being online only means records leave sooner.
import { create } from 'zustand'
import pkg from '../../package.json'
import { db, getMeta, setMeta } from './db'

const BASE = '/api/v1/possync'
const BATCH = 200
const EVERY = 30_000
export const APP_VERSION = pkg.version

export const useSync = create(() => ({
  online: navigator.onLine,
  offlineSince: navigator.onLine ? null : Date.now(),
  syncing: false,
  pending: 0,
  pendingSales: 0,
  oldestPendingAt: null,
  lastSyncAt: null,
  error: null, // last failure the server returned, not a network drop
  revoked: false,
  persisted: null,
}))

class DeviceError extends Error {}

async function request(method, path, body) {
  const device = await getMeta('device')
  if (!device) throw new DeviceError('This PC is not set up as a register.')
  let res
  try {
    res = await fetch(BASE + path, {
      method,
      headers: { Authorization: `Device ${device.token}`, 'Content-Type': 'application/json' },
      body: body && JSON.stringify(body),
    })
  } catch {
    throw Object.assign(new Error('offline'), { offline: true })
  }
  const data = await res.json().catch(() => ({}))
  if (res.status === 401) {
    useSync.setState({ revoked: true })
    throw new DeviceError(data.error?.message ?? 'This register was revoked.')
  }
  if (!res.ok) throw new Error(data.error?.message ?? `Sync failed (${res.status}).`)
  return data
}

export async function refreshPending() {
  const row = await db.get("SELECT COUNT(*) AS n, SUM(type = 'sale') AS sales, MIN(created_at) AS oldest FROM outbox WHERE synced_at IS NULL")
  useSync.setState({ pending: row.n, pendingSales: row.sales ?? 0, oldestPendingAt: row.oldest })
  return row.n
}

async function push() {
  for (;;) {
    const rows = await db.all('SELECT seq, id, type, payload, created_at FROM outbox WHERE synced_at IS NULL ORDER BY seq LIMIT ?', [BATCH])
    if (!rows.length) return
    const { pending, oldestPendingAt, persisted } = useSync.getState()
    const res = await request('POST', '/push', {
      device: { app_version: APP_VERSION, pending, oldest_pending_at: oldestPendingAt, persisted },
      records: rows.map((r) => ({ id: r.id, type: r.type, payload: JSON.parse(r.payload) })),
    })
    const now = new Date().toISOString()
    const stmts = res.results.map((r) =>
      r.status === 'retry'
        ? ['UPDATE outbox SET attempts = attempts + 1, last_error = ? WHERE id = ?', [r.message ?? null, r.id]]
        : ['UPDATE outbox SET synced_at = ?, last_error = NULL WHERE id = ?', [now, r.id]],
    )
    await db.tx(stmts)
    await refreshPending()
    // Records waiting on others the server hasn't got yet go again on the next cycle.
    if (res.results.every((r) => r.status === 'retry') || rows.length < BATCH) return
  }
}

function applyPage(page) {
  // A replacement PC carries on the register's numbering; the local sequence never goes back.
  const bump = (key, seq) => ['INSERT INTO meta (key, value) VALUES (?, ?) ON CONFLICT (key) DO UPDATE SET value = max(CAST(value AS INTEGER), excluded.value)', [key, seq ?? 0]]
  const stmts = [setMeta('setup', page.setup), bump('receipt_seq', page.setup.register.last_sale_seq), bump('return_seq', page.setup.register.last_return_seq)]
  for (const p of page.products) {
    const search = [p.sku, p.name, ...(p.barcodes ?? [])].join(' ').toLowerCase()
    stmts.push(
      [
        `INSERT INTO products (id, sku, name, category_id, unit, fractional, price, tax_rate_id, track_stock, active, search, updated_at)
         VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
         ON CONFLICT (id) DO UPDATE SET sku = excluded.sku, name = excluded.name, category_id = excluded.category_id,
           unit = excluded.unit, fractional = excluded.fractional, price = excluded.price, tax_rate_id = excluded.tax_rate_id,
           track_stock = excluded.track_stock, active = excluded.active, search = excluded.search, updated_at = excluded.updated_at`,
        [p.id, p.sku, p.name, p.category_id, p.unit, +p.fractional, p.price, p.tax_rate_id, +p.track_stock, +p.active, search, p.updated_at],
      ],
      ['DELETE FROM barcodes WHERE product_id = ?', [p.id]],
      ...(p.barcodes ?? []).map((code) => ['INSERT OR REPLACE INTO barcodes (code, product_id) VALUES (?, ?)', [code, p.id]]),
    )
  }
  for (const c of page.categories) {
    stmts.push(['INSERT OR REPLACE INTO categories (id, name, active) VALUES (?, ?, ?)', [c.id, c.name, +c.active]])
  }
  for (const m of page.promos) stmts.push(['INSERT OR REPLACE INTO promos (id, doc) VALUES (?, ?)', [m.id, JSON.stringify(m)]])
  for (const s of page.stock) stmts.push(['INSERT OR REPLACE INTO stock (product_id, qty, updated_at) VALUES (?, ?, ?)', [s.product_id, s.qty, s.updated_at]])
  stmts.push(setMeta('cursor', page.cursor), setMeta('last_pull_at', page.server_time))
  return db.tx(stmts) // the cursor moves only with the rows it covers
}

async function pull() {
  for (;;) {
    const cursor = (await getMeta('cursor')) ?? ''
    const page = await request('GET', `/changes?cursor=${encodeURIComponent(cursor)}`)
    await applyPage(page)
    if (!page.more) return
  }
}

let running = null
let timer = null
let failures = 0

// syncNow pushes then pulls. A call during a run shares it and also asks for another run right
// after, since the running push may already be past a record written meanwhile.
let again = false
export function syncNow() {
  if (running) again = true
  running ??= (async () => {
    again = false
    useSync.setState({ syncing: true })
    try {
      await refreshPending()
      await push()
      await pull()
      failures = 0
      useSync.setState({ online: true, offlineSince: null, error: null, lastSyncAt: Date.now() })
    } catch (e) {
      failures++
      if (e.offline) useSync.setState((s) => ({ online: false, offlineSince: s.offlineSince ?? Date.now() }))
      else useSync.setState({ online: true, offlineSince: null, error: e.message })
    } finally {
      useSync.setState({ syncing: false })
      running = null
      schedule(again && !failures ? 0 : undefined)
    }
  })()
  return running
}

// schedule only ever brings the next sync forward: a later request must not cancel a sooner one.
let due = Infinity
function schedule(ms = failures ? Math.min(EVERY, 2_000 * 2 ** failures) : EVERY) {
  if (Date.now() + ms >= due) return
  clearTimeout(timer)
  due = Date.now() + ms
  timer = setTimeout(() => {
    due = Infinity
    syncNow()
  }, ms)
}

// requestSync asks for a sync soon, e.g. right after a sale.
export const requestSync = () => schedule(300)

export function startSync() {
  addEventListener('online', requestSync)
  addEventListener('offline', () => useSync.setState((s) => ({ online: false, offlineSince: s.offlineSince ?? Date.now() })))
  return syncNow()
}

// ---- Registration ----

// registerDevice stores a register's device token and pulls everything for it.
export async function registerDevice(device) {
  await db.tx([setMeta('device', device), ['DELETE FROM meta WHERE key = ?', ['cursor']]])
  useSync.setState({ revoked: false })
  await pull()
  useSync.setState({ online: true, lastSyncAt: Date.now() })
}

// ---- Emergency export ----

const hex = (buf) => [...new Uint8Array(buf)].map((b) => b.toString(16).padStart(2, '0')).join('')

// emergencyExport returns the unsynced records as a file the back office can import. It is signed
// with HMAC-SHA256 keyed by the SHA-256 of the device token, as the server checks it.
export async function emergencyExport() {
  const device = await getMeta('device')
  const rows = await db.all('SELECT id, type, payload FROM outbox WHERE synced_at IS NULL ORDER BY seq')
  const payload = JSON.stringify({
    device_id: device.device_id,
    exported_at: new Date().toISOString(),
    records: rows.map((r) => ({ id: r.id, type: r.type, payload: JSON.parse(r.payload) })),
  })
  const enc = new TextEncoder()
  const key = await crypto.subtle.importKey('raw', await crypto.subtle.digest('SHA-256', enc.encode(device.token)), { name: 'HMAC', hash: 'SHA-256' }, false, ['sign'])
  const signature = hex(await crypto.subtle.sign('HMAC', key, enc.encode(payload)))
  return { count: rows.length, blob: new Blob([JSON.stringify({ payload, signature })], { type: 'application/json' }) }
}
