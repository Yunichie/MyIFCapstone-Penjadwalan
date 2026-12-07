// src/mocks/rules.ts
// Aturan penjadwalan yang SAMA dipakai POST /jadwal, PATCH /jadwal/{id}, dan GET /jadwal/slot-kosong,
// sehingga slot yang ditawarkan selalu bisa dijadwalkan (AC-8), kecuali sudah diambil permintaan lain.
import { ApiFail, db, overlaps, wibDate, wibParts } from './db'
import type { JenisRec, KelompokRec, KodeJenis } from './db'

const RFC3339 = /^\d{4}-\d{2}-\d{2}T\d{2}:\d{2}:\d{2}(\.\d+)?(Z|[+-]\d{2}:\d{2})$/
export const MSG_WAKTU = 'harus pada menit :00 atau :30, Senin–Jumat 07:00–20:00 WIB'

export function parseWaktu(v: unknown): number | null {
  if (typeof v !== 'string' || !RFC3339.test(v)) return null
  const ms = Date.parse(v)
  return Number.isNaN(ms) ? null : ms
}

/** Jam mulai: :00/:30, Senin–Jumat, 07:00–20:00 WIB (selesai tidak melewati 20:00), dalam jendela tanggal. */
export function cekWaktu(ms: number, durasi: number, jenis: JenisRec): string | null {
  const p = wibParts(ms)
  const menitMulai = p.h * 60 + p.m
  if (p.s !== 0 || (p.m !== 0 && p.m !== 30) || p.dow < 1 || p.dow > 5 || menitMulai < 420 || menitMulai + durasi > 1200)
    return MSG_WAKTU
  const tgl = wibDate(ms)
  if (tgl < jenis.jendela_mulai || tgl > jenis.jendela_selesai)
    return `di luar jendela tanggal ${jenis.jendela_mulai} s.d. ${jenis.jendela_selesai}`
  return null
}

export function cekPanel(panel: unknown, kel: KelompokRec, jenis: JenisRec): string | null {
  if (!Array.isArray(panel) || panel.some((d) => typeof d !== 'string')) return 'harus berupa daftar kode dosen'
  if (panel.length < jenis.panel_min || panel.length > jenis.panel_maks)
    return `harus berisi ${jenis.panel_min}–${jenis.panel_maks} dosen`
  if (new Set(panel).size !== panel.length) return 'tidak boleh ada dosen ganda'
  const tdkTerdaftar = panel.find((d) => !db.akun.some((a) => a.identitas === d && a.peran === 'dosen'))
  if (tdkTerdaftar) return `kode dosen ${tdkTerdaftar} tidak terdaftar`
  if (!panel.includes(kel.pembimbing)) return `harus memuat pembimbing ${kel.pembimbing}`
  return null
}

export interface InputJadwal {
  kode_kelompok: string
  jenis: KodeJenis
  kode_ruang: string
  mulai: unknown
  panel: unknown
}

/**
 * Urutan mengikuti rancangan backend (E4): 404 → 422 → aturan aplikasi (kapasitas, ketersediaan)
 * → constraint database (kelompok ganda, ruang, penguji).
 */
export function tempatkan(i: InputJadwal, abaikanId?: number) {
  const kel = db.kelompok.find((k) => k.kode_kelompok === i.kode_kelompok)
  if (!kel) throw new ApiFail(404, 'TIDAK_DITEMUKAN', `Kelompok ${i.kode_kelompok} tidak ditemukan`)
  const ruang = db.ruang.find((r) => r.kode === i.kode_ruang)
  if (!ruang) throw new ApiFail(404, 'TIDAK_DITEMUKAN', `Ruang ${i.kode_ruang} tidak ditemukan`)
  const jenis = db.jenis.find((j) => j.kode === i.jenis)
  if (!jenis) throw new ApiFail(404, 'TIDAK_DITEMUKAN', `Jenis sidang ${i.jenis} tidak ditemukan`)

  const detail: Record<string, string> = {}
  if (!ruang.aktif) detail.kode_ruang = `Ruang ${ruang.kode} tidak aktif`
  const mulai = parseWaktu(i.mulai)
  if (mulai === null) detail.mulai = 'harus RFC 3339 dengan offset, mis. 2026-12-08T09:00:00+07:00'
  else {
    const m = cekWaktu(mulai, jenis.durasi_menit, jenis)
    if (m) detail.mulai = m
  }
  const p = cekPanel(i.panel, kel, jenis)
  if (p) detail.panel = p
  if (Object.keys(detail).length) throw new ApiFail(422, 'VALIDASI_GAGAL', 'Masukan tidak valid', detail)

  const start = mulai as number
  const end = start + jenis.durasi_menit * 60_000
  const panel = i.panel as string[]

  // Kapasitas hanya dicek bila kapasitas dan anggota diketahui
  const butuh = kel.anggota.length + panel.length
  if (ruang.kapasitas !== null && kel.anggota.length > 0 && butuh > ruang.kapasitas)
    throw new ApiFail(409, 'KAPASITAS_RUANG_KURANG', `Kapasitas ${ruang.kode} (${ruang.kapasitas}) kurang dari ${butuh} orang`)

  // Dosen yang belum mengisi dianggap tidak bisa hadir
  for (const d of panel) {
    const blok = db.ketersediaan[`${d}|${i.jenis}`] ?? []
    if (!blok.some((b) => b.mulai <= start && b.selesai >= end))
      throw new ApiFail(409, 'DOSEN_TIDAK_TERSEDIA', `Dosen ${d} tidak menandai waktu itu sebagai tersedia`, { kode_dosen: d })
  }

  // Padanan constraint database; jadwal dibatalkan tidak dihitung
  const aktif = db.jadwal.filter((j) => j.status === 'terjadwal' && j.id !== abaikanId)
  if (aktif.some((j) => j.kode_kelompok === kel.kode_kelompok && j.jenis === i.jenis))
    throw new ApiFail(409, 'KELOMPOK_SUDAH_TERJADWAL', `${kel.kode_kelompok} sudah terjadwal untuk sidang ${i.jenis}`)
  if (aktif.some((j) => j.kode_ruang === ruang.kode && overlaps(start, end, j.mulai, j.selesai)))
    throw new ApiFail(409, 'BENTROK_RUANG', `Ruang ${ruang.kode} sudah dipakai pada waktu itu`)
  for (const d of panel)
    if (aktif.some((j) => j.panel.includes(d) && overlaps(start, end, j.mulai, j.selesai)))
      throw new ApiFail(409, 'BENTROK_PENGUJI', `Dosen ${d} sudah menguji pada waktu itu`, { kode_dosen: d })

  return { start, end, panel }
}