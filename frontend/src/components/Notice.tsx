import type { ReactNode } from 'react'

/** Amber notice for things the user should know or fix (empty availability, irreversible actions). */
export function Notice({ children }: { children: ReactNode }) {
  return <p className="rounded border border-amber-200 bg-amber-50 px-3 py-2 text-sm text-amber-900">{children}</p>
}