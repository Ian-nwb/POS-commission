import { Loader2 } from 'lucide-react'

const variants = {
  primary: 'bg-accent text-white hover:bg-accent-hover border border-accent hover:border-accent-hover',
  secondary: 'bg-surface text-ink border border-border-strong hover:bg-surface-muted',
  ghost: 'bg-transparent text-ink-secondary border border-transparent hover:bg-surface-muted hover:text-ink',
  danger: 'bg-danger text-white border border-danger hover:opacity-90',
  'danger-ghost': 'bg-transparent text-danger border border-transparent hover:bg-danger-subtle',
}

const sizes = {
  sm: 'h-7 px-2.5 text-[13px] gap-1.5',
  md: 'h-8 px-3 text-sm gap-2',
  lg: 'h-10 px-4 text-sm gap-2',
}

export function Button({ variant = 'secondary', size = 'md', icon: Icon, loading, disabled, className = '', children, type = 'button', ...rest }) {
  return (
    <button
      type={type}
      disabled={disabled || loading}
      className={`inline-flex items-center justify-center rounded-sm font-medium whitespace-nowrap transition-colors duration-100 disabled:opacity-50 disabled:pointer-events-none ${variants[variant]} ${sizes[size]} ${className}`}
      {...rest}
    >
      {loading ? <Loader2 size={16} className="animate-spin" aria-hidden /> : Icon && <Icon size={16} aria-hidden />}
      {children}
    </button>
  )
}

export function IconButton({ icon: Icon, label, className = '', ...rest }) {
  return (
    <button
      type="button"
      aria-label={label}
      title={label}
      className={`inline-flex h-7 w-7 items-center justify-center rounded-sm text-ink-secondary hover:bg-surface-muted hover:text-ink transition-colors duration-100 ${className}`}
      {...rest}
    >
      <Icon size={16} aria-hidden />
    </button>
  )
}
