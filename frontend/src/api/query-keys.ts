import type { KodeDosen, KodeJenis, Pagination, StatusJadwal } from './types'

// Keys share a prefix per resource so one invalidation refreshes every view of it:
// ['jadwal'] covers the calendar and free slots, ['kelompok'] the unscheduled list.
export const queryKeys = {
  schedules: ['jadwal'] as const,
  scheduleList: (
    params: { jenis?: KodeJenis; tanggal?: string; kode_ruang?: string; status?: StatusJadwal } & Pagination,
  ) =>
    ['jadwal', 'daftar', params] as const,
  freeSlots: (params: object | null) => ['jadwal', 'slot-kosong', params] as const,
  groups: ['kelompok'] as const,
  unscheduledGroups: (params: { jenis: KodeJenis } & Pagination) => ['kelompok', 'belum-terjadwal', params] as const,
  rooms: ['ruang'] as const,
  activeRooms: ['ruang', { aktif: true }] as const,
  defenseTypes: ['jenis-sidang'] as const,
  lecturerAvailability: (kode_dosen: KodeDosen, jenis: KodeJenis) => ['ketersediaan', kode_dosen, jenis] as const,
}