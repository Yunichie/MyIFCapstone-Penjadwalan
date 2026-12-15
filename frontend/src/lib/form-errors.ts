import type { FieldValues, Path, UseFormSetError } from 'react-hook-form'
import { isApiError } from '@/api/errors'

/** Fallback for errors that did not come from the API layer (should not happen in practice). */
export const GENERIC_ERROR_MESSAGE = 'Terjadi kesalahan'

function capitalize(text: string): string {
  return text.charAt(0).toUpperCase() + text.slice(1)
}

export function applyServerErrors<T extends FieldValues>(
  error: unknown,
  setError: UseFormSetError<T>,
  fields: readonly Path<T>[],
): string | null {
  if (!isApiError(error)) return GENERIC_ERROR_MESSAGE

  if (error.status === 422 && error.detail) {
    let unmatched = false
    let focused = false
    for (const [key, value] of Object.entries(error.detail)) {
      const field = fields.find((f) => f === key)
      if (field && typeof value === 'string') {
        setError(field, { type: 'server', message: capitalize(value) }, { shouldFocus: !focused })
        focused = true
      } else {
        unmatched = true
      }
    }
    return unmatched ? error.pesan : null
  }

  return error.pesan
}