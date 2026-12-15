import { useQueries, useQuery } from '@tanstack/react-query'
import { Link } from 'react-router'
import { getMyGroupAvailability } from '@/api/availability'
import { queryKeys } from '@/api/query-keys'
import { getMySchedules } from '@/api/schedules'
import { LoadError } from '@/components/LoadError'
import { Notice } from '@/components/Notice'
import { ReminderBanner } from '@/components/ReminderBanner'
import { JENIS_LABELS, JENIS_OPTIONS } from '@/lib/defense'
import { linkClass } from '@/lib/styles'
import { ScheduleCard, UnscheduledCard } from '@/pages/my-schedules/ScheduleCard'

export function StudentHome() {
  const availability = useQueries({
    queries: JENIS_OPTIONS.map((jenis) => ({
      queryKey: queryKeys.myGroupAvailability(jenis),
      queryFn: ({ signal }: { signal: AbortSignal }) => getMyGroupAvailability(jenis, signal),
    })),
  })
  const schedules = useQuery({ queryKey: queryKeys.mySchedules, queryFn: ({ signal }) => getMySchedules({}, signal) })

  return (
    <>
      <ReminderBanner peran="mahasiswa" />

      {JENIS_OPTIONS.map((jenis, i) => {
        const jadwal = schedules.data?.data.find((j) => j.jenis === jenis)
        return !jadwal && availability[i].data?.blok.length === 0 ? (
          <Notice key={jenis}>
            {`Waktu hadir kelompok untuk sidang ${JENIS_LABELS[jenis].toLowerCase()} belum diisi, jadi kelompok dianggap bisa hadir kapan saja di jam kerja.`}{' '}
            <Link to={`/kelompok/saya/ketersediaan?jenis=${jenis}`} className={linkClass}>
              Isi waktu hadir
            </Link>
          </Notice>
        ) : null
      })}

      <div>
        <div className="flex items-baseline justify-between gap-2">
          <h2 className="font-semibold text-brand-navy">Status sidang</h2>
          <Link to="/jadwal/saya" className={`text-sm ${linkClass}`}>
            Lihat detail
          </Link>
        </div>
        <div className="mt-3">
          {schedules.isPending ? (
            <p role="status" className="text-slate-700">
              Memuat…
            </p>
          ) : schedules.isError ? (
            <LoadError error={schedules.error} onRetry={() => void schedules.refetch()} />
          ) : (
            <div className="grid gap-4 md:grid-cols-2">
              {JENIS_OPTIONS.map((jenis) => {
                const jadwal = schedules.data.data.find((j) => j.jenis === jenis)
                return jadwal ? <ScheduleCard key={jenis} jadwal={jadwal} /> : <UnscheduledCard key={jenis} jenis={jenis} />
              })}
            </div>
          )}
        </div>
      </div>
    </>
  )
}