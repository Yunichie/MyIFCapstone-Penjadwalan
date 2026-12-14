// Contract tag: ketersediaan
import { request } from './client'
import type {
  KodeDosen,
  KodeJenis,
  KodeKelompok,
  Ketersediaan,
  KetersediaanGanti,
  KetersediaanKelompok,
  KetersediaanRuang,
} from './types'

// --- Lecturer (M6-03, M6-04) ---

/** GET /ketersediaan/saya?jenis= (dosen). */
export function getMyAvailability(jenis: KodeJenis, signal?: AbortSignal): Promise<Ketersediaan> {
  return request<Ketersediaan>('/ketersediaan/saya', { query: { jenis }, signal })
}

/** PUT /ketersediaan/saya/{jenis} (dosen). */
export function replaceMyAvailability(jenis: KodeJenis, body: KetersediaanGanti): Promise<Ketersediaan> {
  return request<Ketersediaan>(`/ketersediaan/saya/${jenis}`, { method: 'PUT', json: body })
}

/** GET /ketersediaan?kode_dosen=&jenis= (koordinator). */
export function getLecturerAvailability(
  params: { kode_dosen: KodeDosen; jenis: KodeJenis },
  signal?: AbortSignal,
): Promise<Ketersediaan> {
  return request<Ketersediaan>('/ketersediaan', { query: { ...params }, signal })
}

// --- Room (M6-12) ---

/** GET /ruang/{kode}/ketersediaan (koordinator). */
export function getRoomAvailability(kode: string, signal?: AbortSignal): Promise<KetersediaanRuang> {
  return request<KetersediaanRuang>(`/ruang/${encodeURIComponent(kode)}/ketersediaan`, { signal })
}

/** PUT /ruang/{kode}/ketersediaan (koordinator). */
export function replaceRoomAvailability(kode: string, body: KetersediaanGanti): Promise<KetersediaanRuang> {
  return request<KetersediaanRuang>(`/ruang/${encodeURIComponent(kode)}/ketersediaan`, {
    method: 'PUT',
    json: body,
  })
}

// --- Group (M6-13) ---

/** GET /kelompok/{kode}/ketersediaan?jenis= (koordinator). */
export function getGroupAvailability(
  kode: KodeKelompok,
  jenis: KodeJenis,
  signal?: AbortSignal,
): Promise<KetersediaanKelompok> {
  return request<KetersediaanKelompok>(`/kelompok/${encodeURIComponent(kode)}/ketersediaan`, {
    query: { jenis },
    signal,
  })
}

/** GET /kelompok/saya/ketersediaan/{jenis} (mahasiswa, group member). */
export function getMyGroupAvailability(jenis: KodeJenis, signal?: AbortSignal): Promise<KetersediaanKelompok> {
  return request<KetersediaanKelompok>(`/kelompok/saya/ketersediaan/${jenis}`, { signal })
}

/** PUT /kelompok/saya/ketersediaan/{jenis} (mahasiswa, group member). */
export function replaceMyGroupAvailability(
  jenis: KodeJenis,
  body: KetersediaanGanti,
): Promise<KetersediaanKelompok> {
  return request<KetersediaanKelompok>(`/kelompok/saya/ketersediaan/${jenis}`, { method: 'PUT', json: body })
}