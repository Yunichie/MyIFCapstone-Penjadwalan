import { isApiError } from '@/api/errors'
import { createRoom, updateRoom } from '@/api/rooms'
import type { LaporanImpor } from '@/api/types'
import type { RoomRow } from './converters'

function reason(error: unknown): string {
  if (!isApiError(error)) return 'Terjadi kesalahan'
  if (error.detail) {
    return Object.entries(error.detail)
      .map(([field, text]) => `${field} ${String(text)}`)
      .join('; ')
  }
  return error.pesan
}

/**
 * There is no import endpoint for rooms, so each row goes to POST /ruang;
 * an existing code is updated with PATCH so importing twice does not fail.
 * A network or server error stops the import and is returned with the rows done so far.
 */
export async function importRooms(
  rows: RoomRow[],
): Promise<{ report: LaporanImpor; stoppedAt?: number; error?: unknown }> {
  const report: LaporanImpor = { diproses: rows.length, berhasil: 0, gagal: [] }

  for (const row of rows) {
    const kapasitas = row.kapasitas === '' ? null : Number(row.kapasitas)
    if (kapasitas !== null && !(Number.isInteger(kapasitas) && kapasitas >= 1)) {
      report.gagal.push({ baris: row.baris, alasan: 'kapasitas harus bilangan bulat minimal 1 atau kosong' })
      continue
    }
    const aktifText = row.aktif.toLowerCase()
    if (!['', 'true', 'false'].includes(aktifText)) {
      report.gagal.push({ baris: row.baris, alasan: 'aktif harus true atau false' })
      continue
    }
    const fields = { nama: row.nama, kapasitas, aktif: aktifText !== 'false' }

    try {
      try {
        await createRoom({ kode: row.kode, ...fields })
      } catch (error) {
        if (!isApiError(error) || error.kode !== 'RUANG_SUDAH_ADA') throw error
        await updateRoom(row.kode, fields)
      }
      report.berhasil++
    } catch (error) {
      if (isApiError(error) && error.status >= 400 && error.status < 500 && error.status !== 401 && error.status !== 403) {
        report.gagal.push({ baris: row.baris, alasan: reason(error) })
      } else {
        return { report: { ...report, diproses: rows.indexOf(row) }, stoppedAt: row.baris, error }
      }
    }
  }
  return { report }
}