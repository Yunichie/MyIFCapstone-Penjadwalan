// Contract tag: impor
import { request } from './client'
import type { LaporanImpor } from './types'

/** POST /impor/akun, text/csv body (koordinator; BASE-01). */
export function importAccounts(csv: string): Promise<LaporanImpor> {
  return request<LaporanImpor>('/impor/akun', { method: 'POST', csv })
}

/** POST /impor/kelompok, text/csv body (koordinator; M6-02). */
export function importGroups(csv: string): Promise<LaporanImpor> {
  return request<LaporanImpor>('/impor/kelompok', { method: 'POST', csv })
}