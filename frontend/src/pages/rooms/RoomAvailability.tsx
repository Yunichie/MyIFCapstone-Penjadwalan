import { useQuery, useQueryClient } from '@tanstack/react-query'
import { Link, useParams } from 'react-router'
import { getRoomAvailability, replaceRoomAvailability } from '@/api/availability'
import { queryKeys } from '@/api/query-keys'
import { listSchedules } from '@/api/schedules'
import type { Jadwal } from '@/api/types'
import { AvailabilityGrid, AvailabilityLegend } from '@/components/AvailabilityGrid'
import { BackLink } from '@/components/BackLink'
import { LoadError } from '@/components/LoadError'
import { WeekNav } from '@/components/WeekNav'
import { useAvailabilityDraft } from '@/hooks/useAvailabilityDraft'
import { useWeekParams } from '@/hooks/useWeekParams'
import { schedulesOutside, slotKey, slotsOf, slotsToBlocks } from '@/lib/availability'
import { formatDate, formatTime, HALF_HOURS, mondayOf, wibDate } from '@/lib/datetime'
import { JENIS_LABELS } from '@/lib/defense'
import { errorMessage } from '@/lib/error-message'
import { linkClass, primaryButton, secondaryButton } from '@/lib/styles'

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
  // Room availability has no defense type, so the default is the current week.
  const { monday, days, setWeek } = useWeekParams()
  const queryClient = useQueryClient()

  const query = useQuery({
    queryKey: queryKeys.roomAvailability(kode),
    queryFn: ({ signal }) => getRoomAvailability(kode, signal),
  })
  const scheduleParams = { kode_ruang: kode, status: 'terjadwal' as const, per_halaman: 100 }
  const draft = useAvailabilityDraft({
    saved: query.data?.blok,
    save: (slots) => replaceRoomAvailability(kode, { blok: slotsToBlocks(slots) }),
    onSaved: (data) => {
      queryClient.setQueryData(queryKeys.roomAvailability(kode), data)
      void queryClient.invalidateQueries({ queryKey: queryKeys.schedules })
    },
    savedMessage: `Ketersediaan ruang ${kode} disimpan.`,
    onInUse: () => void queryClient.invalidateQueries({ queryKey: queryKeys.scheduleList(scheduleParams) }),
  })
  const roomSchedules = useQuery({
    queryKey: queryKeys.scheduleList(scheduleParams),
    queryFn: ({ signal }) => listSchedules(scheduleParams, signal),
    enabled: draft.inUse !== null,
  })

  const { selected, inUse } = draft
  const conflicts = inUse !== null ? schedulesOutside(roomSchedules.data?.data ?? [], selected) : []
  const conflictSlots = new Set(conflicts.flatMap(slotsOf))
  const weekSlots = days.flatMap((day) => HALF_HOURS.map((time) => slotKey(day, time)))
  const weekFull = weekSlots.every((key) => selected.has(key))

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
            {draft.message && (
              <p role="status" className="rounded border border-green-200 bg-green-50 px-3 py-2 text-sm text-green-900">
                {draft.message}
              </p>
            )}
            {inUse !== null && (
              <UsageNotice
                kode={kode}
                status={roomSchedules.status}
                conflicts={conflicts}
                serverMessage={inUse}
                onShowWeek={setWeek}
              />
            )}
            {draft.saveError && (
              <p role="alert" className="rounded border border-red-200 bg-red-50 px-3 py-2 text-sm text-red-900">
                {errorMessage(draft.saveError)}
              </p>
            )}
            {selected.size === 0 && (
              <p className="rounded border border-amber-200 bg-amber-50 px-3 py-2 text-sm text-amber-900">
                {draft.draft
                  ? 'Bila disimpan tanpa blok, ruang dianggap tersedia di seluruh jam kerja.'
                  : 'Ruang ini belum punya blok ketersediaan, jadi dianggap tersedia di seluruh jam kerja.'}
              </p>
            )}

            <div className="flex flex-wrap items-center justify-between gap-3 rounded-lg border border-slate-200 bg-white p-3">
              <div className="flex flex-wrap items-center gap-3">
                <WeekNav monday={monday} onChange={setWeek} />
                <button type="button" onClick={() => draft.toggleAll(weekSlots)} disabled={draft.saving} className={secondaryButton}>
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
              onToggle={draft.toggle}
              disabled={draft.saving}
            />

            <div className="flex flex-wrap items-center justify-end gap-2">
              {draft.draft && <p className="mr-auto text-sm text-slate-700">Ada perubahan yang belum disimpan.</p>}
              <button
                type="button"
                disabled={!draft.draft || draft.saving}
                onClick={draft.discard}
                className={secondaryButton}
              >
                Batalkan perubahan
              </button>
              <button
                type="button"
                disabled={!draft.draft || draft.saving}
                onClick={draft.submit}
                className={primaryButton}
              >
                {draft.saving ? 'Menyimpan…' : 'Simpan'}
              </button>
            </div>
          </div>
        )}
      </div>
    </section>
  )
}