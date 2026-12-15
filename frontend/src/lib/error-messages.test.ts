import { describe, expect, it } from 'vitest'
import { ApiError, CODE_NETWORK_ERROR, CODE_UNKNOWN_RESPONSE } from '@/api/errors'
import { errorMessage, NETWORK_ERROR_MESSAGE } from './error-message'

const CONFLICT_CODES = [
  'BENTROK_RUANG',
  'BENTROK_PENGUJI',
  'DOSEN_TIDAK_TERSEDIA',
  'RUANG_TIDAK_TERSEDIA',
  'KELOMPOK_TIDAK_TERSEDIA',
  'KAPASITAS_RUANG_KURANG',
  'KELOMPOK_SUDAH_TERJADWAL',
  'JADWAL_DIBATALKAN',
  'RUANG_SUDAH_ADA',
  'JENIS_SUDAH_DIPAKAI',
  'KETERSEDIAAN_DIPAKAI',
]

describe('errorMessage', () => {
  it.each(CONFLICT_CODES)('shows the server message for 409 %s, never the raw code', (kode) => {
    const message = errorMessage(new ApiError({ status: 409, kode, pesan: 'Pesan dari server' }))
    expect(message).toBe('Pesan dari server')
    expect(message).not.toContain(kode)
  })

  it.each([
    [400, 'PERMINTAAN_RUSAK'],
    [404, 'TIDAK_DITEMUKAN'],
    [422, 'VALIDASI_GAGAL'],
  ])('shows the server message for %i', (status, kode) => {
    expect(errorMessage(new ApiError({ status, kode, pesan: 'Pesan dari server' }))).toBe('Pesan dari server')
  })

  it.each([
    [0, CODE_NETWORK_ERROR],
    [500, 'KESALAHAN_INTERNAL'],
    [502, CODE_UNKNOWN_RESPONSE],
  ])('shows a general message for status %i', (status, kode) => {
    expect(errorMessage(new ApiError({ status, kode, pesan: 'x' }))).toBe(NETWORK_ERROR_MESSAGE)
  })

  it('uses the given fallback and handles non-API errors', () => {
    expect(errorMessage(new Error('boom'), 'Gagal mengunduh CSV. Coba lagi.')).toBe('Gagal mengunduh CSV. Coba lagi.')
  })
})