// Records the register creates. Each write stores the record and its outbox entry in one
// transaction, so nothing is ever saved locally without being queued for the server.
import { db, getMeta, setMeta } from './db'
import { refreshPending, requestSync } from './sync'

let chain = Promise.resolve()
// serial runs writes one at a time, so receipt numbers never collide.
const serial = (fn) => (chain = chain.then(fn, fn))

const now = () => new Date().toISOString()
const outbox = (id, type, payload) => ['INSERT INTO outbox (id, type, payload, created_at) VALUES (?, ?, ?, ?)', [id, type, JSON.stringify(payload), now()]]

async function commit(stmts) {
  await db.tx(stmts)
  await refreshPending()
  requestSync()
}

export const openShift = ({ cashierId, float }) =>
  serial(async () => {
    const shift = { id: crypto.randomUUID(), cashier_id: cashierId, opened_at: now(), opening_float: float }
    await commit([
      ['INSERT INTO shifts (id, status, opened_at, doc) VALUES (?, ?, ?, ?)', [shift.id, 'open', shift.opened_at, JSON.stringify(shift)]],
      outbox(shift.id, 'shift_open', shift),
    ])
    return shift
  })

// addSale numbers and stores a completed sale: <BRANCH>-<REGISTER>-<SEQ>.
export const addSale = (sale, setup) =>
  serial(async () => {
    const seq = ((await getMeta('receipt_seq')) ?? 0) + 1
    const doc = { ...sale, number: `${setup.branch.code}-${setup.register.code}-${String(seq).padStart(6, '0')}`, at: now() }
    const id = crypto.randomUUID()
    await commit([
      setMeta('receipt_seq', seq),
      ['INSERT INTO sales (id, number, shift_id, at, status, total, doc) VALUES (?, ?, ?, ?, ?, ?, ?)', [id, doc.number, doc.shift_id, doc.at, 'completed', doc.totals.total, JSON.stringify(doc)]],
      outbox(id, 'sale', doc),
    ])
    return { id, ...doc }
  })

export const voidSale = (sale, { by, approvedBy, reason }) =>
  serial(async () => {
    const v = { sale_id: sale.id, at: now(), by, approved_by: approvedBy, reason }
    await commit([["UPDATE sales SET status = 'voided' WHERE id = ? AND status = 'completed'", [sale.id]], outbox(crypto.randomUUID(), 'void', v)])
    return v
  })

// addReturn numbers a return from its own sequence: <BRANCH>-<REGISTER>-R<SEQ>.
export const addReturn = (ret, setup) =>
  serial(async () => {
    const seq = ((await getMeta('return_seq')) ?? 0) + 1
    const id = crypto.randomUUID()
    const doc = { ...ret, number: `${setup.branch.code}-${setup.register.code}-R${String(seq).padStart(6, '0')}`, at: now() }
    await commit([
      setMeta('return_seq', seq),
      ['INSERT INTO returns (id, sale_id, shift_id, doc) VALUES (?, ?, ?, ?)', [id, doc.sale_id, doc.shift_id, JSON.stringify({ id, ...doc })]],
      outbox(id, 'return', doc),
    ])
    return { id, ...doc }
  })

export const addCashMovement = (m) =>
  serial(async () => {
    const id = crypto.randomUUID()
    const doc = { ...m, at: now() }
    await commit([['INSERT INTO cash_movements (id, shift_id, doc) VALUES (?, ?, ?)', [id, doc.shift_id, JSON.stringify(doc)]], outbox(id, 'cash_movement', doc)])
    return doc
  })

export const closeShift = (shift, close) =>
  serial(async () => {
    const doc = { ...close, shift_id: shift.id, closed_at: now() }
    await commit([
      ["UPDATE shifts SET status = 'closed', doc = json_set(doc, '$.close', json(?)) WHERE id = ?", [JSON.stringify(doc), shift.id]],
      outbox(crypto.randomUUID(), 'shift_close', doc),
    ])
    return doc
  })

export const holdOrder = (label, cart) => db.run('INSERT INTO held (id, label, created_at, doc) VALUES (?, ?, ?, ?)', [crypto.randomUUID(), label, now(), JSON.stringify(cart)])
export const dropHeld = (id) => db.run('DELETE FROM held WHERE id = ?', [id])
