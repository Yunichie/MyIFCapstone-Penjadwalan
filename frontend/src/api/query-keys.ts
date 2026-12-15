import type { KodeDosen, KodeJenis, KodeKelompok, Pagination, StatusJadwal } from './types'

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
  groupList: (params: Pagination) => ['kelompok', 'daftar', params] as const,
  groupAvailability: (kode: KodeKelompok, jenis: KodeJenis) => ['kelompok', kode, 'ketersediaan', jenis] as const,
  unscheduledGroups: (params: { jenis: KodeJenis } & Pagination) => ['kelompok', 'belum-terjadwal', params] as const,
  rooms: ['ruang'] as const,
  activeRooms: ['ruang', { aktif: true }] as const,
  allRooms: ['ruang', 'semua'] as const,
  roomAvailability: (kode: string) => ['ruang', kode, 'ketersediaan'] as const,
  defenseTypes: ['jenis-sidang'] as const,
  lecturerAvailability: (kode_dosen: KodeDosen, jenis: KodeJenis) => ['ketersediaan', kode_dosen, jenis] as const,
  myAvailability: (jenis: KodeJenis) => ['ketersediaan', 'saya', jenis] as const,
  myGroupAvailability: (jenis: KodeJenis) => ['kelompok', 'saya', 'ketersediaan', jenis] as const,
  mySchedules: ['jadwal', 'saya'] as const,
  reminders: ['jadwal', 'pengingat'] as const,
}