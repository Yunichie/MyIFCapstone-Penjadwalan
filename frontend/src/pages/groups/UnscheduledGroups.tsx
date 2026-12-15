import { keepPreviousData, useQuery } from '@tanstack/react-query'
import { Link, useLocation, useSearchParams } from 'react-router'
import { listUnscheduledGroups } from '@/api/groups'
import { queryKeys } from '@/api/query-keys'
import type { Jadwal, KodeJenis } from '@/api/types'
import { LoadError } from '@/components/LoadError'
import { Pagination } from '@/components/Pagination'
import { formatDate, formatTime } from '@/lib/datetime'
import { JENIS_LABELS, JENIS_OPTIONS, parseJenis } from '@/lib/defense'

/** Navigation state set by the schedule form after a 201. */
export interface ScheduledState {
  scheduled?: Jadwal
}

function readPositiveInt(value: string | null, fallback: number, max = Infinity): number {
  const n = Number(value)
  return Number.isInteger(n) && n >= 1 ? Math.min(n, max) : fallback
}

/** Groups without a scheduled defense for one type (M6-10). Filters and page live in the query string (FE-08). */
export function UnscheduledGroups() {
  const [searchParams, setSearchParams] = useSearchParams()
  const location = useLocation()
  const jenis = parseJenis(searchParams.get('jenis'))
  const halaman = readPositiveInt(searchParams.get('halaman'), 1)
  const perHalaman = readPositiveInt(searchParams.get('per_halaman'), 20, 100)
  const scheduled = (location.state as ScheduledState | null)?.scheduled

  const query = useQuery({
    queryKey: queryKeys.unscheduledGroups({ jenis, halaman, per_halaman: perHalaman }),
    queryFn: ({ signal }) => listUnscheduledGroups({ jenis, halaman, per_halaman: perHalaman }, signal),
    placeholderData: keepPreviousData,
  })

  const update = (next: { jenis?: KodeJenis; halaman?: number }) => {
    const params = new URLSearchParams(searchParams)
    if (next.jenis) params.set('jenis', next.jenis)
    params.set('halaman', String(next.halaman ?? 1))
    setSearchParams(params)
  }

  return (
    <section aria-labelledby="unscheduled-title">
      <h1 id="unscheduled-title" className="text-2xl font-semibold">
        Belum terjadwal
      </h1>

      {scheduled && (
        <p role="status" className="mt-4 rounded border border-green-200 bg-green-50 px-3 py-2 text-sm text-green-900">
          {scheduled.kode_kelompok} dijadwalkan pada {formatDate(scheduled.mulai)}, {formatTime(scheduled.mulai)}–
          {formatTime(scheduled.selesai)} WIB di ruang {scheduled.kode_ruang}.
        </p>
      )}

      <div className="mt-4 flex items-center gap-2">
        <label htmlFor="unscheduled-jenis" className="text-sm font-medium text-slate-800">
          Jenis
        </label>
        <select
          id="unscheduled-jenis"
          value={jenis}
          onChange={(e) => update({ jenis: parseJenis(e.target.value) })}
          className="rounded border border-slate-400 bg-white px-3 py-2 text-sm focus-visible:outline-2 focus-visible:outline-offset-1 focus-visible:outline-brand-blue"
        >
          {JENIS_OPTIONS.map((j) => (
            <option key={j} value={j}>
              {JENIS_LABELS[j]}
            </option>
          ))}
        </select>
      </div>

      <div className="mt-4">
        {query.isPending ? (
          <p role="status" className="text-slate-700">
            Memuat…
          </p>
        ) : query.isError ? (
          <LoadError error={query.error} onRetry={() => void query.refetch()} />
        ) : query.data.data.length === 0 ? (
          <div className="rounded-lg border border-slate-200 bg-white p-6 text-center text-slate-700">
            {query.data.total === 0
              ? `Semua kelompok sudah terjadwal untuk sidang ${JENIS_LABELS[jenis].toLowerCase()}.`
              : 'Tidak ada data di halaman ini.'}
          </div>
        ) : (
          <>
            <div className="overflow-x-auto rounded-lg border border-slate-200 bg-white">
              <table className="w-full text-left text-sm">
                <thead className="border-b border-slate-200 bg-slate-100 text-slate-800">
                  <tr>
                    <th scope="col" className="px-4 py-2 font-medium">
                      Kode kelompok
                    </th>
                    <th scope="col" className="px-4 py-2 font-medium">
                      Nama
                    </th>
                    <th scope="col" className="px-4 py-2 font-medium">
                      Pembimbing
                    </th>
                    <th scope="col" className="px-4 py-2">
                      <span className="sr-only">Aksi</span>
                    </th>
                  </tr>
                </thead>
                <tbody>
                  {query.data.data.map((group) => (
                    <tr key={group.kode_kelompok} className="border-b border-slate-100 last:border-0">
                      <td className="px-4 py-2 font-medium whitespace-nowrap">{group.kode_kelompok}</td>
                      <td className="px-4 py-2">{group.nama}</td>
                      <td className="px-4 py-2">{group.pembimbing}</td>
                      <td className="px-4 py-2 text-right">
                        <Link
                          to={`/jadwal/baru?jenis=${jenis}&kelompok=${encodeURIComponent(group.kode_kelompok)}`}
                          aria-label={`Jadwalkan ${group.kode_kelompok}`}
                          className="inline-block rounded bg-brand-navy px-3 py-1.5 font-medium text-white hover:bg-brand-navy-dark focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-brand-blue"
                        >
                          Jadwalkan
                        </Link>
                      </td>
                    </tr>
                  ))}
                </tbody>
              </table>
            </div>
            <Pagination
              halaman={query.data.halaman}
              perHalaman={query.data.per_halaman}
              total={query.data.total}
              onChange={(h) => update({ halaman: h })}
            />
          </>
        )}
      </div>
    </section>
  )
}