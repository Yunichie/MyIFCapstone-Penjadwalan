import type { ReactNode } from 'react'
import { useQuery, useQueryClient } from '@tanstack/react-query'
import { queryKeys } from '@/api/query-keys'
import { getMySchedules } from '@/api/schedules'
import type { BlokWaktu, KetersediaanGanti, KodeJenis } from '@/api/types'
import { AvailabilityGrid, AvailabilityLegend } from '@/components/AvailabilityGrid'
import { LoadError } from '@/components/LoadError'
import { WeekNav } from '@/components/WeekNav'
import { useAvailabilityDraft } from '@/hooks/useAvailabilityDraft'
import { useDefenseTypes } from '@/hooks/useDefenseTypes'
import { useWeekParams } from '@/hooks/useWeekParams'
import { schedulesOutside, slotKey, slotsOf, slotsToBlocks } from '@/lib/availability'
import { formatDate, formatDateOnly, formatTime, HALF_HOURS, mondayOf, wibDate } from '@/lib/datetime'
import { JENIS_LABELS, JENIS_OPTIONS, parseJenis } from '@/lib/defense'
import { errorMessage } from '@/lib/error-message'
import { linkClass, primaryButton, secondaryButton, selectClass } from '@/lib/styles'

export interface AvailabilityEditorProps {
  id: string
  title: string
  queryKey: (jenis: KodeJenis) => readonly unknown[]
  load: (jenis: KodeJenis, signal: AbortSignal) => Promise<{ blok: BlokWaktu[] }>
  save: (jenis: KodeJenis, body: KetersediaanGanti) => Promise<{ blok: BlokWaktu[] }>
  savedMessage: string
  /** Warning when there are no blocks; the meaning differs for lecturers and groups. */
  emptyNotice: (jenis: KodeJenis, isDraft: boolean) => string
  /** What to do when a scheduled defense still needs unmarked hours. */
  conflictHint: string
  top?: ReactNode
  aside?: ReactNode
}

/** Weekly grid editor for the logged-in user's own availability per defense type (M6-03, M6-13). */
export function AvailabilityEditor(props: AvailabilityEditorProps) {
  const { id, title, queryKey, load, save, savedMessage, emptyNotice, conflictHint, top, aside } = props
  const queryClient = useQueryClient()
  const defenseTypes = useDefenseTypes()
  const { jenis, defenseType, monday, days, setJenis, setWeek } = useWeekParams(defenseTypes.data?.data)
  const inWindow = (day: string) =>
    !!defenseType && day >= defenseType.jendela_mulai && day <= defenseType.jendela_selesai

  const query = useQuery({ queryKey: queryKey(jenis), queryFn: ({ signal }) => load(jenis, signal) })
  const draft = useAvailabilityDraft({
    saved: query.data?.blok,
    // Slots outside the window cannot be saved (the server rejects them), so they are dropped.
    save: (slots) => save(jenis, { blok: slotsToBlocks(new Set([...slots].filter((key) => inWindow(key.slice(0, 10))))) }),
    onSaved: (data) => queryClient.setQueryData(queryKey(jenis), data),
    savedMessage,
    onInUse: () => void queryClient.invalidateQueries({ queryKey: queryKeys.mySchedules }),
  })
  const mySchedules = useQuery({
    queryKey: queryKeys.mySchedules,
    queryFn: ({ signal }) => getMySchedules({}, signal),
    enabled: draft.inUse !== null,
  })

  const { selected, inUse } = draft
  const closedDays = new Set(days.filter((d) => !inWindow(d)))
  const conflicts =
    inUse !== null ? schedulesOutside((mySchedules.data?.data ?? []).filter((j) => j.jenis === jenis), selected) : []
  const conflictSlots = new Set(conflicts.flatMap(slotsOf))

  const weekSlots = days.filter(inWindow).flatMap((day) => HALF_HOURS.map((time) => slotKey(day, time)))
  const weekFull = weekSlots.every((key) => selected.has(key))

  const changeJenis = (next: KodeJenis) => {
    draft.resetStatus()
    setJenis(next)
  }

  const failed = [query, defenseTypes].find((q) => q.isError)

  return (
    <section aria-labelledby={`${id}-title`} className="space-y-4">
      <h1 id={`${id}-title`} className="text-2xl font-semibold">
        {title}
      </h1>
      {top}

      <div className="flex flex-wrap items-end gap-4 rounded-lg border border-slate-200 bg-white p-3">
        <div className="flex flex-col gap-1">
          <label htmlFor={`${id}-jenis`} className="text-sm font-medium text-slate-800">
            Jenis
          </label>
          <select
            id={`${id}-jenis`}
            value={jenis}
            disabled={!!draft.draft || draft.saving}
            aria-describedby={draft.draft ? `${id}-jenis-hint` : undefined}
            onChange={(e) => changeJenis(parseJenis(e.target.value))}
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
        {weekSlots.length > 0 && (
          <button type="button" onClick={() => draft.toggleAll(weekSlots)} disabled={draft.saving || !query.data} className={secondaryButton}>
            {weekFull ? 'Kosongkan minggu ini' : 'Pilih semua minggu ini'}
          </button>
        )}
        <div className="ml-auto">
          <AvailabilityLegend showClosed={closedDays.size > 0} showConflicts={conflictSlots.size > 0} />
        </div>
        {draft.draft && (
          <p id={`${id}-jenis-hint`} className="w-full text-xs text-slate-600">
            Simpan atau batalkan perubahan dulu untuk mengganti jenis sidang.
          </p>
        )}
      </div>

      <div className="flex flex-col gap-4 lg:flex-row lg:items-start">
        <div className="min-w-0 flex-1 space-y-3">
          {failed ? (
            <LoadError
              error={failed.error}
              onRetry={() => [query, defenseTypes].filter((q) => q.isError).forEach((q) => void q.refetch())}
            />
          ) : !query.data || !defenseTypes.data ? (
            <p role="status" className="text-slate-700">
              Memuat…
            </p>
          ) : (
            <>
              {defenseType && (
                <p className="text-sm text-slate-700">
                  Jendela sidang {JENIS_LABELS[jenis].toLowerCase()}: {formatDateOnly(defenseType.jendela_mulai)} –{' '}
                  {formatDateOnly(defenseType.jendela_selesai)}
                </p>
              )}
              {draft.message && (
                <p role="status" className="rounded border border-green-200 bg-green-50 px-3 py-2 text-sm text-green-900">
                  {draft.message}
                </p>
              )}
              {inUse !== null && (
                <div role="alert" className="space-y-2 rounded border border-red-200 bg-red-50 px-3 py-2 text-sm text-red-900">
                  <p className="font-semibold">Ketersediaan belum disimpan</p>
                  {mySchedules.isPending ? (
                    <p>{inUse}. Memeriksa jadwal…</p>
                  ) : mySchedules.isSuccess && conflicts.length === 0 ? (
                    <p>Semua jam yang dipakai jadwal sudah ditandai tersedia. Tekan Simpan untuk menyimpan.</p>
                  ) : mySchedules.isError ? (
                    <p>{inUse}. {conflictHint}</p>
                  ) : (
                    <>
                      <p>
                        Jadwal sidang berikut memakai jam yang tidak ditandai tersedia. Tandai lagi jam yang berwarna
                        merah di grid. {conflictHint}
                      </p>
                      <ul className="space-y-1">
                        {conflicts.map((j) => (
                          <li key={j.id}>
                            <button
                              type="button"
                              onClick={() => setWeek(mondayOf(wibDate(j.mulai)))}
                              className={`${linkClass} text-left`}
                            >
                              {formatDate(j.mulai)}, {formatTime(j.mulai)}–{formatTime(j.selesai)} WIB
                            </button>{' '}
                            <span className="text-slate-800">
                              · {j.kode_kelompok}, ruang {j.kode_ruang}
                            </span>
                          </li>
                        ))}
                      </ul>
                    </>
                  )}
                </div>
              )}
              {draft.saveError && (
                <p role="alert" className="rounded border border-red-200 bg-red-50 px-3 py-2 text-sm text-red-900">
                  {errorMessage(draft.saveError)}
                </p>
              )}
              {selected.size === 0 && (
                <p className="rounded border border-amber-200 bg-amber-50 px-3 py-2 text-sm text-amber-900">
                  {emptyNotice(jenis, !!draft.draft)}
                </p>
              )}
              {weekSlots.length === 0 ? (
                <p className="text-sm text-slate-700">
                  Minggu ini di luar jendela sidang {JENIS_LABELS[jenis].toLowerCase()}.
                </p>
              ) : (
                <p className="text-sm text-slate-700">
                  Klik sel untuk menandai atau menghapus jam tersedia. Perubahan di minggu lain ikut tersimpan.
                </p>
              )}
              <AvailabilityGrid
                days={days}
                selected={selected}
                conflicts={conflictSlots}
                closedDays={closedDays}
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
            </>
          )}
        </div>
        {aside}
      </div>
    </section>
  )
}