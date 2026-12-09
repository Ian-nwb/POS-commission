import { useId, useRef, useState } from 'react'
import { useQuery } from '@tanstack/react-query'
import { ScanBarcode } from 'lucide-react'
import { api } from '@/shared/api/client'
import { formatMoney } from '@/shared/lib/format'
import { useDebounced } from '@/shared/lib/forms'

const search = (q, trackedOnly, limit) =>
  api('/catalog/products', { query: { q, status: 'active', track_stock: trackedOnly ? 'true' : undefined, limit } })

/**
 * ProductPicker searches active products by name, SKU or barcode. A barcode scanner types the
 * code and presses Enter: an exact barcode or SKU match is picked immediately.
 */
export function ProductPicker({ onPick, trackedOnly = false, label = 'Add product', placeholder = 'Scan a barcode or search by name or SKU' }) {
  const id = useId()
  const input = useRef(null)
  const [q, setQ] = useState('')
  const [open, setOpen] = useState(false)
  const [active, setActive] = useState(0)
  const [note, setNote] = useState(null)
  const term = useDebounced(q.trim(), 200)
  const results = useQuery({
    queryKey: ['catalog', 'picker', term, trackedOnly],
    queryFn: () => search(term, trackedOnly, 8),
    enabled: term.length > 0,
  })
  const items = term ? (results.data?.data ?? []) : []

  const pick = (p) => {
    onPick(p)
    setQ('')
    setOpen(false)
    setNote(null)
    input.current?.focus()
  }

  const onKeyDown = async (e) => {
    if (e.key === 'ArrowDown' || e.key === 'ArrowUp') {
      e.preventDefault()
      setOpen(true)
      setActive((i) => (items.length ? (i + (e.key === 'ArrowDown' ? 1 : items.length - 1)) % items.length : 0))
    } else if (e.key === 'Escape') {
      setOpen(false)
    } else if (e.key === 'Enter') {
      e.preventDefault()
      const code = q.trim()
      if (!code) return
      // Scanners are faster than the debounce: look the code up directly.
      const res = await search(code, trackedOnly, 8)
      const exact = res.data.find((p) => p.barcodes?.includes(code) || p.sku === code.toUpperCase())
      if (exact) return pick(exact)
      if (open && items[active]) return pick(items[active])
      setNote(res.data.length ? 'No exact match. Choose a product from the list.' : `No product matches "${code}".`)
      setOpen(true)
    }
  }

  return (
    <div className="relative flex flex-col gap-1.5">
      <label htmlFor={id} className="text-[13px] leading-4 font-medium text-ink-secondary">{label}</label>
      <div className="relative">
        <ScanBarcode size={16} className="pointer-events-none absolute top-2 left-2.5 text-ink-muted" aria-hidden />
        <input
          ref={input}
          id={id}
          role="combobox"
          aria-expanded={open && items.length > 0}
          aria-controls={`${id}-list`}
          aria-autocomplete="list"
          autoComplete="off"
          value={q}
          placeholder={placeholder}
          onChange={(e) => {
            setQ(e.target.value)
            setOpen(true)
            setActive(0)
            setNote(null)
          }}
          onFocus={() => setOpen(true)}
          onBlur={() => setTimeout(() => setOpen(false), 150)}
          onKeyDown={onKeyDown}
          className="h-8 w-full rounded-sm border border-border-strong bg-surface pr-2.5 pl-8 text-sm placeholder:text-ink-muted"
        />
      </div>
      {note && <p className="text-xs text-ink-muted">{note}</p>}
      {open && items.length > 0 && (
        <ul id={`${id}-list`} role="listbox" className="absolute top-full z-30 mt-1 w-full overflow-hidden rounded-md border border-border bg-surface py-1 shadow-float">
          {items.map((p, i) => (
            <li
              key={p.id}
              role="option"
              aria-selected={i === active}
              onMouseDown={(e) => {
                e.preventDefault()
                pick(p)
              }}
              onMouseEnter={() => setActive(i)}
              className={`flex cursor-pointer items-center gap-3 px-3 py-1.5 text-sm ${i === active ? 'bg-accent-subtle' : ''}`}
            >
              <span className="w-28 shrink-0 truncate font-mono text-[13px] text-ink-secondary">{p.sku}</span>
              <span className="flex-1 truncate">{p.name}</span>
              <span className="tabular text-ink-secondary">{formatMoney(p.price)} / {p.unit}</span>
            </li>
          ))}
        </ul>
      )}
    </div>
  )
}
