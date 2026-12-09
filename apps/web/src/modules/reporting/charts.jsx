import { useLayoutEffect, useRef, useState } from 'react'
import { Link } from 'react-router'

// Small single-series charts for the dashboard, drawn in the accent colour. Each one has a
// hover and keyboard tooltip; the full numbers are always in the linked report.

// niceTicks splits 0..max into about four clean steps (1, 2, 2.5 or 5 times a power of ten).
export function niceTicks(max, count = 4) {
  if (!(max > 0)) return [0, 1]
  const raw = max / count
  const mag = 10 ** Math.floor(Math.log10(raw))
  const step = [1, 2, 2.5, 5, 10].map((m) => m * mag).find((s) => s >= raw)
  const n = Math.ceil(max / step - 1e-9)
  return Array.from({ length: n + 1 }, (_, i) => i * step)
}

// tickText writes axis numbers in full below 10,000 and compact (50K, 1.5M) on an axis that reaches it.
export function tickText(v, compact) {
  if (!compact) return v.toLocaleString('en-US')
  if (v >= 1e6) return `${+(v / 1e6).toFixed(1)}M`
  if (v >= 1e3) return `${+(v / 1e3).toFixed(1)}K`
  return String(v)
}

function useWidth() {
  const ref = useRef(null)
  const [width, setWidth] = useState(0)
  useLayoutEffect(() => {
    const el = ref.current
    if (!el) return
    const ro = new ResizeObserver(([e]) => setWidth(e.contentRect.width))
    ro.observe(el)
    return () => ro.disconnect()
  }, [])
  return [ref, width]
}

export function ChartPanel({ title, description, to, children }) {
  return (
    <section className="rounded-md border border-border bg-surface">
      <header className="flex items-start justify-between gap-4 border-b border-border px-5 py-3">
        <div>
          <h2 className="text-[15px] font-semibold">{title}</h2>
          {description && <p className="mt-0.5 text-xs text-ink-muted">{description}</p>}
        </div>
        {to && (
          <Link to={to} className="shrink-0 text-[13px] font-medium text-accent hover:underline">
            Full report
          </Link>
        )}
      </header>
      <div className="px-5 py-4">{children}</div>
    </section>
  )
}

export function ChartState({ loading, empty, height }) {
  if (loading) return <div className="animate-pulse rounded-sm bg-surface-muted" style={{ height }} />
  return (
    <p className="flex items-center justify-center text-sm text-ink-muted" style={{ height }}>
      {empty}
    </p>
  )
}

// ColumnChart: one column per item. data: [{ key, label, value, muted, title, tip: [[value, name]] }].
// value is in the unit the axis shows (e.g. pesos); muted draws a lighter column, e.g. a day not over yet.
export function ColumnChart({ data, height = 200, label }) {
  const [ref, width] = useWidth()
  const [active, setActive] = useState(null)
  const top = 8,
    bottom = 22
  const ticks = niceTicks(Math.max(...data.map((d) => d.value), 0))
  const max = ticks.at(-1)
  const compact = max >= 10000
  const left = Math.max(...ticks.map((t) => tickText(t, compact).length)) * 6.5 + 10
  const plotW = Math.max(width - left, 0)
  const plotH = height - top - bottom
  const band = data.length ? plotW / data.length : 0
  const barW = Math.min(24, band * 0.6)
  const y = (v) => top + plotH - (v / max) * plotH
  const every = Math.max(1, Math.ceil((data.length * 46) / Math.max(plotW, 1)))
  const a = active != null ? data[active] : null

  return (
    <div ref={ref} className="relative" onPointerLeave={() => setActive(null)}>
      {width > 0 && (
        <svg width={width} height={height} role="img" aria-label={label} className="block">
          {ticks.map((t) => (
            <g key={t}>
              <line
                x1={left}
                x2={width}
                y1={y(t)}
                y2={y(t)}
                className={t === 0 ? 'stroke-border-strong' : 'stroke-border'}
                strokeWidth="1"
                shapeRendering="crispEdges"
              />
              <text x={left - 8} y={y(t)} dy="0.32em" textAnchor="end" className="tabular fill-ink-muted text-[11px]">
                {tickText(t, compact)}
              </text>
            </g>
          ))}
          {data.map((d, i) => {
            const x = left + i * band + (band - barW) / 2
            const h = Math.max(0, y(0) - y(d.value))
            const r = Math.min(4, h, barW / 2)
            const yt = y(0) - h
            // Rounded at the data end, square on the baseline.
            const path =
              h > 0 ? `M${x},${y(0)} V${yt + r} A${r},${r} 0 0 1 ${x + r},${yt} H${x + barW - r} A${r},${r} 0 0 1 ${x + barW},${yt + r} V${y(0)} Z` : ''
            return (
              <g key={d.key}>
                {path && (
                  <path
                    d={path}
                    className={`${active === i ? 'fill-accent-hover' : 'fill-accent'} transition-colors duration-100`}
                    opacity={d.muted ? 0.45 : 1}
                  />
                )}
                {i % every === 0 && (
                  <text x={left + i * band + band / 2} y={height - 6} textAnchor="middle" className="tabular fill-ink-muted text-[11px]">
                    {d.label}
                  </text>
                )}
                <rect
                  x={left + i * band}
                  y={top}
                  width={band}
                  height={plotH}
                  fill="transparent"
                  tabIndex={0}
                  aria-label={`${d.title}: ${d.tip.map(([v, n]) => `${n} ${v}`).join(', ')}`}
                  onPointerEnter={() => setActive(i)}
                  onFocus={() => setActive(i)}
                  onBlur={() => setActive(null)}
                  className="outline-none focus-visible:stroke-accent"
                />
              </g>
            )
          })}
        </svg>
      )}
      {a && (
        <Tooltip x={left + active * band + band / 2} y={y(a.value)} width={width}>
          <p className="mb-1 text-xs text-ink-muted">{a.title}</p>
          {a.tip.map(([v, n]) => (
            <p key={n} className="flex items-baseline justify-between gap-4 text-[13px]">
              <span className="tabular font-semibold text-ink">{v}</span>
              <span className="text-ink-secondary">{n}</span>
            </p>
          ))}
        </Tooltip>
      )}
    </div>
  )
}

function Tooltip({ x, y, width, children }) {
  const w = 190
  const leftPx = Math.min(Math.max(x - w / 2, 0), Math.max(width - w, 0))
  return (
    <div
      role="tooltip"
      className="pointer-events-none absolute z-10 rounded-md border border-border bg-surface px-3 py-2 shadow-float"
      style={{
        left: leftPx,
        top: Math.max(y - 12, 0),
        width: w,
        transform: 'translateY(-100%)',
      }}
    >
      {children}
    </div>
  )
}

// BarList: horizontal bars with the name on the left and the value at the bar's end.
// rows: [{ key, label, value, text, tip }]; tip is the extra detail shown on hover and focus.
export function BarList({ rows }) {
  const max = Math.max(...rows.map((r) => r.value), 0) || 1
  return (
    <ul className="flex flex-col gap-1.5">
      {rows.map((r) => (
        <li
          key={r.key}
          tabIndex={0}
          title={r.tip}
          aria-label={`${r.label}: ${r.text}${r.tip ? `, ${r.tip}` : ''}`}
          className="group grid grid-cols-[minmax(0,11rem)_1fr] items-center gap-3 rounded-sm px-1 py-0.5 outline-none hover:bg-surface-muted focus-visible:bg-surface-muted"
        >
          <span className="truncate text-[13px] text-ink-secondary">{r.label}</span>
          <span className="flex min-w-0 items-center gap-2">
            <span
              className="h-3 shrink-0 rounded-r-[4px] bg-accent transition-colors duration-100 group-hover:bg-accent-hover"
              style={{
                width: `${Math.max((r.value / max) * 78, r.value > 0 ? 0.5 : 0)}%`,
              }}
            />
            <span className="tabular shrink-0 text-[13px] text-ink">{r.text}</span>
          </span>
        </li>
      ))}
    </ul>
  )
}
