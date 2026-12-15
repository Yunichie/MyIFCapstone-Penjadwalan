import type { ReactNode } from 'react'
import { useQuery } from '@tanstack/react-query'
import { Link } from 'react-router'
import { getLecturerAvailability } from '@/api/availability'
import type { ApiError } from '@/api/errors'
import { queryKeys } from '@/api/query-keys'
import { listSchedules } from '@/api/schedules'
import type { JadwalBaru, KodeJenis, KodeKelompok } from '@/api/types'
import { formatDate, formatTime, wibDate } from '@/lib/datetime'
import { JENIS_LABELS } from '@/lib/defense'

const linkClass = 'font-medium text-brand-blue underline hover:text-brand-navy'

function LecturerAvailability({ kode, jenis, tanggal }: { kode: string; jenis: KodeJenis; tanggal: string }) {
  const query = useQuery({
    queryKey: queryKeys.lecturerAvailability(kode, jenis),
    queryFn: ({ signal }) => getLecturerAvailability({ kode_dosen: kode, jenis }, signal),
  })
  if (query.isPending) return <p className="mt-2 text-slate-700">Memuat waktu luang {kode}…</p>
  if (query.isError) return <p className="mt-2 text-slate-700">Waktu luang {kode} gagal dimuat.</p>

  const blocks = query.data.blok.filter((b) => wibDate(b.mulai) === tanggal)
  return (
    <div className="mt-2">
      <p className="font-medium">Waktu luang {kode} pada tanggal ini:</p>
      {blocks.length === 0 ? (
        <p className="text-slate-700">Tidak ada.</p>
      ) : (
        <ul className="list-inside list-disc">
          {blocks.map((b) => (
            <li key={b.mulai}>
              {formatTime(b.mulai)}–{formatTime(b.selesai)} WIB
            </li>
          ))}
        </ul>
      )}
    </div>
  )
}

function ExistingSchedule({ kode, jenis }: { kode: KodeKelompok; jenis: KodeJenis }) {
  const params = { jenis, status: 'terjadwal' as const, per_halaman: 100 }
  const query = useQuery({
    queryKey: queryKeys.scheduleList(params),
    queryFn: ({ signal }) => listSchedules(params, signal),
  })
  const found = query.data?.data.find((j) => j.kode_kelompok === kode)
  if (query.isPending) return null
  if (!found) {
    return (
      <p className="mt-2">
        Lihat jadwalnya di{' '}
        <Link to="/jadwal" className={linkClass}>
          Kalender
        </Link>
        .
      </p>
    )
  }
  return (
    <p className="mt-2">
      Jadwal saat ini: {formatDate(found.mulai)}, {formatTime(found.mulai)}–{formatTime(found.selesai)} WIB, ruang{' '}
      {found.kode_ruang}, panel {found.panel.join(', ')}.
    </p>
  )
}

interface ConflictNoticeProps {
  error: ApiError
  jenis: KodeJenis
  kodeKelompok: KodeKelompok
  tanggal: string
  /** The rejected request, shown as a summary (absent when the slot search itself was rejected). */
  attempt?: JadwalBaru
  pembimbing?: string
}

/** 409 from POST /jadwal or GET /jadwal/slot-kosong: server message, what was tried, and what to do next. */
export function ConflictNotice({ error, jenis, kodeKelompok, tanggal, attempt, pembimbing }: ConflictNoticeProps) {
  const dosen = typeof error.detail?.kode_dosen === 'string' ? error.detail.kode_dosen : null

  let hint: ReactNode = null
  switch (error.kode) {
    case 'BENTROK_RUANG':
      hint = 'Daftar slot kosong sudah dimuat ulang. Pilih slot lain lalu tekan Jadwalkan lagi.'
      break
    case 'BENTROK_PENGUJI':
      hint = `Ganti jam atau ganti dosen ${dosen ?? ''}. Daftar slot kosong sudah dimuat ulang.`
      break
    case 'DOSEN_TIDAK_TERSEDIA':
      hint = (
        <>
          Pilih jam lain atau ganti dosen {dosen}.
          {dosen && <LecturerAvailability kode={dosen} jenis={jenis} tanggal={tanggal} />}
        </>
      )
      break
    case 'RUANG_TIDAK_TERSEDIA':
      hint = (
        <>
          Pilih ruang atau jam lain.{' '}
          {attempt && (
            <Link to={`/ruang/${encodeURIComponent(attempt.kode_ruang)}/ketersediaan`} className={linkClass}>
              Lihat ketersediaan ruang {attempt.kode_ruang}
            </Link>
          )}
        </>
      )
      break
    case 'KELOMPOK_TIDAK_TERSEDIA':
      hint = (
        <>
          Pilih jam yang sesuai waktu hadir kelompok.{' '}
          <Link to={`/kelompok/${encodeURIComponent(kodeKelompok)}/ketersediaan?jenis=${jenis}`} className={linkClass}>
            Lihat waktu hadir kelompok
          </Link>
        </>
      )
      break
    case 'KAPASITAS_RUANG_KURANG':
      hint = 'Pilih ruang yang lebih besar. Daftar ruang sudah dimuat ulang.'
      break
    case 'KELOMPOK_SUDAH_TERJADWAL':
      hint = <ExistingSchedule kode={kodeKelompok} jenis={jenis} />
      break
  }

  return (
    <div role="alert" className="space-y-3 rounded-lg border border-red-200 bg-red-50 p-4 text-sm text-red-900">
      <p className="font-semibold">
        <span aria-hidden="true">⚠ </span>
        {error.pesan}
      </p>
      {attempt && (
        <div className="rounded border border-red-100 bg-white p-3 text-slate-800">
          <p>
            {attempt.kode_kelompok} · {JENIS_LABELS[attempt.jenis]} · {tanggal}
          </p>
          <p>
            Panel: {attempt.panel.map((d) => (d === pembimbing ? `${d} (pembimbing)` : d)).join(', ')}
          </p>
          <p>
            Ruang {attempt.kode_ruang} · Mulai {formatTime(attempt.mulai)}
          </p>
        </div>
      )}
      {hint && <div className="text-slate-800">{hint}</div>}
    </div>
  )
}