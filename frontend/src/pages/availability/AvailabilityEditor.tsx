import { useState, type ReactNode } from 'react'
import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query'
import { useSearchParams } from 'react-router'
import { listDefenseTypes } from '@/api/defense-types'
import { isApiError } from '@/api/errors'
import { queryKeys } from '@/api/query-keys'
import { getMySchedules } from '@/api/schedules'
import type { BlokWaktu, Jadwal, KetersediaanGanti, KodeJenis } from '@/api/types'
import { AvailabilityGrid, AvailabilityLegend } from '@/components/AvailabilityGrid'
import { LoadError } from '@/components/LoadError'
import { WeekNav } from '@/components/WeekNav'
import { blocksToSlots, slotKey, slotsToBlocks } from '@/lib/availability'
import { addDays, formatDate, formatDateOnly, formatTime, HALF_HOURS, isIsoDate, mondayOf, todayWib, wibDate } from '@/lib/datetime'
import { JENIS_LABELS, JENIS_OPTIONS, parseJenis } from '@/lib/defense'

const primaryButton =
  'rounded bg-brand-navy px-4 py-2 text-sm font-medium text-white hover:bg-brand-navy-dark focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-brand-blue disabled:cursor-not-allowed disabled:bg-slate-400'
const secondaryButton =
  'rounded border border-slate-300 bg-white px-4 py-2 text-sm font-medium hover:bg-slate-100 focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-brand-blue disabled:cursor-not-allowed disabled:opacity-50'
const selectClass =
  'rounded border border-slate-400 bg-white px-3 py-2 text-sm focus-visible:outline-2 focus-visible:outline-offset-1 focus-visible:outline-brand-blue disabled:cursor-not-allowed disabled:bg-slate-100'
const linkClass = 'font-medium text-brand-blue underline hover:text-brand-navy'

function slotsOf(jadwal: Jadwal): string[] {
  return [...blocksToSlots([{ mulai: jadwal.mulai, selesai: jadwal.selesai }])]
}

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
  const [searchParams, setSearchParams] = useSearchParams()
  const jenis = parseJenis(searchParams.get('jenis'))
  const mingguParam = searchParams.get('minggu')

  const queryClient = useQueryClient()
  const [draft, setDraft] = useState<Set<string> | null>(null)
  const [message, setMessage] = useState<string | null>(null)
  const [inUse, setInUse] = useState<string | null>(null)

  const defenseTypes = useQuery({ queryKey: queryKeys.defenseTypes, queryFn: ({ signal }) => listDefenseTypes(signal) })
  const query = useQuery({ queryKey: queryKey(jenis), queryFn: ({ signal }) => load(jenis, signal) })
  const mySchedules = useQuery({
    queryKey: queryKeys.mySchedules,
    queryFn: ({ signal }) => getMySchedules({}, signal),
    enabled: inUse !== null,
  })

  const defenseType = defenseTypes.data?.data.find((t) => t.kode === jenis)
  const inWindow = (day: string) =>
    !!defenseType && day >= defenseType.jendela_mulai && day <= defenseType.jendela_selesai

  const mutation = useMutation({
    // Slots outside the window cannot be saved (the server rejects them), so they are dropped.
    mutationFn: (slots: Set<string>) =>
      save(jenis, { blok: slotsToBlocks(new Set([...slots].filter((key) => inWindow(key.slice(0, 10))))) }),
    onSuccess: (data) => {
      queryClient.setQueryData(queryKey(jenis), data)
      setDraft(null)
      setInUse(null)
      setMessage(savedMessage)
    },
    onError: (error) => {
      if (isApiError(error) && error.kode === 'KETERSEDIAAN_DIPAKAI') {
        setInUse(error.pesan)
        void queryClient.invalidateQueries({ queryKey: queryKeys.mySchedules })
      }
    },
  })

  const today = todayWib()
  const monday = isIsoDate(mingguParam)
    ? mondayOf(mingguParam)
    : defenseType && (today < defenseType.jendela_mulai || today > defenseType.jendela_selesai)
      ? mondayOf(defenseType.jendela_mulai)
      : mondayOf(today)
  const days = [0, 1, 2, 3, 4].map((i) => addDays(monday, i))
  const closedDays = new Set(days.filter((d) => !inWindow(d)))

  const saved = query.data ? blocksToSlots(query.data.blok) : new Set<string>()
  const selected = draft ?? saved
  const conflicts =
    inUse !== null
      ? (mySchedules.data?.data ?? []).filter((j) => j.jenis === jenis && slotsOf(j).some((s) => !selected.has(s)))
      : []
  const conflictSlots = new Set(conflicts.flatMap(slotsOf))

  const edit = (next: Set<string>) => {
    setDraft(next)
    setMessage(null)
    mutation.reset()
  }

  const toggle = (key: string) => {
    const next = new Set(selected)
    if (next.has(key)) next.delete(key)
    else next.add(key)
    edit(next)
  }

  const weekSlots = days.filter(inWindow).flatMap((day) => HALF_HOURS.map((time) => slotKey(day, time)))
  const weekFull = weekSlots.every((key) => selected.has(key))
  const toggleWeek = () => {
    const next = new Set(selected)
    for (const key of weekSlots) {
      if (weekFull) next.delete(key)
      else next.add(key)
    }
    edit(next)
  }

  const update = (next: { jenis?: KodeJenis; minggu?: string }) => {
    const params = new URLSearchParams(searchParams)
    if (next.jenis) {
      params.set('jenis', next.jenis)
      params.delete('minggu')
      setMessage(null)
      setInUse(null)
      mutation.reset()
    }
    if (next.minggu) params.set('minggu', next.minggu)
    setSearchParams(params)
  }

  const failed = [query, defenseTypes].find((q) => q.isError)
  const otherError = mutation.isError && inUse === null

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
            disabled={!!draft || mutation.isPending}
            aria-describedby={draft ? `${id}-jenis-hint` : undefined}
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
        {weekSlots.length > 0 && (
          <button type="button" onClick={toggleWeek} disabled={mutation.isPending || !query.data} className={secondaryButton}>
            {weekFull ? 'Kosongkan minggu ini' : 'Pilih semua minggu ini'}
          </button>
        )}
        <div className="ml-auto">
          <AvailabilityLegend showClosed={closedDays.size > 0} showConflicts={conflictSlots.size > 0} />
        </div>
        {draft && (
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
              {message && (
                <p role="status" className="rounded border border-green-200 bg-green-50 px-3 py-2 text-sm text-green-900">
                  {message}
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
                              onClick={() => update({ minggu: mondayOf(wibDate(j.mulai)) })}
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
              {otherError && (
                <p role="alert" className="rounded border border-red-200 bg-red-50 px-3 py-2 text-sm text-red-900">
                  {isApiError(mutation.error) && mutation.error.status !== 0 && mutation.error.status < 500
                    ? mutation.error.pesan
                    : 'Tidak dapat terhubung ke server. Periksa koneksi lalu coba lagi.'}
                </p>
              )}
              {selected.size === 0 && (
                <p className="rounded border border-amber-200 bg-amber-50 px-3 py-2 text-sm text-amber-900">
                  {emptyNotice(jenis, !!draft)}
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
            </>
          )}
        </div>
        {aside}
      </div>
    </section>
  )
}