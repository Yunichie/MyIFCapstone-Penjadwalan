// Contract tag: ruang
import { request } from './client'
import type { ListResponse, Ruang, RuangUbah } from './types'

/** GET /ruang?aktif= (koordinator; M6-01). */
export function listRooms(params: { aktif?: boolean } = {}, signal?: AbortSignal): Promise<ListResponse<Ruang>> {
  return request<ListResponse<Ruang>>('/ruang', { query: { ...params }, signal })
}

/** POST /ruang → 201 (koordinator; M6-01). */
export function createRoom(body: Ruang): Promise<Ruang> {
  return request<Ruang>('/ruang', { method: 'POST', json: body })
}

/** PATCH /ruang/{kode} (koordinator; M6-01). */
export function updateRoom(kode: string, body: RuangUbah): Promise<Ruang> {
  return request<Ruang>(`/ruang/${encodeURIComponent(kode)}`, { method: 'PATCH', json: body })
}