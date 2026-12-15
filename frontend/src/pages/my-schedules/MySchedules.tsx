import { useQuery } from '@tanstack/react-query'
import { useSearchParams } from 'react-router'
import { queryKeys } from '@/api/query-keys'
import { getMySchedules } from '@/api/schedules'
import type { KodeJenis } from '@/api/types'
import { LoadError } from '@/components/LoadError'
import { ReminderBanner } from '@/components/ReminderBanner'
import { JENIS_LABELS, JENIS_OPTIONS } from '@/lib/defense'
import { useSession } from '@/store/session'
import { ScheduleCard, UnscheduledCard } from './ScheduleCard'

const selectClass =
  'rounded border border-slate-400 bg-white px-3 py-2 text-sm focus-visible:outline-2 focus-visible:outline-offset-1 focus-visible:outline-brand-blue'

/** /jadwal/saya: mahasiswa see their group's defenses, dosen the defenses they examine (M6-08, M6-11). */
export function MySchedules() {
  const role = useSession((s) => s.session?.peran)
  const [searchParams, setSearchParams] = useSearchParams()
  const jenisParam = searchParams.get('jenis')
  const jenis = JENIS_OPTIONS.find((j) => j === jenisParam)
  const jenisShown: KodeJenis[] = jenis ? [jenis] : JENIS_OPTIONS

  const query = useQuery({ queryKey: queryKeys.mySchedules, queryFn: ({ signal }) => getMySchedules({}, signal) })
  const schedules = (query.data?.data ?? []).filter((j) => jenisShown.includes(j.jenis))

  if (!role) return null

  return (
    <section aria-labelledby="my-schedules-title" className="space-y-4">
      <h1 id="my-schedules-title" className="text-2xl font-semibold">
        Jadwal saya
      </h1>
      <ReminderBanner peran={role} />

      <div className="flex flex-col gap-1 rounded-lg border border-slate-200 bg-white p-3 sm:flex-row sm:items-center sm:gap-2">
        <label htmlFor="my-schedules-jenis" className="text-sm font-medium text-slate-800">
          Jenis
        </label>
        <select
          id="my-schedules-jenis"
          value={jenis ?? ''}
          onChange={(e) => setSearchParams(e.target.value ? { jenis: e.target.value } : {})}
          className={selectClass}
        >
          <option value="">Semua</option>
          {JENIS_OPTIONS.map((j) => (
            <option key={j} value={j}>
              {JENIS_LABELS[j]}
            </option>
          ))}
        </select>
      </div>

      {query.isPending ? (
        <p role="status" className="text-slate-700">
          Memuat…
        </p>
      ) : query.isError ? (
        <LoadError error={query.error} onRetry={() => void query.refetch()} />
      ) : role === 'mahasiswa' ? (
        <div className="grid gap-4 md:grid-cols-2">
          {jenisShown.map((j) => {
            const jadwal = schedules.find((s) => s.jenis === j)
            return jadwal ? <ScheduleCard key={j} jadwal={jadwal} /> : <UnscheduledCard key={j} jenis={j} />
          })}
        </div>
      ) : schedules.length === 0 ? (
        <p className="rounded-lg border border-dashed border-slate-300 bg-white p-4 text-sm text-slate-700">
          Belum ada jadwal menguji{jenis ? ` untuk sidang ${JENIS_LABELS[jenis].toLowerCase()}` : ''}.
        </p>
      ) : (
        <div className="grid gap-4 md:grid-cols-2">
          {schedules.map((jadwal) => (
            <ScheduleCard key={jadwal.id} jadwal={jadwal} />
          ))}
        </div>
      )}
    </section>
  )
}