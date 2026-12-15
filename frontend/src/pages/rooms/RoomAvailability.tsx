import { useState } from 'react'
import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query'
import { Link, useParams, useSearchParams } from 'react-router'
import { getRoomAvailability, replaceRoomAvailability } from '@/api/availability'
import { isApiError } from '@/api/errors'
import { queryKeys } from '@/api/query-keys'
import { listSchedules } from '@/api/schedules'
import type { Jadwal } from '@/api/types'
import { AvailabilityGrid, AvailabilityLegend } from '@/components/AvailabilityGrid'
import { BackLink } from '@/components/BackLink'
import { LoadError } from '@/components/LoadError'
import { WeekNav } from '@/components/WeekNav'
import { blocksToSlots, slotKey, slotsToBlocks } from '@/lib/availability'
import { addDays, formatDate, formatTime, HALF_HOURS, isIsoDate, mondayOf, todayWib, wibDate } from '@/lib/datetime'
import { JENIS_LABELS } from '@/lib/defense'

const primaryButton =
  'rounded bg-brand-navy px-4 py-2 text-sm font-medium text-white hover:bg-brand-navy-dark focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-brand-blue disabled:cursor-not-allowed disabled:bg-slate-400'
const secondaryButton =
  'rounded border border-slate-300 bg-white px-4 py-2 text-sm font-medium hover:bg-slate-100 focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-brand-blue disabled:cursor-not-allowed disabled:opacity-50'
const linkClass = 'font-medium text-brand-blue underline hover:text-brand-navy'

function slotsOf(jadwal: Jadwal): string[] {
  return [...blocksToSlots([{ mulai: jadwal.mulai, selesai: jadwal.selesai }])]
}

interface UsageNoticeProps {
  kode: string
  status: 'pending' | 'error' | 'success'
  conflicts: Jadwal[]
  serverMessage: string
  onShowWeek: (monday: string) => void
}

/** Shown after 409 KETERSEDIAAN_DIPAKAI: which scheduled defenses still need hours that are not marked. */
function UsageNotice({ kode, status, conflicts, serverMessage, onShowWeek }: UsageNoticeProps) {
  if (status === 'pending') {
    return (
      <p role="status" className="rounded border border-slate-200 bg-white px-3 py-2 text-sm text-slate-700">
        Memeriksa jadwal di ruang {kode}…
      </p>
    )
  }
  if (status === 'success' && conflicts.length === 0) {
    return (
      <p role="status" className="rounded border border-green-200 bg-green-50 px-3 py-2 text-sm text-green-900">
        Semua jam yang dipakai jadwal sudah ditandai tersedia. Tekan Simpan untuk menyimpan.
      </p>
    )
  }
  return (
    <div role="alert" className="space-y-2 rounded border border-red-200 bg-red-50 px-3 py-2 text-sm text-red-900">
      <p className="font-semibold">Ketersediaan belum disimpan</p>
      {status === 'error' ? (
        <p>{serverMessage}. Pastikan jam yang dipakai jadwal sidang di ruang ini tetap ditandai tersedia.</p>
      ) : (
        <>
          <p>
            Jadwal sidang berikut memakai ruang {kode} pada jam yang tidak ditandai tersedia. Tandai lagi jam yang
            berwarna merah di grid, atau pindahkan jadwalnya lebih dulu lewat{' '}
            <Link to={`/jadwal?ruang=${encodeURIComponent(kode)}`} className={linkClass}>
              Kalender
            </Link>
            .
          </p>
          <ul className="space-y-1">
            {conflicts.map((j) => (
              <li key={j.id}>
                <button
                  type="button"
                  onClick={() => onShowWeek(mondayOf(wibDate(j.mulai)))}
                  className={`${linkClass} text-left`}
                >
                  {formatDate(j.mulai)}, {formatTime(j.mulai)}–{formatTime(j.selesai)} WIB
                </button>{' '}
                <span className="text-slate-800">
                  · {j.kode_kelompok}, sidang {JENIS_LABELS[j.jenis].toLowerCase()}
                </span>
              </li>
            ))}
          </ul>
        </>
      )}
    </div>
  )
}

/** /ruang/:kode/ketersediaan: weekly grid of room availability blocks (M6-12). */
export function RoomAvailability() {
  const kode = useParams().kode ?? ''
  const [searchParams, setSearchParams] = useSearchParams()
  const mingguParam = searchParams.get('minggu')
  const monday = isIsoDate(mingguParam) ? mondayOf(mingguParam) : mondayOf(todayWib())
  const days = [0, 1, 2, 3, 4].map((i) => addDays(monday, i))

  const queryClient = useQueryClient()
  const [draft, setDraft] = useState<Set<string> | null>(null)
  const [message, setMessage] = useState<string | null>(null)
  const [inUse, setInUse] = useState<string | null>(null)

  const query = useQuery({
    queryKey: queryKeys.roomAvailability(kode),
    queryFn: ({ signal }) => getRoomAvailability(kode, signal),
  })
  const scheduleParams = { kode_ruang: kode, status: 'terjadwal' as const, per_halaman: 100 }
  const roomSchedules = useQuery({
    queryKey: queryKeys.scheduleList(scheduleParams),
    queryFn: ({ signal }) => listSchedules(scheduleParams, signal),
    enabled: inUse !== null,
  })
  const mutation = useMutation({
    mutationFn: (slots: Set<string>) => replaceRoomAvailability(kode, { blok: slotsToBlocks(slots) }),
    onSuccess: (data) => {
      queryClient.setQueryData(queryKeys.roomAvailability(kode), data)
      void queryClient.invalidateQueries({ queryKey: queryKeys.schedules })
      setDraft(null)
      setInUse(null)
      setMessage(`Ketersediaan ruang ${kode} disimpan.`)
    },
    onError: (error) => {
      if (isApiError(error) && error.kode === 'KETERSEDIAAN_DIPAKAI') {
        setInUse(error.pesan)
        void queryClient.invalidateQueries({ queryKey: queryKeys.scheduleList(scheduleParams) })
      }
    },
  })

  const saved = query.data ? blocksToSlots(query.data.blok) : new Set<string>()
  const selected = draft ?? saved
  const conflicts =
    inUse !== null ? (roomSchedules.data?.data ?? []).filter((j) => slotsOf(j).some((s) => !selected.has(s))) : []
  const conflictSlots = new Set(conflicts.flatMap(slotsOf))

  const toggle = (key: string) => {
    const next = new Set(selected)
    if (next.has(key)) next.delete(key)
    else next.add(key)
    setDraft(next)
    setMessage(null)
    mutation.reset()
  }

  const weekSlots = days.flatMap((day) => HALF_HOURS.map((time) => slotKey(day, time)))
  const weekFull = weekSlots.every((key) => selected.has(key))

  const toggleWeek = () => {
    const next = new Set(selected)
    for (const key of weekSlots) {
      if (weekFull) next.delete(key)
      else next.add(key)
    }
    setDraft(next)
    setMessage(null)
    mutation.reset()
  }

  const changeWeek = (next: string) => {
    const params = new URLSearchParams(searchParams)
    params.set('minggu', next)
    setSearchParams(params)
  }

  const otherError = mutation.isError && inUse === null
  const backLabel = 'Kembali ke daftar ruang'

  return (
    <section aria-labelledby="room-availability-title">
      <div className="flex items-center gap-2">
        <BackLink to="/ruang" label={backLabel} />
        <h1 id="room-availability-title" className="text-2xl font-semibold">
          Ketersediaan ruang {kode}
        </h1>
      </div>

      <div className="mt-4">
        {query.isPending ? (
          <p role="status" className="text-slate-700">
            Memuat…
          </p>
        ) : query.isError ? (
          <LoadError error={query.error} onRetry={() => void query.refetch()} />
        ) : (
          <div className="space-y-3">
            {message && (
              <p role="status" className="rounded border border-green-200 bg-green-50 px-3 py-2 text-sm text-green-900">
                {message}
              </p>
            )}
            {inUse !== null && (
              <UsageNotice
                kode={kode}
                status={roomSchedules.status}
                conflicts={conflicts}
                serverMessage={inUse}
                onShowWeek={changeWeek}
              />
            )}
            {otherError && (
              <p role="alert" className="rounded border border-red-200 bg-red-50 px-3 py-2 text-sm text-red-900">
                {isApiError(mutation.error) && mutation.error.status !== 0 && mutation.error.status < 500
                  ? mutation.error.pesan
                  : 'Tidak dapat terhubung ke server. Periksa koneksi lalu coba lagi.'}
              </p>
            )}
            {selected.size === 0 && (
              <p className="rounded border border-amber-200 bg-amber-50 px-3 py-2 text-sm text-amber-900">
                {draft
                  ? 'Bila disimpan tanpa blok, ruang dianggap tersedia di seluruh jam kerja.'
                  : 'Ruang ini belum punya blok ketersediaan, jadi dianggap tersedia di seluruh jam kerja.'}
              </p>
            )}

            <div className="flex flex-wrap items-center justify-between gap-3 rounded-lg border border-slate-200 bg-white p-3">
              <div className="flex flex-wrap items-center gap-3">
                <WeekNav monday={monday} onChange={changeWeek} />
                <button type="button" onClick={toggleWeek} disabled={mutation.isPending} className={secondaryButton}>
                  {weekFull ? 'Kosongkan minggu ini' : 'Pilih semua minggu ini'}
                </button>
              </div>
              <AvailabilityLegend showConflicts={conflictSlots.size > 0} />
            </div>
            <p className="text-sm text-slate-700">
              Klik sel untuk menandai atau menghapus jam tersedia. Perubahan di minggu lain ikut tersimpan.
            </p>
            <AvailabilityGrid
              days={days}
              selected={selected}
              conflicts={conflictSlots}
              onToggle={toggle}
              disabled={mutation.isPending}
            />

            <div className="flex flex-wrap items-center justify-end gap-2">
              {draft && <p className="mr-auto text-sm text-slate-700">Ada perubahan yang belum disimpan.</p>}
              <button
                type="button"
                disabled={!draft || mutation.isPending}
                onClick={() => {
                  setDraft(null)
                  setInUse(null)
                  mutation.reset()
                }}
                className={secondaryButton}
              >
                Batalkan perubahan
              </button>
              <button
                type="button"
                disabled={!draft || mutation.isPending}
                onClick={() => draft && mutation.mutate(draft)}
                className={primaryButton}
              >
                {mutation.isPending ? 'Menyimpan…' : 'Simpan'}
              </button>
            </div>
          </div>
        )}
      </div>
    </section>
  )
}