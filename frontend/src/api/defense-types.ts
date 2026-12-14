// Contract tag: jenis-sidang
import { request } from './client'
import type { JenisSidang, JenisSidangAtur, KodeJenis, ListResponse } from './types'

/** GET /jenis-sidang (all roles except mitra; M6-01). */
export function listDefenseTypes(signal?: AbortSignal): Promise<ListResponse<JenisSidang>> {
  return request<ListResponse<JenisSidang>>('/jenis-sidang', { signal })
}

/** PUT /jenis-sidang/{jenis} (koordinator; M6-01). */
export function configureDefenseType(jenis: KodeJenis, body: JenisSidangAtur): Promise<JenisSidang> {
  return request<JenisSidang>(`/jenis-sidang/${jenis}`, { method: 'PUT', json: body })
}