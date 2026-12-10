import { mkdtempSync, rmSync } from 'node:fs'
import { tmpdir } from 'node:os'
import { join } from 'node:path'
import { chromium, expect, test } from '@playwright/test'

// A full shift with the network cut halfway and the browser closed and reopened offline.
// Nothing may be lost or doubled: the server's reading, stock and exceptions must match
// what was rung up. Runs against a dev database: it creates its own register and users.

const BASE = process.env.E2E_BASE_URL ?? 'http://localhost:4173'
const API = process.env.E2E_API_URL ?? 'http://localhost:8080/api/v1'
const OWNER_PASSWORD = process.env.E2E_OWNER_PASSWORD ?? process.env.BOOTSTRAP_OWNER_PASSWORD
const CASHIER = { username: 'e2e.cashier', name: 'Test cashier', pin: '2468', role: 'Cashier' }
const REGISTER_NAME = 'Test register'
const MANAGER = { username: 'e2e.manager', name: 'Test manager', pin: '1357', role: 'Branch Manager' }

const money = (text) => Math.round(Number(text.replace(/[^\d.-]/g, '')) * 100)

async function api(path, { token, branch, method = 'GET', body } = {}) {
  const res = await fetch(API + path, {
    method,
    headers: { 'Content-Type': 'application/json', ...(token && { Authorization: `Bearer ${token}` }), ...(branch && { 'X-Branch-ID': branch }) },
    body: body && JSON.stringify(body),
  })
  const text = await res.text()
  if (!res.ok) throw new Error(`${method} ${path}: ${res.status} ${text}`)
  return text ? JSON.parse(text) : null
}

// fixtures makes sure the test register and users exist, frees the register and sets the PINs.
async function fixtures() {
  const { access_token: token } = await api('/iam/auth/login', { method: 'POST', body: { username: 'owner', password: OWNER_PASSWORD } })
  const branch = (await api('/org/branches?limit=200', { token })).data.find((b) => b.status === 'active')
  const as = { token, branch: branch.id }
  // A fresh register each run, so a run that died mid-shift can't leave an open shift behind.
  for (const r of (await api('/possync/registers', as)).data.filter((x) => x.register.name === REGISTER_NAME)) {
    if (r.device) await api(`/possync/devices/${r.device.id}/revoke`, { ...as, method: 'POST' })
    await api(`/org/registers/${r.register.id}`, { ...as, method: 'PUT', body: { code: r.register.code, name: REGISTER_NAME, status: 'archived' } })
  }
  const code = `E${Date.now().toString(36).slice(-5).toUpperCase()}`
  const register = await api('/org/registers', { ...as, method: 'POST', body: { code, name: REGISTER_NAME } })
  const roles = (await api('/iam/roles', { token })).data
  const users = (await api('/iam/users?limit=200', { token })).data
  for (const u of [CASHIER, MANAGER]) {
    let user = users.find((x) => x.username === u.username)
    user ??= await api('/iam/users', {
      token,
      method: 'POST',
      body: { username: u.username, name: u.name, password: crypto.randomUUID(), role_id: roles.find((r) => r.name === u.role).id, branch_ids: [branch.id] },
    })
    await api(`/iam/users/${user.id}/pin`, { token, method: 'POST', body: { pin: u.pin } })
  }
  const products = (await api('/catalog/products?status=active&track_stock=true&limit=200', { token })).data
    .filter((p) => !['kg', 'g', 'l', 'ml', 'm'].includes(p.unit))
    .slice(0, 3)
  if (products.length < 3) throw new Error('The test needs three active, stock-tracked products sold by the piece.')
  const stock = async () => Object.fromEntries(await Promise.all(products.map(async (p) => [p.id, (await api(`/inventory/stock/${p.id}`, as)).qty])))
  return { token, branch, register, products, stock, as }
}

// launch opens the register's browser profile. Persistent storage is the browser's call and
// headless Chromium never grants it, so the test grants it.
async function launch(profile, offline = false) {
  const ctx = await chromium.launchPersistentContext(profile, { baseURL: BASE, offline, viewport: { width: 1366, height: 768 } })
  await ctx.addInitScript(() => {
    navigator.storage.persist = async () => true
    navigator.storage.persisted = async () => true
  })
  const page = ctx.pages()[0] ?? (await ctx.newPage())
  page.on('dialog', (d) => d.accept())
  return { ctx, page }
}

async function pin(page, digits) {
  for (const d of digits) await page.getByRole('button', { name: d, exact: true }).click()
  await page.getByRole('button', { name: 'Enter' }).click()
}

async function approve(page) {
  await page.getByRole('button', { name: MANAGER.name }).click()
  await pin(page, MANAGER.pin)
}

// ring adds the items (each a search term, "2*SKU" for quantities) and takes exact cash.
async function ring(page, items) {
  const search = page.getByLabel('Scan or search products')
  for (const item of items) {
    await search.fill(item)
    await search.press('Enter')
    await expect(search).toHaveValue('')
  }
  const pay = page.getByRole('button', { name: /^Pay / })
  await expect(pay).toBeEnabled()
  const total = money(await pay.innerText())
  await page.keyboard.press('F12')
  await page.getByRole('button', { name: 'Exact' }).click()
  await page.getByRole('button', { name: /Complete sale/ }).click()
  const done = page.getByRole('dialog', { name: /Sale .* complete/ })
  await expect(done).toBeVisible()
  const number = (await done.getAttribute('aria-label')).split(' ')[1]
  await page.keyboard.press('Enter')
  await expect(done).toBeHidden()
  return { number, total }
}

async function signIn(page, user) {
  await page.getByRole('button', { name: user.name }).click()
  await pin(page, user.pin)
}

async function openMenu(page) {
  await page.keyboard.press('F10')
  await expect(page.getByRole('dialog', { name: 'Menu' })).toBeVisible()
}

test('a shift survives losing the network and a browser restart', async () => {
  const f = await fixtures()
  const before = await f.stock()
  const startedAt = new Date()
  const [a, b, c] = f.products
  const FLOAT = 200000
  const DROP = 10000
  const profile = mkdtempSync(join(tmpdir(), 'pos-e2e-'))

  let { ctx, page } = await launch(profile)
  await page.goto('/pos')

  // Set up this browser as the test register.
  await page.getByLabel('Username').fill('owner')
  await page.getByLabel('Password', { exact: true }).fill(OWNER_PASSWORD)
  await page.getByRole('button', { name: 'Sign in' }).click()
  await page.getByLabel('Branch').selectOption(f.branch.id)
  await page.getByLabel('Register').selectOption(f.register.id)
  await page.getByLabel('Name of this PC').fill('E2E browser')
  await page.getByRole('button', { name: 'Set up register' }).click()

  await signIn(page, CASHIER)
  await page.getByLabel('Opening float').fill(String(FLOAT / 100))
  await page.getByRole('button', { name: 'Open shift' }).click()

  // Online half.
  const sales = []
  sales.push(await ring(page, [a.sku]))
  sales.push(await ring(page, [`2*${b.sku}`]))
  await expect(page.getByText('Online', { exact: true })).toBeVisible({ timeout: 30_000 })
  // The app must be fully cached before the network goes.
  await page.evaluate(() => navigator.serviceWorker.ready)

  // Network cut.
  await ctx.setOffline(true)
  await page.evaluate(() => dispatchEvent(new Event('offline')))
  const voided = await ring(page, [c.sku])
  sales.push(await ring(page, [a.sku, b.sku]))
  await expect(page.getByRole('dialog', { name: 'No internet connection' })).toBeVisible()
  await page.getByRole('button', { name: 'I understand' }).click()
  await expect(page.getByText(/Offline for \d+ min · \d+ sales? not yet synced/)).toBeVisible()

  // Void, return and cash drop offline, approved by a manager PIN checked on this PC.
  await openMenu(page)
  await page.getByRole('button', { name: 'Sales and returns' }).click()
  await page.getByRole('row', { name: new RegExp(voided.number) }).click()
  await page.getByRole('button', { name: 'Void sale' }).click()
  await page.getByLabel('Reason').fill('Rung up by mistake')
  await page.getByRole('button', { name: 'Void sale' }).click()
  await approve(page)
  await page.getByRole('row', { name: new RegExp(sales[1].number) }).click()
  await page.getByRole('button', { name: 'Return items' }).click()
  await page.getByLabel(`Return quantity of ${b.name}`).fill('1')
  await page.getByLabel('Reason').fill('Damaged')
  const refundButton = page.getByRole('button', { name: /^Refund .* cash$/ })
  await expect(refundButton).not.toHaveText('Refund 0.00 cash')
  const refund = money(await refundButton.innerText())
  await refundButton.click()
  await approve(page)
  await expect(page.getByRole('dialog')).toHaveCount(0)

  await openMenu(page)
  await page.getByRole('button', { name: 'Cash drop' }).click()
  await page.getByLabel('Amount').fill(String(DROP / 100))
  await page.getByRole('button', { name: 'Record cash drop' }).click()
  await expect(page.getByRole('dialog')).toHaveCount(0)

  // Browser closed and opened again, still offline.
  await ctx.close()
  ;({ ctx, page } = await launch(profile, true))
  await page.goto('/pos')
  await expect(page.getByRole('dialog', { name: 'No internet connection' })).toBeVisible()
  await page.getByRole('button', { name: 'I understand' }).click()
  await signIn(page, CASHIER)
  sales.push(await ring(page, [a.sku]))

  // Back online: everything syncs.
  await ctx.setOffline(false)
  await page.evaluate(() => dispatchEvent(new Event('online')))
  await expect(page.getByText('All sales synced')).toBeVisible({ timeout: 60_000 })

  // Blind close, counting exactly what should be there.
  const expected = FLOAT + sales.reduce((n, s) => n + s.total, 0) - refund - DROP
  await openMenu(page)
  await page.getByRole('button', { name: 'Close shift' }).click()
  const counted = page.getByLabel('Cash counted')
  if (await counted.count()) await counted.fill((expected / 100).toFixed(2))
  else {
    let left = expected
    for (const d of [100000, 50000, 20000, 10000, 5000, 2000, 1000, 500, 100, 25]) {
      const n = Math.floor(left / d)
      left -= n * d
      const label = new Intl.NumberFormat('en-US', { minimumFractionDigits: 2 }).format(d / 100).replace('.', '\\.')
      if (n) await page.getByLabel(new RegExp(`^\\D*${label}$`)).fill(String(n))
    }
    expect(left, 'expected cash must be countable in coins').toBe(0)
  }
  await page.getByRole('button', { name: 'Continue' }).click()
  await expect(page.getByText('Balanced')).toBeVisible()
  await page.getByRole('button', { name: 'Close shift and print Z-reading' }).click()
  await expect(page.getByRole('heading', { name: 'Sign in' })).toBeVisible({ timeout: 60_000 })
  await expect(page.getByText('Online', { exact: true })).toBeVisible({ timeout: 30_000 })
  await ctx.close()
  rmSync(profile, { recursive: true, force: true })

  // The server's view of the shift.
  const shift = (await api(`/sales/shifts?register_id=${f.register.id}&limit=1`, f.as)).data[0]
  const { shift: closed, reading } = await api(`/sales/shifts/${shift.id}`, f.as)
  expect(closed.status).toBe('closed')
  expect(reading.sales_count).toBe(sales.length)
  expect(reading.void_count).toBe(1)
  expect(reading.return_count).toBe(1)
  expect(reading.refund_total).toBe(refund)
  expect(reading.drops).toBe(DROP)
  expect(reading.expected_cash).toBe(expected)
  expect(reading.over_short).toBe(0)

  const after = await f.stock()
  // a: one in each of three sales; b: two, then one more, one returned to stock; c: sold and voided.
  expect(after[a.id] - before[a.id]).toBe(-3000)
  expect(after[b.id] - before[b.id]).toBe(-2000)
  expect(after[c.id] - before[c.id]).toBe(0)

  const exceptions = (await api('/sales/exceptions?status=open&limit=200', f.as)).data
  expect(exceptions.filter((e) => e.register_id === f.register.id && new Date(e.created_at) >= startedAt)).toEqual([])
})
