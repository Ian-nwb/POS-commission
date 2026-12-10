// Small building blocks for the till: larger touch targets than the back office.
import { useEffect, useState } from 'react'
import { Delete } from 'lucide-react'
import { formatMoney } from '@/shared/lib/format'
import { Reveal } from '@/shared/ui/form'

export function Kbd({ children }) {
  return <kbd className="ml-2 rounded-sm border border-border-strong bg-surface-muted px-1 font-sans text-[11px] font-medium text-ink-secondary">{children}</kbd>
}

const variants = {
  primary: 'bg-accent text-white hover:bg-accent-hover border border-accent',
  secondary: 'bg-surface text-ink border border-border-strong hover:bg-surface-muted',
  danger: 'bg-danger text-white border border-danger hover:opacity-90',
  ghost: 'bg-transparent text-ink-secondary border border-transparent hover:bg-surface-muted',
}

/** PosButton: 44px by default, 56px for the pay button. */
export function PosButton({ variant = 'secondary', tall, icon: Icon, kbd, className = '', children, type = 'button', ...rest }) {
  return (
    <button
      type={type}
      className={`inline-flex items-center justify-center gap-2 rounded-sm px-4 text-[15px] font-medium whitespace-nowrap transition-colors duration-100 disabled:pointer-events-none disabled:opacity-50 ${tall ? 'h-14 text-base' : 'h-11'} ${variants[variant]} ${className}`}
      {...rest}
    >
      {Icon && <Icon size={18} className="shrink-0" aria-hidden />}
      {children}
      {kbd && <Kbd>{kbd}</Kbd>}
    </button>
  )
}

export function PosInput({ label, hint, error, className = '', id, type, ...rest }) {
  const inputId = id ?? `pos-${label?.replace(/\W+/g, '-').toLowerCase()}`
  const [shown, setShown] = useState(false)
  const secret = type === 'password'
  const input = (
    <input
      id={inputId}
      aria-invalid={!!error}
      type={secret && shown ? 'text' : type}
      className={`h-10 rounded-sm border border-border-strong bg-surface px-3 text-base placeholder:text-ink-muted aria-[invalid=true]:border-danger ${secret ? 'w-full pr-10' : ''}`}
      {...rest}
    />
  )
  return (
    <div className={`flex flex-col gap-1.5 ${className}`}>
      {label && <label htmlFor={inputId} className="text-[13px] font-medium text-ink-secondary">{label}</label>}
      {secret ? <Reveal shown={shown} onToggle={() => setShown(!shown)} label={label}>{input}</Reveal> : input}
      {error ? <p className="text-xs text-danger">{error}</p> : hint && <p className="text-xs text-ink-muted">{hint}</p>}
    </div>
  )
}

/** PinPad: keypad plus keyboard entry; calls onSubmit with the digits. */
export function PinPad({ onSubmit, error, busy, label = 'PIN' }) {
  const [pin, setPin] = useState('')
  useEffect(() => {
    const onKey = (e) => {
      if (/^\d$/.test(e.key)) setPin((p) => (p.length < 6 ? p + e.key : p))
      else if (e.key === 'Backspace') setPin((p) => p.slice(0, -1))
      else if (e.key === 'Enter' && pin.length >= 4) onSubmit(pin, () => setPin(''))
    }
    addEventListener('keydown', onKey)
    return () => removeEventListener('keydown', onKey)
  }, [pin, onSubmit])
  const key = 'h-14 rounded-sm border border-border-strong bg-surface text-xl font-medium hover:bg-surface-muted'
  return (
    <div className="flex w-72 flex-col gap-3">
      <div className="flex flex-col gap-1.5">
        <span className="text-[13px] font-medium text-ink-secondary">{label}</span>
        <div aria-label={`${label}, ${pin.length} digits entered`} className="flex h-12 items-center justify-center gap-3 rounded-sm border border-border-strong bg-surface">
          {Array.from({ length: Math.max(4, pin.length) }, (_, i) => (
            <span key={i} className={`size-3 rounded-full ${i < pin.length ? 'bg-ink' : 'bg-border-strong'}`} />
          ))}
        </div>
        {error && <p className="text-sm text-danger">{error}</p>}
      </div>
      <div className="grid grid-cols-3 gap-2">
        {['1', '2', '3', '4', '5', '6', '7', '8', '9'].map((d) => (
          <button key={d} type="button" className={key} onClick={() => setPin((p) => (p.length < 6 ? p + d : p))}>{d}</button>
        ))}
        <button type="button" aria-label="Delete digit" className={`${key} flex items-center justify-center`} onClick={() => setPin((p) => p.slice(0, -1))}>
          <Delete size={20} aria-hidden />
        </button>
        <button type="button" className={key} onClick={() => setPin((p) => (p.length < 6 ? p + '0' : p))}>0</button>
        <button type="button" disabled={pin.length < 4 || busy} className="h-14 rounded-sm bg-accent text-base font-medium text-white hover:bg-accent-hover disabled:opacity-50" onClick={() => onSubmit(pin, () => setPin(''))}>
          Enter
        </button>
      </div>
    </div>
  )
}

/** Centered panel for the full-screen steps (setup, sign in, open shift). */
export function Step({ title, description, children, wide }) {
  return (
    <div className="flex flex-1 items-start justify-center overflow-y-auto bg-canvas p-8">
      <section className={`w-full ${wide ? 'max-w-3xl' : 'max-w-md'} rounded-md border border-border bg-surface p-6`}>
        <h1 className="text-lg font-semibold">{title}</h1>
        {description && <p className="mt-1 text-sm text-ink-secondary">{description}</p>}
        <div className="mt-5">{children}</div>
      </section>
    </div>
  )
}

export const Money = ({ v, className = '' }) => <span className={`tabular ${className}`}>{formatMoney(v)}</span>
