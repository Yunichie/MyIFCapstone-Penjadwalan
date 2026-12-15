import { useQuery } from '@tanstack/react-query'
import { queryKeys } from '@/api/query-keys'
import { getMySchedules } from '@/api/schedules'
import { LoadError } from '@/components/LoadError'
import { formatDayHeader, formatTime, wibDate } from '@/lib/datetime'
import { JENIS_LABELS } from '@/lib/defense'

/** "Jadwal saya" side panel on the lecturer availability screen (wireframe). */
export function MyScheduleList() {
  const query = useQuery({ queryKey: queryKeys.mySchedules, queryFn: ({ signal }) => getMySchedules({}, signal) })

  return (
    <aside aria-labelledby="my-schedule-list-title" className="rounded-lg border border-slate-200 bg-white p-4 lg:w-72 lg:shrink-0">
      <h2 id="my-schedule-list-title" className="font-semibold text-brand-navy">
        Jadwal saya
      </h2>
      <div className="mt-3">
        {query.isPending ? (
          <p role="status" className="text-sm text-slate-700">
            Memuat…
          </p>
        ) : query.isError ? (
          <LoadError error={query.error} onRetry={() => void query.refetch()} />
        ) : query.data.data.length === 0 ? (
          <p className="text-sm text-slate-700">Belum ada jadwal menguji.</p>
        ) : (
          <ul className="space-y-3 text-sm">
            {query.data.data.map((j) => (
              <li key={j.id}>
                <p>
                  {formatDayHeader(wibDate(j.mulai))} {formatTime(j.mulai)}–{formatTime(j.selesai)} {j.kode_ruang}
                </p>
                <p className="text-slate-600">
                  {j.kode_kelompok} ({JENIS_LABELS[j.jenis]})
                </p>
              </li>
            ))}
          </ul>
        )}
      </div>
    </aside>
  )
}