// Axis scales for the dashboard charts.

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
