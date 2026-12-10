import { useId, useState } from 'react'
import { Eye, EyeOff } from 'lucide-react'

const control =
  'w-full h-8 rounded-sm border border-border-strong bg-surface px-2.5 text-sm text-ink placeholder:text-ink-muted ' +
  'disabled:bg-surface-muted disabled:text-ink-muted aria-[invalid=true]:border-danger'

// Field renders label above, help below, and the error in place of the help.
export function Field({ label, hint, error, optional, children, className = '' }) {
  const id = useId()
  return (
    <div className={`flex flex-col gap-1.5 ${className}`}>
      {label && (
        <label htmlFor={id} className="text-[13px] leading-4 font-medium text-ink-secondary">
          {label}
          {optional && <span className="ml-1 font-normal text-ink-muted">(optional)</span>}
        </label>
      )}
      {children(id, !!error)}
      {error ? (
        <p className="text-xs text-danger" role="alert">{error}</p>
      ) : (
        hint && <p className="text-xs text-ink-muted">{hint}</p>
      )}
    </div>
  )
}

export function Input({ label, hint, error, optional, className, type, ...rest }) {
  const [shown, setShown] = useState(false)
  const secret = type === 'password'
  return (
    <Field label={label} hint={hint} error={error} optional={optional} className={className}>
      {(id, invalid) => {
        const input = <input id={id} aria-invalid={invalid} className={secret ? `${control} pr-9` : control} type={secret && shown ? 'text' : type} {...rest} />
        return secret ? <Reveal shown={shown} onToggle={() => setShown(!shown)} label={label}>{input}</Reveal> : input
      }}
    </Field>
  )
}

// Reveal puts a show/hide button inside a password input so people can check what they typed.
export function Reveal({ shown, onToggle, label, children }) {
  const Icon = shown ? EyeOff : Eye
  return (
    <div className="relative">
      {children}
      <button
        type="button"
        onClick={onToggle}
        aria-label={`${shown ? 'Hide' : 'Show'} ${(label ?? 'password').toLowerCase()}`}
        title={shown ? 'Hide' : 'Show'}
        className="absolute inset-y-0 right-0 flex w-9 items-center justify-center rounded-sm text-ink-muted transition-colors duration-100 hover:text-ink focus-visible:outline-offset-[-2px]"
      >
        <Icon size={16} aria-hidden="true" />
      </button>
    </div>
  )
}

export function Textarea({ label, hint, error, optional, className, rows = 3, ...rest }) {
  return (
    <Field label={label} hint={hint} error={error} optional={optional} className={className}>
      {(id, invalid) => <textarea id={id} rows={rows} aria-invalid={invalid} className={`${control} h-auto py-1.5`} {...rest} />}
    </Field>
  )
}

export function Select({ label, hint, error, optional, className, options, ...rest }) {
  return (
    <Field label={label} hint={hint} error={error} optional={optional} className={className}>
      {(id, invalid) => (
        <select id={id} aria-invalid={invalid} className={control} {...rest}>
          {options.map((o) => (
            <option key={o.value} value={o.value}>{o.label}</option>
          ))}
        </select>
      )}
    </Field>
  )
}

export function Checkbox({ label, hint, className = '', ...rest }) {
  const id = useId()
  return (
    <div className={`flex items-start gap-2 ${className}`}>
      <input id={id} type="checkbox" className="mt-0.5 h-4 w-4 accent-accent" {...rest} />
      <label htmlFor={id} className="text-sm text-ink">
        {label}
        {hint && <span className="block text-xs text-ink-muted">{hint}</span>}
      </label>
    </div>
  )
}

export function FormSection({ title, children }) {
  return (
    <fieldset className="flex flex-col gap-4">
      {title && <legend className="mb-3 text-[15px] leading-5 font-semibold text-ink">{title}</legend>}
      {children}
    </fieldset>
  )
}
