import { useSession } from '@/shared/auth/session'

const BASE = '/api/v1'

export class ApiError extends Error {
  constructor(status, body) {
    const e = body?.error ?? {}
    super(e.message || `Request failed (${status}).`)
    this.status = status
    this.code = e.code
    this.fields = e.fields ?? {}
  }
}

let refreshing = null
let refreshTimer = null

function scheduleRefresh(expiresAt) {
  clearTimeout(refreshTimer)
  const ms = new Date(expiresAt).getTime() - Date.now() - 60_000
  refreshTimer = setTimeout(() => refreshSession(), Math.max(ms, 5_000))
}

// refreshSession exchanges the refresh cookie for a new access token. Concurrent callers share one request.
export function refreshSession() {
  refreshing ??= fetch(`${BASE}/iam/auth/refresh`, { method: 'POST', credentials: 'same-origin' })
    .then(async (res) => {
      if (!res.ok) {
        useSession.getState().clear()
        return false
      }
      const data = await res.json()
      useSession.getState().setSession(data)
      scheduleRefresh(data.expires_at)
      return true
    })
    .catch(() => {
      useSession.getState().clear()
      return false
    })
    .finally(() => {
      refreshing = null
    })
  return refreshing
}

export function startSession(data) {
  useSession.getState().setSession(data)
  scheduleRefresh(data.expires_at)
}

export async function endSession() {
  clearTimeout(refreshTimer)
  await fetch(`${BASE}/iam/auth/logout`, { method: 'POST', credentials: 'same-origin' }).catch(() => {})
  useSession.getState().clear()
}

function buildUrl(path, query) {
  const params = new URLSearchParams()
  for (const [k, v] of Object.entries(query ?? {})) {
    if (v !== undefined && v !== null && v !== '') params.set(k, v)
  }
  const qs = params.toString()
  return `${BASE}${path}${qs ? `?${qs}` : ''}`
}

// branch overrides the selected branch for one call, e.g. a report filtered to another branch.
async function send(path, { method = 'GET', body, query, branch } = {}, retried = false) {
  const { token, branchId } = useSession.getState()
  const headers = {}
  if (token) headers.Authorization = `Bearer ${token}`
  if (branch ?? branchId) headers['X-Branch-ID'] = branch ?? branchId
  const form = body instanceof FormData
  if (body !== undefined && !form) headers['Content-Type'] = 'application/json'

  const res = await fetch(buildUrl(path, query), {
    method,
    headers,
    credentials: 'same-origin',
    body: body === undefined || form ? body : JSON.stringify(body),
  })
  if (res.status === 401 && !retried && token && (await refreshSession())) {
    return send(path, { method, body, query, branch }, true)
  }
  if (!res.ok) {
    const data = await res.json().catch(() => null)
    throw new ApiError(res.status, data)
  }
  return res
}

export async function api(path, opts) {
  const res = await send(path, opts)
  return res.status === 204 ? null : res.json()
}

// download fetches a file with auth headers and saves it using the server's filename.
// Pass opts ({ method, body }) for documents generated from a POST, e.g. label sheets.
export async function download(path, query, opts) {
  const res = await send(path, { query, ...opts })
  const blob = await res.blob()
  const name = /filename="?([^"]+)"?/.exec(res.headers.get('Content-Disposition') ?? '')?.[1] ?? 'export'
  const url = URL.createObjectURL(blob)
  const a = Object.assign(document.createElement('a'), { href: url, download: name })
  a.click()
  setTimeout(() => URL.revokeObjectURL(url), 1000)
}
