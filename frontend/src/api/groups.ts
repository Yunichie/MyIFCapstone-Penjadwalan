// Contract tag: kelompok
import { request } from './client'
import type { HalamanKelompok, KodeJenis, Pagination } from './types'

/** GET /kelompok (koordinator; M6-02). */
export function listGroups(params: Pagination = {}, signal?: AbortSignal): Promise<HalamanKelompok> {
  return request<HalamanKelompok>('/kelompok', { query: { ...params }, signal })
}

/** GET /kelompok/belum-terjadwal?jenis= (koordinator; M6-10). */
export function listUnscheduledGroups(
  params: { jenis: KodeJenis } & Pagination,
  signal?: AbortSignal,
): Promise<HalamanKelompok> {
  return request<HalamanKelompok>('/kelompok/belum-terjadwal', { query: { ...params }, signal })
}