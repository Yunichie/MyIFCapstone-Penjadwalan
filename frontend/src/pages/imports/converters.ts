import { readTable, toCsv } from '@/lib/csv'

/** The file does not have the columns this data type needs. */
export class ImportFormatError extends Error {}

function requireColumns(header: string[], columns: string[], file: string) {
  const missing = columns.filter((c) => !header.includes(c))
  if (missing.length > 0) {
    throw new ImportFormatError(`Berkas ${file} tidak punya kolom ${missing.join(', ')}`)
  }
}

/** mahasiswa.csv (nrp,nama,email,…) or dosen.csv (kode_dosen,nama,email) → identitas,nama,email,peran. */
export function toAccountCsv(text: string, peran: 'mahasiswa' | 'dosen'): string {
  const idColumn = peran === 'mahasiswa' ? 'nrp' : 'kode_dosen'
  const { header, records } = readTable(text)
  requireColumns(header, [idColumn, 'nama', 'email'], peran)
  return toCsv([
    ['identitas', 'nama', 'email', 'peran'],
    ...records.map((r) => [r[idColumn], r.nama, r.email, peran]),
  ])
}

/** kelompok.csv + optional anggota_kelompok.csv (kode_kelompok,nrp,…) → kode_kelompok,nama,pembimbing[,anggota]. */
export function toGroupCsv(groupsText: string, membersText?: string): string {
  const groups = readTable(groupsText)
  requireColumns(groups.header, ['kode_kelompok', 'nama', 'pembimbing'], 'kelompok')
  if (membersText === undefined) {
    return toCsv([
      ['kode_kelompok', 'nama', 'pembimbing'],
      ...groups.records.map((r) => [r.kode_kelompok, r.nama, r.pembimbing]),
    ])
  }

  const members = readTable(membersText)
  requireColumns(members.header, ['kode_kelompok', 'nrp'], 'anggota kelompok')
  const byGroup = new Map<string, string[]>()
  for (const m of members.records) {
    byGroup.set(m.kode_kelompok, [...(byGroup.get(m.kode_kelompok) ?? []), m.nrp])
  }
  return toCsv([
    ['kode_kelompok', 'nama', 'pembimbing', 'anggota'],
    ...groups.records.map((r) => [r.kode_kelompok, r.nama, r.pembimbing, (byGroup.get(r.kode_kelompok) ?? []).join(';')]),
  ])
}

export interface RoomRow {
  /** Line in the file (header is line 1). */
  baris: number
  kode: string
  nama: string
  kapasitas: string
  aktif: string
}

/** ruang.csv (kode,nama[,kapasitas][,aktif]) → rows to send one by one. */
export function readRooms(text: string): RoomRow[] {
  const { header, records } = readTable(text)
  requireColumns(header, ['kode', 'nama'], 'ruang')
  return records.map((r, i) => ({
    baris: i + 2,
    kode: r.kode,
    nama: r.nama,
    kapasitas: r.kapasitas ?? '',
    aktif: r.aktif ?? '',
  }))
}