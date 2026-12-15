import type { Peran } from '@/api/types'

export interface MenuItem {
  to: string
  label: string
}

export const MENU_BY_ROLE: Record<Peran, readonly MenuItem[]> = {
  koordinator: [
    { to: '/jadwal', label: 'Kalender' },
    { to: '/jadwal/baru', label: 'Jadwalkan' },
    { to: '/kelompok/belum-terjadwal', label: 'Belum terjadwal' },
    { to: '/kelompok', label: 'Kelompok' },
    { to: '/ruang', label: 'Ruang' },
    { to: '/jenis-sidang', label: 'Jenis sidang' },
    { to: '/impor', label: 'Impor' },
  ],
  dosen: [
    { to: '/jadwal/saya', label: 'Jadwal saya' },
    { to: '/ketersediaan/saya', label: 'Waktu luang saya' },
  ],
  mahasiswa: [
    { to: '/jadwal/saya', label: 'Jadwal saya' },
    { to: '/kelompok/saya/ketersediaan', label: 'Waktu hadir kelompok' },
  ],
  mitra: [],
}

/** Display labels for roles (UI text). */
export const ROLE_LABELS: Record<Peran, string> = {
  koordinator: 'Koordinator',
  dosen: 'Dosen',
  mahasiswa: 'Mahasiswa',
  mitra: 'Mitra',
}