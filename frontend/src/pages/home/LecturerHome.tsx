import { useQueries, useQuery } from '@tanstack/react-query'
import { Link } from 'react-router'
import { getMyAvailability } from '@/api/availability'
import { queryKeys } from '@/api/query-keys'
import { getMySchedules } from '@/api/schedules'
import { LoadError } from '@/components/LoadError'
import { Notice } from '@/components/Notice'
import { ReminderBanner } from '@/components/ReminderBanner'
import { todayWib, wibDate } from '@/lib/datetime'
import { JENIS_LABELS, JENIS_OPTIONS } from '@/lib/defense'
import { linkClass } from '@/lib/styles'
import { ScheduleCard } from '@/pages/my-schedules/ScheduleCard'

const UPCOMING_LIMIT = 3

export function LecturerHome() {
  const availability = useQueries({
    queries: JENIS_OPTIONS.map((jenis) => ({
      queryKey: queryKeys.myAvailability(jenis),
      queryFn: ({ signal }: { signal: AbortSignal }) => getMyAvailability(jenis, signal),
    })),
  })
  const schedules = useQuery({ queryKey: queryKeys.mySchedules, queryFn: ({ signal }) => getMySchedules({}, signal) })

  // /jadwal/saya is already sorted by mulai.
  const today = todayWib()
  const upcoming = (schedules.data?.data ?? []).filter((j) => wibDate(j.mulai) >= today).slice(0, UPCOMING_LIMIT)

  return (
    <>
      <ReminderBanner peran="dosen" />

      {JENIS_OPTIONS.map((jenis, i) =>
        availability[i].data?.blok.length === 0 ? (
          <Notice key={jenis}>
            {`Anda belum mengisi waktu luang sidang ${JENIS_LABELS[jenis].toLowerCase()}, jadi belum bisa dijadwalkan sebagai penguji.`}{' '}
            <Link to={`/ketersediaan/saya?jenis=${jenis}`} className={linkClass}>
              Isi waktu luang
            </Link>
          </Notice>
        ) : null,
      )}

      <div>
        <div className="flex items-baseline justify-between gap-2">
          <h2 className="font-semibold text-brand-navy">Jadwal menguji terdekat</h2>
          <Link to="/jadwal/saya" className={`text-sm ${linkClass}`}>
            Lihat semua
          </Link>
        </div>
        <div className="mt-3">
          {schedules.isPending ? (
            <p role="status" className="text-slate-700">
              Memuat…
            </p>
          ) : schedules.isError ? (
            <LoadError error={schedules.error} onRetry={() => void schedules.refetch()} />
          ) : upcoming.length === 0 ? (
            <p className="rounded-lg border border-dashed border-slate-300 bg-white p-4 text-sm text-slate-700">
              Belum ada jadwal menguji.
            </p>
          ) : (
            <div className="grid gap-4 md:grid-cols-3">
              {upcoming.map((jadwal) => (
                <ScheduleCard key={jadwal.id} jadwal={jadwal} />
              ))}
            </div>
          )}
        </div>
      </div>
    </>
  )
}