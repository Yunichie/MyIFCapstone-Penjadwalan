import { useState } from 'react'
import { keepPreviousData, useQueries, useQuery } from '@tanstack/react-query'
import { Link, useSearchParams } from 'react-router'
import { listDefenseTypes } from '@/api/defense-types'
import { listUnscheduledGroups } from '@/api/groups'
import { queryKeys } from '@/api/query-keys'
import { listRooms } from '@/api/rooms'
import { listSchedules } from '@/api/schedules'
import type { Jadwal, JenisSidang, KodeJenis, Ruang } from '@/api/types'
import { LoadError } from '@/components/LoadError'
import { addDays, formatWeekRange, isIsoDate, mondayOf, todayWib } from '@/lib/datetime'
import { JENIS_LABELS, JENIS_OPTIONS, parseJenis } from '@/lib/defense'
import { ExportButton } from './ExportButton'
import { ScheduleDialog } from './ScheduleDialog'
import { WeekGrid } from './WeekGrid'

const SIDEBAR_PARAMS = { halaman: 1, per_halaman: 10 }

const selectClass =
  'rounded border border-slate-400 bg-white px-3 py-2 text-sm focus-visible:outline-2 focus-visible:outline-offset-1 focus-visible:outline-brand-blue'
const navButton =
  'rounded border border-slate-300 bg-white px-3 py-1.5 text-sm hover:bg-slate-100 focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-brand-blue'

/** Without ?minggu=, open the current week, or the first week of the defense window when today is outside it. */
function defaultMonday(defenseType?: JenisSidang): string {
  const today = todayWib()
  if (defenseType && (today < defenseType.jendela_mulai || today > defenseType.jendela_selesai)) {
    return mondayOf(defenseType.jendela_mulai)
  }
  return mondayOf(today)
}

function UnscheduledPanel({ jenis }: { jenis: KodeJenis }) {
  const query = useQuery({
    queryKey: queryKeys.unscheduledGroups({ jenis, ...SIDEBAR_PARAMS }),
    queryFn: ({ signal }) => listUnscheduledGroups({ jenis, ...SIDEBAR_PARAMS }, signal),
  })

  return (
    <aside aria-labelledby="sidebar-title" className="rounded-lg border border-slate-200 bg-white p-4 lg:w-72 lg:shrink-0">
      <h2 id="sidebar-title" className="text-center font-semibold text-brand-navy">
        Belum terjadwal
      </h2>
      <div className="mt-3">
        {query.isPending ? (
          <p role="status" className="text-sm text-slate-700">
            Memuat…
          </p>
        ) : query.isError ? (
          <LoadError error={query.error} onRetry={() => void query.refetch()} />
        ) : query.data.data.length === 0 ? (
          <p className="text-sm text-slate-700">
            Semua kelompok sudah terjadwal untuk sidang {JENIS_LABELS[jenis].toLowerCase()}.
          </p>
        ) : (
          <>
            <ul className="space-y-2">
              {query.data.data.map((group) => (
                <li
                  key={group.kode_kelompok}
                  className="flex items-center justify-between gap-2 rounded border border-slate-200 px-3 py-2"
                >
                  <div className="min-w-0 text-sm">
                    <p className="truncate font-medium">{group.kode_kelompok}</p>
                    <p className="text-xs text-slate-600">Pembimbing {group.pembimbing}</p>
                  </div>
                  <Link
                    to={`/jadwal/baru?jenis=${jenis}&kelompok=${encodeURIComponent(group.kode_kelompok)}`}
                    aria-label={`Jadwalkan ${group.kode_kelompok}`}
                    className="shrink-0 rounded bg-brand-navy px-3 py-1.5 text-sm font-medium text-white hover:bg-brand-navy-dark focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-brand-blue"
                  >
                    Jadwalkan
                  </Link>
                </li>
              ))}
            </ul>
            {query.data.total > query.data.data.length && (
              <Link
                to={`/kelompok/belum-terjadwal?jenis=${jenis}`}
                className="mt-3 block text-center text-sm font-medium text-brand-blue underline hover:text-brand-navy"
              >
                Lihat semua ({query.data.total})
              </Link>
            )}
          </>
        )}
      </div>
    </aside>
  )
}

interface WeekViewProps {
  jenis: KodeJenis
  monday: string
  kodeRuang: string
  defenseType?: JenisSidang
  rooms: Ruang[]
}

function WeekView({ jenis, monday, kodeRuang, defenseType, rooms }: WeekViewProps) {
  const [selected, setSelected] = useState<Jadwal | null>(null)
  const [message, setMessage] = useState<string | null>(null)
  const days = [0, 1, 2, 3, 4].map((i) => addDays(monday, i))

  // GET /jadwal filters by a single date, so the week is five requests. 100 per day covers every group.
  const dayQueries = useQueries({
    queries: days.map((tanggal) => {
      const params = {
        jenis,
        tanggal,
        status: 'terjadwal' as const,
        per_halaman: 100,
        ...(kodeRuang ? { kode_ruang: kodeRuang } : {}),
      }
      return {
        queryKey: queryKeys.scheduleList(params),
        queryFn: ({ signal }: { signal: AbortSignal }) => listSchedules(params, signal),
        placeholderData: keepPreviousData,
      }
    }),
  })

  const failed = dayQueries.find((q) => q.isError)
  const loading = dayQueries.some((q) => q.isPending || q.isPlaceholderData)
  const schedulesByDay = Object.fromEntries(days.map((d, i) => [d, dayQueries[i].data?.data ?? []]))
  const isEmpty = !loading && Object.values(schedulesByDay).every((list) => list.length === 0)

  return (
    <div className="min-w-0 flex-1 space-y-3">
      {message && (
        <p role="status" className="rounded border border-green-200 bg-green-50 px-3 py-2 text-sm text-green-900">
          {message}
        </p>
      )}
      {failed ? (
        <LoadError
          error={failed.error}
          onRetry={() => dayQueries.filter((q) => q.isError).forEach((q) => void q.refetch())}
        />
      ) : (
        <>
          <p role="status" className="text-sm text-slate-700">
            {loading ? 'Memuat jadwal…' : isEmpty ? 'Tidak ada jadwal pada minggu ini.' : ''}
          </p>
          <WeekGrid days={days} schedulesByDay={schedulesByDay} showRoom={!kodeRuang} onSelect={setSelected} />
        </>
      )}
      {selected && (
        <ScheduleDialog
          jadwal={selected}
          defenseType={defenseType}
          rooms={rooms}
          onClose={() => setSelected(null)}
          onDone={(text) => {
            setSelected(null)
            setMessage(text)
          }}
        />
      )}
    </div>
  )
}

/** /jadwal: weekly calendar Monday–Friday 07:00–20:00 (M6-08) with move/cancel (M6-06) and CSV export (M6-09). */
export function Calendar() {
  const [searchParams, setSearchParams] = useSearchParams()
  const jenis = parseJenis(searchParams.get('jenis'))
  const kodeRuang = searchParams.get('ruang') ?? ''
  const mingguParam = searchParams.get('minggu')

  const defenseTypes = useQuery({
    queryKey: queryKeys.defenseTypes,
    queryFn: ({ signal }) => listDefenseTypes(signal),
  })
  const rooms = useQuery({
    queryKey: queryKeys.activeRooms,
    queryFn: ({ signal }) => listRooms({ aktif: true }, signal),
  })

  const defenseType = defenseTypes.data?.data.find((t) => t.kode === jenis)
  const monday = isIsoDate(mingguParam) ? mondayOf(mingguParam) : defaultMonday(defenseType)

  const update = (next: { jenis?: KodeJenis; ruang?: string; minggu?: string }) => {
    const params = new URLSearchParams(searchParams)
    if (next.jenis) {
      params.set('jenis', next.jenis)
      params.delete('minggu')
    }
    if (next.ruang !== undefined) {
      if (next.ruang) params.set('ruang', next.ruang)
      else params.delete('ruang')
    }
    if (next.minggu) params.set('minggu', next.minggu)
    setSearchParams(params)
  }

  const failed = [defenseTypes, rooms].find((q) => q.isError)

  return (
    <section aria-labelledby="calendar-title">
      <h1 id="calendar-title" className="text-2xl font-semibold">
        Kalender
      </h1>

      {failed ? (
        <div className="mt-4">
          <LoadError
            error={failed.error}
            onRetry={() => [defenseTypes, rooms].filter((q) => q.isError).forEach((q) => void q.refetch())}
          />
        </div>
      ) : !defenseTypes.data || !rooms.data ? (
        <p role="status" className="mt-4 text-slate-700">
          Memuat…
        </p>
      ) : (
        <>
          <div className="mt-4 flex flex-wrap items-end gap-4 rounded-lg border border-slate-200 bg-white p-3">
            <div className="flex flex-col gap-1">
              <label htmlFor="calendar-jenis" className="text-sm font-medium text-slate-800">
                Jenis
              </label>
              <select
                id="calendar-jenis"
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
            <div className="flex flex-col gap-1">
              <label htmlFor="calendar-ruang" className="text-sm font-medium text-slate-800">
                Ruang
              </label>
              <select
                id="calendar-ruang"
                value={kodeRuang}
                onChange={(e) => update({ ruang: e.target.value })}
                className={selectClass}
              >
                <option value="">Semua</option>
                {rooms.data.data.map((r) => (
                  <option key={r.kode} value={r.kode}>
                    {r.kode} – {r.nama}
                  </option>
                ))}
                {kodeRuang && !rooms.data.data.some((r) => r.kode === kodeRuang) && (
                  <option value={kodeRuang}>{kodeRuang}</option>
                )}
              </select>
            </div>
            <nav aria-label="Minggu" className="flex items-center gap-2">
              <button
                type="button"
                aria-label="Minggu sebelumnya"
                onClick={() => update({ minggu: addDays(monday, -7) })}
                className={navButton}
              >
                ‹
              </button>
              <span className="min-w-36 text-center text-sm font-medium" aria-live="polite">
                {formatWeekRange(monday)}
              </span>
              <button
                type="button"
                aria-label="Minggu berikutnya"
                onClick={() => update({ minggu: addDays(monday, 7) })}
                className={navButton}
              >
                ›
              </button>
            </nav>
            <div className="ml-auto">
              <ExportButton jenis={jenis} />
            </div>
          </div>

          <div className="mt-4 flex flex-col gap-4 lg:flex-row lg:items-start">
            <WeekView
              jenis={jenis}
              monday={monday}
              kodeRuang={kodeRuang}
              defenseType={defenseType}
              rooms={rooms.data.data}
            />
            <UnscheduledPanel jenis={jenis} />
          </div>
        </>
      )}
    </section>
  )
}