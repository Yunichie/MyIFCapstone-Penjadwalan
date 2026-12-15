import { useQuery } from '@tanstack/react-query'
import { useParams } from 'react-router'
import { getGroupAvailability } from '@/api/availability'
import { queryKeys } from '@/api/query-keys'
import { AvailabilityGrid, AvailabilityLegend } from '@/components/AvailabilityGrid'
import { BackLink } from '@/components/BackLink'
import { LoadError } from '@/components/LoadError'
import { WeekNav } from '@/components/WeekNav'
import { useDefenseTypes } from '@/hooks/useDefenseTypes'
import { useWeekParams } from '@/hooks/useWeekParams'
import { blocksToSlots } from '@/lib/availability'
import { formatDateOnly } from '@/lib/datetime'
import { JENIS_LABELS, JENIS_OPTIONS, parseJenis } from '@/lib/defense'
import { selectClass } from '@/lib/styles'

/** /kelompok/:kode/ketersediaan: a group's availability blocks per defense type, read-only for the coordinator (M6-13). */
export function GroupAvailability() {
  const kode = useParams().kode ?? ''
  const defenseTypes = useDefenseTypes()
  const { jenis, defenseType, monday, days, setJenis, setWeek } = useWeekParams(defenseTypes.data?.data)
  const query = useQuery({
    queryKey: queryKeys.groupAvailability(kode, jenis),
    queryFn: ({ signal }) => getGroupAvailability(kode, jenis, signal),
  })

  const failed = [query, defenseTypes].find((q) => q.isError)

  return (
    <section aria-labelledby="group-availability-title">
      <div className="flex items-center gap-2">
        <BackLink to="/kelompok" label="Kembali ke daftar kelompok" />
        <h1 id="group-availability-title" className="text-2xl font-semibold">
          Ketersediaan kelompok {kode}
        </h1>
      </div>

      <div className="mt-4 flex flex-wrap items-end gap-4 rounded-lg border border-slate-200 bg-white p-3">
        <div className="flex flex-col gap-1">
          <label htmlFor="group-availability-jenis" className="text-sm font-medium text-slate-800">
            Jenis
          </label>
          <select
            id="group-availability-jenis"
            value={jenis}
            onChange={(e) => setJenis(parseJenis(e.target.value))}
            className={selectClass}
          >
            {JENIS_OPTIONS.map((j) => (
              <option key={j} value={j}>
                {JENIS_LABELS[j]}
              </option>
            ))}
          </select>
        </div>
        <WeekNav monday={monday} onChange={setWeek} />
        <div className="ml-auto">
          <AvailabilityLegend />
        </div>
      </div>

      <div className="mt-4 space-y-3">
        {defenseType && (
          <p className="text-sm text-slate-700">
            Jendela sidang {JENIS_LABELS[jenis].toLowerCase()}: {formatDateOnly(defenseType.jendela_mulai)} –{' '}
            {formatDateOnly(defenseType.jendela_selesai)}
          </p>
        )}
        {failed ? (
          <LoadError
            error={failed.error}
            onRetry={() => [query, defenseTypes].filter((q) => q.isError).forEach((q) => void q.refetch())}
          />
        ) : !query.data ? (
          <p role="status" className="text-slate-700">
            Memuat…
          </p>
        ) : (
          <>
            {query.data.blok.length === 0 && (
              <p className="rounded border border-amber-200 bg-amber-50 px-3 py-2 text-sm text-amber-900">
                Kelompok belum mengisi ketersediaan untuk sidang {JENIS_LABELS[jenis].toLowerCase()}.
              </p>
            )}
            <AvailabilityGrid days={days} selected={blocksToSlots(query.data.blok)} />
          </>
        )}
      </div>
    </section>
  )
}