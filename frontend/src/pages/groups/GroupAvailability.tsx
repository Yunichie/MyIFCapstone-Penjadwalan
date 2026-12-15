import { useQuery } from '@tanstack/react-query'
import { useParams, useSearchParams } from 'react-router'
import { getGroupAvailability } from '@/api/availability'
import { listDefenseTypes } from '@/api/defense-types'
import { queryKeys } from '@/api/query-keys'
import type { KodeJenis } from '@/api/types'
import { AvailabilityGrid, AvailabilityLegend } from '@/components/AvailabilityGrid'
import { BackLink } from '@/components/BackLink'
import { LoadError } from '@/components/LoadError'
import { WeekNav } from '@/components/WeekNav'
import { blocksToSlots } from '@/lib/availability'
import { addDays, formatDateOnly, isIsoDate, mondayOf, todayWib } from '@/lib/datetime'
import { JENIS_LABELS, JENIS_OPTIONS, parseJenis } from '@/lib/defense'

const selectClass =
  'rounded border border-slate-400 bg-white px-3 py-2 text-sm focus-visible:outline-2 focus-visible:outline-offset-1 focus-visible:outline-brand-blue'

/** /kelompok/:kode/ketersediaan: a group's availability blocks per defense type, read-only for the coordinator (M6-13). */
export function GroupAvailability() {
  const kode = useParams().kode ?? ''
  const [searchParams, setSearchParams] = useSearchParams()
  const jenis = parseJenis(searchParams.get('jenis'))
  const mingguParam = searchParams.get('minggu')

  const defenseTypes = useQuery({
    queryKey: queryKeys.defenseTypes,
    queryFn: ({ signal }) => listDefenseTypes(signal),
  })
  const query = useQuery({
    queryKey: queryKeys.groupAvailability(kode, jenis),
    queryFn: ({ signal }) => getGroupAvailability(kode, jenis, signal),
  })

  const defenseType = defenseTypes.data?.data.find((t) => t.kode === jenis)
  const today = todayWib()
  const monday = isIsoDate(mingguParam)
    ? mondayOf(mingguParam)
    : defenseType && (today < defenseType.jendela_mulai || today > defenseType.jendela_selesai)
      ? mondayOf(defenseType.jendela_mulai)
      : mondayOf(today)
  const days = [0, 1, 2, 3, 4].map((i) => addDays(monday, i))

  const update = (next: { jenis?: KodeJenis; minggu?: string }) => {
    const params = new URLSearchParams(searchParams)
    if (next.jenis) {
      params.set('jenis', next.jenis)
      params.delete('minggu')
    }
    if (next.minggu) params.set('minggu', next.minggu)
    setSearchParams(params)
  }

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
            onChange={(e) => update({ jenis: parseJenis(e.target.value) })}
            className={selectClass}
          >
            {JENIS_OPTIONS.map((j) => (
              <option key={j} value={j}>
                {JENIS_LABELS[j]}
              </option>
            ))}
          </select>
        </div>
        <WeekNav monday={monday} onChange={(m) => update({ minggu: m })} />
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