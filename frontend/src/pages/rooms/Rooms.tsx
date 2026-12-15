import { useState } from 'react'
import { useQuery } from '@tanstack/react-query'
import { Link } from 'react-router'
import { queryKeys } from '@/api/query-keys'
import { listRooms } from '@/api/rooms'
import type { Ruang } from '@/api/types'
import { LoadError } from '@/components/LoadError'
import { RoomDialog } from './RoomDialog'

const primaryButton =
  'rounded bg-brand-navy px-4 py-2 text-sm font-medium text-white hover:bg-brand-navy-dark focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-brand-blue'
const smallButton =
  'rounded border border-slate-300 bg-white px-3 py-1.5 text-sm font-medium hover:bg-slate-100 focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-brand-blue'

/** /ruang: list, add, and edit rooms (M6-01). */
export function Rooms() {
  const [dialog, setDialog] = useState<{ room?: Ruang } | null>(null)
  const [message, setMessage] = useState<string | null>(null)
  const query = useQuery({
    queryKey: queryKeys.allRooms,
    queryFn: ({ signal }) => listRooms({}, signal),
  })

  return (
    <section aria-labelledby="rooms-title">
      <div className="flex flex-wrap items-center justify-between gap-3">
        <h1 id="rooms-title" className="text-2xl font-semibold">
          Ruang
        </h1>
        <button type="button" onClick={() => setDialog({})} className={primaryButton}>
          Tambah ruang
        </button>
      </div>

      {message && (
        <p role="status" className="mt-4 rounded border border-green-200 bg-green-50 px-3 py-2 text-sm text-green-900">
          {message}
        </p>
      )}

      <div className="mt-4">
        {query.isPending ? (
          <p role="status" className="text-slate-700">
            Memuat…
          </p>
        ) : query.isError ? (
          <LoadError error={query.error} onRetry={() => void query.refetch()} />
        ) : query.data.data.length === 0 ? (
          <div className="rounded-lg border border-slate-200 bg-white p-6 text-center text-slate-700">
            Belum ada ruang. Tambahkan ruang untuk mulai menjadwalkan.
          </div>
        ) : (
          <div className="overflow-x-auto rounded-lg border border-slate-200 bg-white">
            <table className="w-full text-left text-sm">
              <thead className="border-b border-slate-200 bg-slate-100 text-slate-800">
                <tr>
                  <th scope="col" className="px-4 py-2 font-medium">
                    Kode
                  </th>
                  <th scope="col" className="px-4 py-2 font-medium">
                    Nama
                  </th>
                  <th scope="col" className="px-4 py-2 font-medium">
                    Kapasitas
                  </th>
                  <th scope="col" className="px-4 py-2 font-medium">
                    Status
                  </th>
                  <th scope="col" className="px-4 py-2">
                    <span className="sr-only">Aksi</span>
                  </th>
                </tr>
              </thead>
              <tbody>
                {query.data.data.map((room) => (
                  <tr key={room.kode} className="border-b border-slate-100 last:border-0">
                    <td className="px-4 py-2 font-medium whitespace-nowrap">{room.kode}</td>
                    <td className="px-4 py-2">{room.nama}</td>
                    <td className="px-4 py-2">{room.kapasitas ?? 'Tidak diketahui'}</td>
                    <td className="px-4 py-2">
                      {room.aktif === false ? (
                        <span className="rounded bg-slate-100 px-2 py-0.5 text-xs text-slate-700">Nonaktif</span>
                      ) : (
                        <span className="rounded bg-green-50 px-2 py-0.5 text-xs text-green-900">Aktif</span>
                      )}
                    </td>
                    <td className="px-4 py-2">
                      <div className="flex justify-end gap-2 whitespace-nowrap">
                        <Link
                          to={`/ruang/${encodeURIComponent(room.kode)}/ketersediaan`}
                          aria-label={`Ketersediaan ${room.kode}`}
                          className={smallButton}
                        >
                          Ketersediaan
                        </Link>
                        <button
                          type="button"
                          aria-label={`Ubah ${room.kode}`}
                          onClick={() => setDialog({ room })}
                          className={smallButton}
                        >
                          Ubah
                        </button>
                      </div>
                    </td>
                  </tr>
                ))}
              </tbody>
            </table>
          </div>
        )}
      </div>

      {dialog && (
        <RoomDialog
          room={dialog.room}
          onClose={() => setDialog(null)}
          onDone={(text) => {
            setDialog(null)
            setMessage(text)
          }}
        />
      )}
    </section>
  )
}