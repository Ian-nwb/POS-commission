// Calendar dates are YYYY-MM-DD strings in the company's timezone, like the API's report dates.
export function today(timeZone) {
  return new Intl.DateTimeFormat('en-CA', { timeZone: timeZone || undefined }).format(new Date())
}

export function addDays(date, n) {
  const d = new Date(`${date}T00:00:00Z`)
  d.setUTCDate(d.getUTCDate() + n)
  return d.toISOString().slice(0, 10)
}

export const PRESETS = [
  ['today', 'Today'],
  ['yesterday', 'Yesterday'],
  ['7d', 'Last 7 days'],
  ['30d', 'Last 30 days'],
  ['month', 'This month'],
  ['last-month', 'Last month'],
  ['custom', 'Custom'],
]

export function presetRange(preset, now) {
  const first = `${now.slice(0, 8)}01`
  switch (preset) {
    case 'today':
      return [now, now]
    case 'yesterday':
      return [addDays(now, -1), addDays(now, -1)]
    case '7d':
      return [addDays(now, -6), now]
    case '30d':
      return [addDays(now, -29), now]
    case 'month':
      return [first, now]
    case 'last-month': {
      const end = addDays(first, -1)
      return [`${end.slice(0, 8)}01`, end]
    }
    default:
      return null
  }
}
