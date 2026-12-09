const MONTHS = { Jan: 0, Feb: 1, Mar: 2, Apr: 3, May: 4, Jun: 5, Jul: 6, Aug: 7, Sep: 8, Oct: 9, Nov: 10, Dec: 11 }

// sortValue turns a report cell into something comparable: numbers ("1,234.56", "-3", "33.3%",
// "72.00 / kg") in right-aligned columns, dates ("08 Dec 2026, 14:05"), otherwise lower-case text.
export function sortValue(v, numeric) {
  if (numeric) {
    const n = parseFloat(v.replace(/,/g, ''))
    return Number.isNaN(n) ? -Infinity : n
  }
  const m = /^(\d{2}) ([A-Z][a-z]{2}) (\d{4})(?:, (\d{2}):(\d{2}))?/.exec(v)
  if (m && m[2] in MONTHS) return Date.UTC(+m[3], MONTHS[m[2]], +m[1], +(m[4] ?? 0), +(m[5] ?? 0))
  return v.toLowerCase()
}

// sortReport sorts the body rows by column j and keeps the last `totals` rows at the bottom.
export function sortReport(rows, totals, j, dir, numeric) {
  const body = rows.slice(0, rows.length - totals)
  const sign = dir === 'desc' ? -1 : 1
  body.sort((a, b) => {
    const x = sortValue(a[j], numeric)
    const y = sortValue(b[j], numeric)
    return (typeof x === 'number' && typeof y === 'number' ? x - y : String(x).localeCompare(String(y))) * sign
  })
  return [...body, ...rows.slice(rows.length - totals)]
}
