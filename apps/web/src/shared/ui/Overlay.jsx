import { useEffect, useRef } from 'react'
import { X } from 'lucide-react'
import { IconButton } from './Button'

function useEscape(onClose, enabled = true) {
  useEffect(() => {
    if (!enabled) return
    const onKey = (e) => e.key === 'Escape' && onClose()
    window.addEventListener('keydown', onKey)
    return () => window.removeEventListener('keydown', onKey)
  }, [onClose, enabled])
}

// Focuses the first form control when the overlay opens.
function useInitialFocus(open) {
  const ref = useRef(null)
  useEffect(() => {
    if (open) ref.current?.querySelector('input,select,textarea,button:not([aria-label="Close"])')?.focus()
  }, [open])
  return ref
}

// Drawer is the create/edit surface for simple records. footer holds the save actions.
export function Drawer({ open, title, onClose, footer, width = 520, children }) {
  useEscape(onClose, open)
  const ref = useInitialFocus(open)
  if (!open) return null
  return (
    <div className="fixed inset-0 z-40 flex justify-end">
      <div className="absolute inset-0 bg-ink/30" onClick={onClose} aria-hidden />
      <aside
        ref={ref}
        role="dialog"
        aria-modal="true"
        aria-label={title}
        style={{ width }}
        className="relative flex h-full max-w-full flex-col border-l border-border bg-surface shadow-float"
      >
        <header className="flex h-14 shrink-0 items-center justify-between border-b border-border px-5">
          <h2 className="text-[15px] font-semibold">{title}</h2>
          <IconButton icon={X} label="Close" onClick={onClose} />
        </header>
        <div className="flex-1 overflow-y-auto px-5 py-5">{children}</div>
        {footer && <footer className="flex shrink-0 justify-end gap-2 border-t border-border px-5 py-3">{footer}</footer>}
      </aside>
    </div>
  )
}

// Modal is for confirmations and very small forms. dismissible=false removes Esc/backdrop/close.
export function Modal({ open, title, onClose, footer, dismissible = true, icon, children }) {
  useEscape(onClose, open && dismissible)
  const ref = useInitialFocus(open)
  if (!open) return null
  return (
    <div className="fixed inset-0 z-50 flex items-center justify-center p-4">
      <div className="absolute inset-0 bg-ink/40" onClick={dismissible ? onClose : undefined} aria-hidden />
      <div ref={ref} role="dialog" aria-modal="true" aria-label={title} className="relative w-full max-w-md rounded-md border border-border bg-surface shadow-float">
        <div className="flex items-start gap-3 px-5 pt-5">
          {icon}
          <div className="flex-1">
            <h2 className="text-[15px] font-semibold">{title}</h2>
            <div className="mt-2 text-sm text-ink-secondary">{children}</div>
          </div>
          {dismissible && <IconButton icon={X} label="Close" onClick={onClose} className="-mr-2 -mt-1" />}
        </div>
        <div className="mt-5 flex justify-end gap-2 border-t border-border px-5 py-3">{footer}</div>
      </div>
    </div>
  )
}
