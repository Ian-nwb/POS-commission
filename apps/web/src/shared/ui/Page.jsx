import { useState } from 'react'
import { AlertCircle, FileDown, Search } from 'lucide-react'
import { Button } from './Button'
import { download } from '@/shared/api/client'

export function PageHeader({ description, actions }) {
  if (!description && !actions) return null
  return (
    <div className="mb-4 flex items-start justify-between gap-4">
      <p className="text-sm text-ink-secondary">{description}</p>
      <div className="flex shrink-0 gap-2">{actions}</div>
    </div>
  )
}

export function Panel({ title, description, children, footer }) {
  return (
    <section className="rounded-md border border-border bg-surface">
      {title && (
        <header className="border-b border-border px-5 py-3">
          <h2 className="text-[15px] font-semibold">{title}</h2>
          {description && <p className="mt-0.5 text-xs text-ink-muted">{description}</p>}
        </header>
      )}
      <div className="px-5 py-5">{children}</div>
      {footer && <footer className="flex justify-end gap-2 border-t border-border px-5 py-3">{footer}</footer>}
    </section>
  )
}

export function Toolbar({ children, right }) {
  return (
    <div className="mb-3 flex flex-wrap items-center justify-between gap-2">
      <div className="flex flex-wrap items-center gap-2">{children}</div>
      <div className="flex items-center gap-2">{right}</div>
    </div>
  )
}

export function SearchInput({ value, onChange, placeholder = 'Search' }) {
  return (
    <label className="relative block w-64">
      <span className="sr-only">{placeholder}</span>
      <Search size={16} className="pointer-events-none absolute top-2 left-2.5 text-ink-muted" aria-hidden />
      <input
        type="search"
        value={value}
        onChange={(e) => onChange(e.target.value)}
        placeholder={placeholder}
        className="h-8 w-full rounded-sm border border-border-strong bg-surface pr-2.5 pl-8 text-sm placeholder:text-ink-muted"
      />
    </label>
  )
}

export function FilterSelect({ label, value, onChange, options }) {
  return (
    <label className="flex items-center gap-2 text-[13px] text-ink-secondary">
      {label}
      <select value={value} onChange={(e) => onChange(e.target.value)} className="h-8 rounded-sm border border-border-strong bg-surface px-2 text-sm text-ink">
        {options.map((o) => (
          <option key={o.value} value={o.value}>{o.label}</option>
        ))}
      </select>
    </label>
  )
}

// ExportButtons downloads the current filtered view as CSV or PDF.
export function ExportButtons({ path, query }) {
  const [busy, setBusy] = useState(null)
  const [error, setError] = useState(null)
  const run = async (format) => {
    setBusy(format)
    setError(null)
    try {
      await download(path, { ...query, format })
    } catch (e) {
      setError(e.message)
    } finally {
      setBusy(null)
    }
  }
  return (
    <div className="flex items-center gap-2">
      {error && <span className="text-xs text-danger">{error}</span>}
      <Button size="md" icon={FileDown} loading={busy === 'csv'} onClick={() => run('csv')}>Export CSV</Button>
      <Button size="md" icon={FileDown} loading={busy === 'pdf'} onClick={() => run('pdf')}>Export PDF</Button>
    </div>
  )
}

export function ErrorNote({ error }) {
  if (!error) return null
  return (
    <div role="alert" className="mb-4 flex items-start gap-2 rounded-sm border border-danger/30 bg-danger-subtle px-3 py-2 text-sm text-danger">
      <AlertCircle size={16} className="mt-0.5 shrink-0" aria-hidden />
      <span>{error.message ?? String(error)}</span>
    </div>
  )
}

/** Label/value pairs shown at the top of a document page. */
export function Facts({ items }) {
  return (
    <dl className="grid grid-cols-2 gap-x-8 gap-y-3 md:grid-cols-4">
      {items.filter(Boolean).map(([k, v]) => (
        <div key={k}>
          <dt className="text-[13px] text-ink-muted">{k}</dt>
          <dd className="mt-0.5 text-sm">{v || '–'}</dd>
        </div>
      ))}
    </dl>
  )
}

/** A summary figure: label, value and an optional plain comparison line. */
export function Figure({ label, value, note }) {
  return (
    <div className="rounded-md border border-border bg-surface px-4 py-3">
      <p className="text-[13px] text-ink-muted">{label}</p>
      <p className="tabular mt-1 text-[22px] leading-7 font-semibold">{value}</p>
      {note && <p className="tabular mt-1 text-xs text-ink-muted">{note}</p>}
    </div>
  )
}
