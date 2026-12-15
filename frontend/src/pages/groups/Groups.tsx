import { keepPreviousData, useQuery } from '@tanstack/react-query'
import { Link, useSearchParams } from 'react-router'
import { listGroups } from '@/api/groups'
import { queryKeys } from '@/api/query-keys'
import { LoadError } from '@/components/LoadError'
import { Pagination } from '@/components/Pagination'

const smallButton =
  'inline-block rounded border border-slate-300 bg-white px-3 py-1.5 text-sm font-medium whitespace-nowrap hover:bg-slate-100 focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-brand-blue'
const linkClass = 'font-medium text-brand-blue underline hover:text-brand-navy'

function readPositiveInt(value: string | null, fallback: number, max = Infinity): number {
  const n = Number(value)
  return Number.isInteger(n) && n >= 1 ? Math.min(n, max) : fallback
}

/** /kelompok: all imported groups with their supervisor and members (M6-02). */
export function Groups() {
  const [searchParams, setSearchParams] = useSearchParams()
  const halaman = readPositiveInt(searchParams.get('halaman'), 1)
  const perHalaman = readPositiveInt(searchParams.get('per_halaman'), 20, 100)

  const query = useQuery({
    queryKey: queryKeys.groupList({ halaman, per_halaman: perHalaman }),
    queryFn: ({ signal }) => listGroups({ halaman, per_halaman: perHalaman }, signal),
    placeholderData: keepPreviousData,
  })

  const changePage = (next: number) => {
    const params = new URLSearchParams(searchParams)
    params.set('halaman', String(next))
    setSearchParams(params)
  }

  return (
    <section aria-labelledby="groups-title">
      <h1 id="groups-title" className="text-2xl font-semibold">
        Kelompok
      </h1>

      <div className="mt-4">
        {query.isPending ? (
          <p role="status" className="text-slate-700">
            Memuat…
          </p>
        ) : query.isError ? (
          <LoadError error={query.error} onRetry={() => void query.refetch()} />
        ) : query.data.data.length === 0 ? (
          <div className="rounded-lg border border-slate-200 bg-white p-6 text-center text-slate-700">
            {query.data.total === 0 ? (
              <>
                Belum ada kelompok.{' '}
                <Link to="/impor?jenis=kelompok" className={linkClass}>
                  Impor kelompok dari CSV
                </Link>
              </>
            ) : (
              'Tidak ada data di halaman ini.'
            )}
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
                    <th scope="col" className="px-4 py-2 font-medium">
                      Anggota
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
                      <td className="px-4 py-2">{group.anggota.length > 0 ? group.anggota.join(', ') : '–'}</td>
                      <td className="px-4 py-2 text-right">
                        <Link
                          to={`/kelompok/${encodeURIComponent(group.kode_kelompok)}/ketersediaan`}
                          aria-label={`Ketersediaan ${group.kode_kelompok}`}
                          className={smallButton}
                        >
                          Ketersediaan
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
              onChange={changePage}
            />
          </>
        )}
      </div>
    </section>
  )
}