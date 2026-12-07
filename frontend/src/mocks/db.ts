// src/mocks/db.ts
// State in-memory + seed + util waktu + kontrol skenario untuk mock MSW.
// Tipe diambil dari openapi.yaml lewat: npx openapi-typescript ../openapi.yaml -o src/api/schema.d.ts
import type { components } from '../api/schema'

type S = components['schemas']
export type Peran = S['Peran']
export type KodeJenis = S['KodeJenis']
export type StatusJadwal = S['StatusJadwal']

// Tanpa parameter properties agar kompatibel dengan erasableSyntaxOnly (templat Vite terbaru).
export class ApiFail extends Error {
  status: number
  kode: string
  pesan: string
  detail?: Record<string, unknown>
  headers?: Record<string, string>
  constructor(
    status: number,
    kode: string,
    pesan: string,
    detail?: Record<string, unknown>,
    headers?: Record<string, string>,
  ) {
    super(pesan)
    this.status = status
    this.kode = kode
    this.pesan = pesan
    this.detail = detail
    this.headers = headers
  }
}

export interface AkunRec {
  identitas: string
  peran: Peran
  nama: string
  email: string
  sandi: string
  wajib_ganti_sandi: boolean
}
export interface KelompokRec {
  kode_kelompok: string
  nama: string
  pembimbing: string
  anggota: string[]
}
export interface RuangRec {
  kode: string
  nama: string
  kapasitas: number | null
  aktif: boolean
}
export interface JenisRec {
  kode: KodeJenis
  jendela_mulai: string
  jendela_selesai: string
  durasi_menit: number
  panel_min: number
  panel_maks: number
}
export interface Blok {
  mulai: number
  selesai: number
}
export interface JadwalRec {
  id: number
  kode_kelompok: string
  jenis: KodeJenis
  kode_ruang: string
  mulai: number // epoch ms; dikirim ke klien sebagai RFC 3339 +07:00
  selesai: number
  panel: string[]
  status: StatusJadwal
  dibuat: number
  diubah: number
}
interface State {
  akun: AkunRec[]
  kelompok: KelompokRec[]
  ruang: RuangRec[]
  jenis: JenisRec[]
  ketersediaan: Record<string, Blok[]> // kunci: `${kode_dosen}|${jenis}`
  jadwal: JadwalRec[]
  nextId: number
}

// ---------- Waktu: semua tampilan WIB (+07:00), disimpan sebagai epoch ----------
const WIB = 7 * 3600_000
const pad = (n: number) => String(n).padStart(2, '0')
export const wibParts = (ms: number) => {
  const d = new Date(ms + WIB)
  return { dow: d.getUTCDay(), h: d.getUTCHours(), m: d.getUTCMinutes(), s: d.getUTCSeconds() }
}
export const wibDate = (ms: number) => new Date(ms + WIB).toISOString().slice(0, 10)
export const toWib = (ms: number) => new Date(ms + WIB).toISOString().slice(0, 19) + '+07:00'
export const wibMs = (date: string, h: number, m = 0) =>
  Date.parse(`${date}T${pad(h)}:${pad(m)}:00+07:00`)
export const overlaps = (aS: number, aE: number, bS: number, bE: number) => aS < bE && bS < aE // [mulai, selesai)

// ---------- Seed (data fiktif) ----------
export const SANDI_AWAL = 'rahasia-awal'

function makeSeed(): State {
  const akun: AkunRec[] = [
    { identitas: 'koordinator', peran: 'koordinator', nama: 'Koordinator Fiktif', email: 'koor@contoh.test' },
    { identitas: 'D01', peran: 'dosen', nama: 'Dosen Satu', email: 'd01@contoh.test' },
    { identitas: 'D02', peran: 'dosen', nama: 'Dosen Dua', email: 'd02@contoh.test' },
    { identitas: 'D03', peran: 'dosen', nama: 'Dosen Tiga', email: 'd03@contoh.test' },
    { identitas: 'D04', peran: 'dosen', nama: 'Dosen Empat', email: 'd04@contoh.test' },
    { identitas: 'MTR-001', peran: 'mitra', nama: 'Mitra Fiktif', email: 'mtr1@contoh.test' },
  ].map((a) => ({ ...a, peran: a.peran as Peran, sandi: SANDI_AWAL, wajib_ganti_sandi: true }))

  // 6 kelompok, 3 dosen pembimbing (D01-D03), 2 anggota per kelompok
  const kelompok: KelompokRec[] = []
  for (let i = 1; i <= 6; i++) {
    const a = `50252310${pad(i * 2 - 1)}`
    const b = `50252310${pad(i * 2)}`
    for (const nrp of [a, b])
      akun.push({ identitas: nrp, peran: 'mahasiswa', nama: `Mahasiswa ${nrp}`, email: `${nrp}@contoh.test`, sandi: SANDI_AWAL, wajib_ganti_sandi: true })
    kelompok.push({
      kode_kelompok: `CP-2026-1-${pad(i)}`,
      nama: `Kelompok ${i}`,
      pembimbing: `D0${Math.ceil(i / 2)}`,
      anggota: [a, b],
    })
  }

  const ketersediaan: Record<string, Blok[]> = {}
  for (const d of ['D01', 'D02', 'D03', 'D04']) {
    ketersediaan[`${d}|proposal`] = ['2026-12-08', '2026-12-09', '2026-12-10'].map((t) => ({ mulai: wibMs(t, 8), selesai: wibMs(t, 16) }))
    ketersediaan[`${d}|akhir`] = ['2026-12-14', '2026-12-15', '2026-12-16'].map((t) => ({ mulai: wibMs(t, 8), selesai: wibMs(t, 16) }))
  }

  const t0 = wibMs('2026-11-30', 10, 15)
  return {
    akun,
    kelompok,
    ruang: [
      { kode: 'R-101', nama: 'Ruang Sidang 101', kapasitas: 10, aktif: true },
      { kode: 'R-102', nama: 'Ruang Sidang 102', kapasitas: 4, aktif: true }, // untuk KAPASITAS_RUANG_KURANG
      { kode: 'R-103', nama: 'Ruang Sidang 103', kapasitas: null, aktif: true }, // kapasitas tidak diketahui
      { kode: 'R-104', nama: 'Ruang Sidang 104', kapasitas: 10, aktif: false }, // nonaktif
    ],
    jenis: [
      { kode: 'proposal', jendela_mulai: '2026-12-07', jendela_selesai: '2026-12-18', durasi_menit: 30, panel_min: 2, panel_maks: 3 },
      { kode: 'akhir', jendela_mulai: '2026-12-14', jendela_selesai: '2026-12-18', durasi_menit: 60, panel_min: 2, panel_maks: 3 },
    ],
    ketersediaan,
    jadwal: [
      { id: 1, kode_kelompok: 'CP-2026-1-01', jenis: 'proposal', kode_ruang: 'R-101', mulai: wibMs('2026-12-08', 9), selesai: wibMs('2026-12-08', 9, 30), panel: ['D01', 'D04'], status: 'terjadwal', dibuat: t0, diubah: t0 },
    ],
    nextId: 2,
  }
}

export const db: State = makeSeed()
export const loginGagal = new Map<string, number>() // percobaan masuk gagal per identitas (429 setelah 5)

// ---------- Kontrol skenario (untuk uji FT3 dan demo) ----------
export const scenario = {
  latencyMs: 0,
  failNext: null as null | { status: number; kode: string; pesan?: string },
  networkErrorNext: false,
  stealNext: false, // permintaan POST /jadwal berikutnya "kalah rebutan" dari koordinator lain
  nowMs: null as number | null,
}
export const now = () => scenario.nowMs ?? Date.now()

export const mock = {
  reset() {
    Object.assign(db, makeSeed())
    Object.assign(scenario, { latencyMs: 0, failNext: null, networkErrorNext: false, stealNext: false, nowMs: null })
    loginGagal.clear()
  },
  setLatency(ms: number) { scenario.latencyMs = ms },
  failNext(status: number, kode: string, pesan?: string) { scenario.failNext = { status, kode, pesan } },
  networkErrorNext() { scenario.networkErrorNext = true },
  stealNextSchedule() { scenario.stealNext = true },
  setNow(iso: string) { scenario.nowMs = Date.parse(iso) },
  setWajibGantiSandi(v: boolean) { db.akun.forEach((a) => (a.wajib_ganti_sandi = v)) },
}