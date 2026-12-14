// Contract tag: jadwal
import { request, requestBlob } from './client'
import type {
  HalamanJadwal,
  Jadwal,
  JadwalBaru,
  JadwalUbah,
  KodeDosen,
  KodeJenis,
  KodeKelompok,
  ListResponse,
  Pagination,
  SlotKosong,
  StatusJadwal,
} from './types'

/** GET /jadwal (koordinator; M6-08). The calendar uses status=terjadwal. */
export function listSchedules(
  params: { jenis?: KodeJenis; tanggal?: string; kode_ruang?: string; status?: StatusJadwal } & Pagination = {},
  signal?: AbortSignal,
): Promise<HalamanJadwal> {
  return request<HalamanJadwal>('/jadwal', { query: { ...params }, signal })
}

/** POST /jadwal → 201 (koordinator; M6-04, M6-05). Never retried automatically. */
export function createSchedule(body: JadwalBaru): Promise<Jadwal> {
  return request<Jadwal>('/jadwal', { method: 'POST', json: body })
}

/** GET /jadwal/saya?jenis= (mahasiswa, dosen; M6-08). */
export function getMySchedules(
  params: { jenis?: KodeJenis } = {},
  signal?: AbortSignal,
): Promise<ListResponse<Jadwal>> {
  return request<ListResponse<Jadwal>>('/jadwal/saya', { query: { ...params }, signal })
}

/** GET /jadwal/slot-kosong (koordinator; M6-07). panel is sent comma-separated. */
export function findFreeSlots(
  params: { kode_kelompok: KodeKelompok; jenis: KodeJenis; tanggal: string; panel: readonly KodeDosen[] },
  signal?: AbortSignal,
): Promise<SlotKosong> {
  return request<SlotKosong>('/jadwal/slot-kosong', { query: { ...params }, signal })
}

/** GET /jadwal/ekspor?jenis= → CSV as a blob (koordinator; M6-09). */
export function exportSchedules(jenis: KodeJenis): Promise<{ blob: Blob; filename: string | null }> {
  return requestBlob('/jadwal/ekspor', { query: { jenis } })
}

/** PATCH /jadwal/{id} (koordinator; M6-06). */
export function rescheduleSchedule(id: number, body: JadwalUbah): Promise<Jadwal> {
  return request<Jadwal>(`/jadwal/${id}`, { method: 'PATCH', json: body })
}

/** POST /jadwal/{id}/batal (koordinator; M6-06). Final, cannot be undone. */
export function cancelSchedule(id: number): Promise<Jadwal> {
  return request<Jadwal>(`/jadwal/${id}/batal`, { method: 'POST' })
}

/** GET /pengingat (mahasiswa, dosen; M6-11). */
export function getReminders(signal?: AbortSignal): Promise<ListResponse<Jadwal>> {
  return request<ListResponse<Jadwal>>('/pengingat', { signal })
}