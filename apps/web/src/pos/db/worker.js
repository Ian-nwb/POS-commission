// SQLite on the Origin Private File System (opfs-sahpool VFS), in a worker so queries never block
// the till. Messages: { id, op: 'all' | 'run' | 'tx' | 'wipe', sql, params, stmts }.
import sqlite3InitModule from '@sqlite.org/sqlite-wasm'
import { migrations } from './schema'

let db
let pool

async function open() {
  const sqlite3 = await sqlite3InitModule()
  pool = await sqlite3.installOpfsSAHPoolVfs({ name: 'pos', initialCapacity: 6 })
  db = new pool.OpfsSAHPoolDb('/pos.sqlite3')
  db.exec('PRAGMA journal_mode = DELETE; PRAGMA foreign_keys = ON;')
  migrate()
}

function migrate() {
  const version = db.selectValue('PRAGMA user_version')
  for (let v = version; v < migrations.length; v++) {
    db.transaction(() => {
      db.exec(migrations[v])
      db.exec(`PRAGMA user_version = ${v + 1}`)
    })
  }
}

const all = (sql, params) => db.selectObjects(sql, params)
const run = (sql, params) => {
  db.exec({ sql, bind: params })
  return { changes: db.changes() }
}

const ready = open()

self.onmessage = async ({ data: m }) => {
  try {
    await ready
    let result
    if (m.op === 'all') result = all(m.sql, m.params)
    else if (m.op === 'run') result = run(m.sql, m.params)
    else if (m.op === 'tx') result = db.transaction(() => m.stmts.map(([sql, params]) => run(sql, params)))
    else if (m.op === 'wipe') {
      db.close()
      await pool.wipeFiles()
      await open()
      result = true
    } else throw new Error(`unknown op ${m.op}`)
    self.postMessage({ id: m.id, result })
  } catch (e) {
    self.postMessage({ id: m.id, error: { name: e.name, message: e.message } })
  }
}
