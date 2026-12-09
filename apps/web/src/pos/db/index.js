// Main-thread client of the local database worker. Every call returns a promise.
let worker
let seq = 0
const waiting = new Map()

function call(msg) {
  if (!worker) {
    worker = new Worker(new URL('./worker.js', import.meta.url), { type: 'module' })
    worker.onmessage = ({ data }) => {
      const p = waiting.get(data.id)
      waiting.delete(data.id)
      if (data.error) p.reject(Object.assign(new Error(data.error.message), { name: data.error.name }))
      else p.resolve(data.result)
    }
  }
  return new Promise((resolve, reject) => {
    const id = ++seq
    waiting.set(id, { resolve, reject })
    worker.postMessage({ id, ...msg })
  })
}

export const db = {
  all: (sql, params = []) => call({ op: 'all', sql, params }),
  get: async (sql, params = []) => (await call({ op: 'all', sql, params }))[0],
  run: (sql, params = []) => call({ op: 'run', sql, params }),
  // tx runs [sql, params] statements atomically: all apply or none do.
  tx: (stmts) => call({ op: 'tx', stmts }),
  wipe: () => call({ op: 'wipe' }),
}

export async function getMeta(key) {
  const row = await db.get('SELECT value FROM meta WHERE key = ?', [key])
  return row ? JSON.parse(row.value) : undefined
}

export const setMeta = (key, value) => ['INSERT INTO meta (key, value) VALUES (?, ?) ON CONFLICT (key) DO UPDATE SET value = excluded.value', [key, JSON.stringify(value)]]
