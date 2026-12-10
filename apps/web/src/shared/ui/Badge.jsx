const tones = {
  success: 'bg-success-subtle text-success',
  warning: 'bg-warning-subtle text-warning',
  danger: 'bg-danger-subtle text-danger',
  accent: 'bg-accent-subtle text-accent',
  neutral: 'bg-surface-muted text-ink-secondary',
}

// One mapping for the whole app, so the same status always looks the same.
const statusTone = {
  active: 'accent',
  archived: 'neutral',
  inactive: 'neutral',
  completed: 'success',
  paid: 'success',
  received: 'success',
  pending: 'warning',
  posted: 'success',
  open: 'accent',
  rejected: 'danger',
  low: 'warning',
  negative: 'danger',
  draft: 'warning',
  dispatched: 'warning',
  ordered: 'accent',
  partial: 'warning',
  void: 'danger',
  voided: 'danger',
  closed: 'neutral',
  resolved: 'success',
  cancelled: 'danger',
  failed: 'danger',
}

export function Badge({ tone = 'neutral', children }) {
  return (
    <span className={`inline-flex h-5 items-center rounded-sm px-1.5 text-xs font-medium whitespace-nowrap ${tones[tone]}`}>
      {children}
    </span>
  )
}

const statusLabel = { dispatched: 'In transit', partial: 'Partly received' }

export function StatusBadge({ status }) {
  const label = statusLabel[status] ?? status.charAt(0).toUpperCase() + status.slice(1)
  return <Badge tone={statusTone[status] ?? 'neutral'}>{label}</Badge>
}
