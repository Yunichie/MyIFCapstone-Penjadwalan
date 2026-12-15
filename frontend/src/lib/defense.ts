import type { KodeJenis } from '@/api/types'

export const JENIS_LABELS: Record<KodeJenis, string> = {
  proposal: 'Proposal',
  akhir: 'Akhir',
}

export const JENIS_OPTIONS = Object.keys(JENIS_LABELS) as KodeJenis[]

/** Value from the query string; anything else falls back to proposal. */
export function parseJenis(value: string | null): KodeJenis {
  return value === 'akhir' ? 'akhir' : 'proposal'
}