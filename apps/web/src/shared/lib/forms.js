import { useEffect, useState } from 'react'
import { ApiError } from '@/shared/api/client'

// applyApiErrors maps server field errors onto react-hook-form fields.
// It returns the error to show at form level (if any field couldn't be mapped).
export function applyApiErrors(err, setError, knownFields) {
  if (!(err instanceof ApiError)) return err
  const unmapped = []
  for (const [field, message] of Object.entries(err.fields)) {
    if (!knownFields || knownFields.includes(field)) setError(field, { message })
    else unmapped.push(message)
  }
  if (Object.keys(err.fields).length === 0) return err
  return unmapped.length ? new Error(unmapped.join(' ')) : null
}

// Debounce a value for search inputs.
export function useDebounced(value, ms = 300) {
  const [v, setV] = useState(value)
  useEffect(() => {
    const t = setTimeout(() => setV(value), ms)
    return () => clearTimeout(t)
  }, [value, ms])
  return v
}
