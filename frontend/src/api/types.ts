// Type aliases over src/api/schema.d.ts (generated from openapi.yaml via
// `npm run gen:api`). Alias names match the contract's schema names so they
// map 1:1 to openapi.yaml. Do not hand-write response shapes here; when the
// contract changes, regenerate schema.d.ts and `tsc -b` flags affected code.
import type { components } from './schema'

type Schemas = components['schemas']

export type ErrorResponse = Schemas['Error']
export type Peran = Schemas['Peran']
export type KodeJenis = Schemas['KodeJenis']
export type KodeDosen = Schemas['KodeDosen']
export type Nrp = Schemas['Nrp']
export type KodeKelompok = Schemas['KodeKelompok']
export type StatusJadwal = Schemas['StatusJadwal']

export type PermintaanMasuk = Schemas['PermintaanMasuk']
export type Token = Schemas['Token']
export type PermintaanGantiSandi = Schemas['PermintaanGantiSandi']

export type LaporanImpor = Schemas['LaporanImpor']

export type Kelompok = Schemas['Kelompok']
export type HalamanKelompok = Schemas['HalamanKelompok']

export type Ruang = Schemas['Ruang']
export type RuangUbah = Schemas['RuangUbah']

export type JenisSidang = Schemas['JenisSidang']
export type JenisSidangAtur = Schemas['JenisSidangAtur']

export type BlokWaktu = Schemas['BlokWaktu']
export type Ketersediaan = Schemas['Ketersediaan']
export type KetersediaanRuang = Schemas['KetersediaanRuang']
export type KetersediaanKelompok = Schemas['KetersediaanKelompok']
export type KetersediaanGanti = Schemas['KetersediaanGanti']

export type Jadwal = Schemas['Jadwal']
export type JadwalBaru = Schemas['JadwalBaru']
export type JadwalUbah = Schemas['JadwalUbah']
export type HalamanJadwal = Schemas['HalamanJadwal']
export type SlotKosong = Schemas['SlotKosong']

/** Simple list response: { data } (rooms, defense types, my schedules, reminders). */
export interface ListResponse<T> {
  data: T[]
}

/** Shared pagination query params (halaman starts at 1, per_halaman 1–100). */
export interface Pagination {
  halaman?: number
  per_halaman?: number
}