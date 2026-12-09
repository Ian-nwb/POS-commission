import { useState } from 'react'
import { CircleCheck, CircleX, Printer, Play } from 'lucide-react'
import { Button } from '@/shared/ui/Button'
import { db } from './db'
import { compute, loadEngine } from './engine'
import { printHtml } from './print'

// Register check: measures what the POS depends on, on the PC it will run on. Used when setting
// up a counter PC; the results go into the setup notes.
const ms = (t) => `${Math.round(performance.now() - t)} ms`

async function storage() {
  const persisted = (await navigator.storage?.persisted?.()) ?? false
  const granted = persisted || ((await navigator.storage?.persist?.()) ?? false)
  const est = await navigator.storage?.estimate?.()
  const gb = (n) => `${(n / 1e9).toFixed(1)} GB`
  return [
    ['Persistent storage', granted ? 'Granted' : 'Not granted', granted],
    ['Storage quota', est ? `${gb(est.usage)} used of ${gb(est.quota)}` : 'Unknown', !!est],
  ]
}

async function sqlite() {
  const N = 20_000
  let t = performance.now()
  await db.run('DROP TABLE IF EXISTS check_products')
  await db.run('CREATE TABLE check_products (id TEXT PRIMARY KEY, sku TEXT, name TEXT, search TEXT, price INTEGER)')
  const opened = ms(t)
  const stmts = []
  for (let i = 0; i < N; i++) {
    const name = `Item ${i} ${['rice', 'coffee', 'soap', 'bread', 'sardines'][i % 5]} ${i % 97}g`
    stmts.push(['INSERT INTO check_products VALUES (?, ?, ?, ?, ?)', [`p${i}`, `SKU${i}`, name, `sku${i} ${name.toLowerCase()} 48000${i}`, 1000 + i]])
  }
  t = performance.now()
  await db.tx(stmts)
  const inserted = ms(t)
  t = performance.now()
  for (const q of ['coffee 4', 'sku1999', 'sardines 9', '4800012', 'soap']) {
    await db.all("SELECT id, name, price FROM check_products WHERE search LIKE '%' || ? || '%' LIMIT 30", [q])
  }
  const search = `${Math.round((performance.now() - t) / 5)} ms`
  t = performance.now()
  await db.get('SELECT * FROM check_products WHERE sku = ?', ['SKU12345'])
  const lookup = ms(t)
  await db.run('DROP TABLE check_products')
  return [
    ['Local database (OPFS)', `Opened in ${opened}`, true],
    ['Write 20,000 products', inserted, true],
    ['Search 20,000 products (average)', search, true],
    ['Look up by SKU', lookup, true],
  ]
}

async function engine() {
  let t = performance.now()
  await loadEngine()
  const loaded = ms(t)
  const input = {
    tax_inclusive: true,
    lines: Array.from({ length: 20 }, (_, i) => ({ product_id: `p${i}`, qty: 1000 * (1 + (i % 3)), price: 1000 + i * 37, tax_rate_bp: 1200 })),
    discounts: [{ type_id: 'd', method: 'percent', value: 500 }],
  }
  t = performance.now()
  for (let i = 0; i < 100; i++) await compute(input)
  return [
    ['Pricing engine load', loaded, true],
    ['Price a 20-line cart', `${((performance.now() - t) / 100).toFixed(1)} ms`, true],
  ]
}

const SAMPLE = `
  <h1>Register check</h1><p class="c">Sample receipt</p><hr>
  <div class="row"><span>Coke 1.5L x 2</span><span>184.00</span></div>
  <div class="row"><span>Brown sugar 0.69 kg</span><span>72.80</span></div><hr>
  <div class="row big"><span>TOTAL</span><span>256.80</span></div>
  <div class="row"><span>Cash</span><span>300.00</span></div><div class="row"><span>Change</span><span>43.20</span></div><hr>
  <p class="c">If this printed without a print dialog, silent printing works.</p>`

export default function CheckPage() {
  const [rows, setRows] = useState([])
  const [running, setRunning] = useState(false)
  const [error, setError] = useState(null)
  const run = async () => {
    setRunning(true)
    setError(null)
    setRows([['Browser', navigator.userAgent.match(/(Edg|Chrome|Firefox)\/[\d.]+/)?.[0] ?? navigator.userAgent, true]])
    try {
      for (const step of [storage, sqlite, engine]) {
        const r = await step()
        setRows((x) => [...x, ...r])
      }
    } catch (e) {
      setError(`${e.name}: ${e.message}`)
    } finally {
      setRunning(false)
    }
  }

  return (
    <div className="min-h-screen bg-canvas p-6">
      <div className="mx-auto flex max-w-3xl flex-col gap-4">
        <div>
          <h1 className="text-lg font-semibold">Register check</h1>
          <p className="mt-1 text-sm text-ink-secondary">
            Checks that this PC and browser can run the POS: local storage, database speed, the pricing engine and receipt printing.
          </p>
        </div>
        <div className="flex gap-2">
          <Button variant="primary" icon={Play} loading={running} onClick={run}>Run checks</Button>
          <Button icon={Printer} onClick={() => printHtml(SAMPLE, 80)}>Print 80 mm sample</Button>
          <Button icon={Printer} onClick={() => printHtml(SAMPLE, 58)}>Print 58 mm sample</Button>
        </div>
        {error && <p role="alert" className="text-sm text-danger">{error}</p>}
        {rows.length > 0 && (
          <table className="w-full rounded-md border border-border bg-surface text-sm">
            <tbody>
              {rows.map(([k, v, ok]) => (
                <tr key={k} className="h-10 border-t border-border first:border-t-0">
                  <td className="w-8 px-3">{ok ? <CircleCheck size={16} className="text-success" aria-label="OK" /> : <CircleX size={16} className="text-danger" aria-label="Problem" />}</td>
                  <td className="px-3 text-ink-secondary">{k}</td>
                  <td className="tabular px-3 text-right">{v}</td>
                </tr>
              ))}
            </tbody>
          </table>
        )}
      </div>
    </div>
  )
}
