import type { Peran } from '@/api/types'

export interface MenuItem {
  to: string
  label: string
}

/**
 * Menu per role, from the screen map (section 4 of the decisions doc).
 * Mitra: home page only, no features. The menu is UI convenience only (FE-04);
 * routes are still guarded by RequireRole and the server is the enforcer.
 */
export const MENU_BY_ROLE: Record<Peran, readonly MenuItem[]> = {
  koordinator: [
    { to: '/jadwal', label: 'Kalender' },
    { to: '/jadwal/baru', label: 'Jadwalkan' },
    { to: '/jadwal/slot-kosong', label: 'Slot kosong' },
    { to: '/kelompok/belum-terjadwal', label: 'Belum terjadwal' },
    { to: '/kelompok', label: 'Kelompok' },
    { to: '/ruang', label: 'Ruang' },
    { to: '/jenis-sidang', label: 'Jenis sidang' },
    // One import page (/impor) with a "Jenis data" select for akun or kelompok.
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