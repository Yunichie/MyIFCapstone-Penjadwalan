import { useMemo, useState, type ChangeEvent } from 'react'
import { useForm, useWatch } from 'react-hook-form'
import { zodResolver } from '@hookform/resolvers/zod'
import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query'
import { Link, useNavigate } from 'react-router'
import { isApiError, type ApiError } from '@/api/errors'
import { queryKeys } from '@/api/query-keys'
import { createSchedule, findFreeSlots } from '@/api/schedules'
import type { HalamanKelompok, JadwalBaru, JenisSidang, Kelompok, KodeJenis, Ruang } from '@/api/types'
import { CloseIcon } from '@/components/icons'
import { formatDateOnly, formatTime, toWibDateTime, workingDays } from '@/lib/datetime'
import { JENIS_LABELS, JENIS_OPTIONS } from '@/lib/defense'
import { applyServerErrors } from '@/lib/form-errors'
import type { ScheduledState } from '@/pages/groups/UnscheduledGroups'
import { ConflictNotice } from './ConflictNotice'
import {
  GROUP_OPTIONS_PARAMS,
  LECTURER_CODE,
  makeScheduleSchema,
  SCHEDULE_FIELDS,
  type ScheduleValues,
} from './schedule-schema'

interface ScheduleFormProps {
  jenis: KodeJenis
  initialGroup: string
  groups: Kelompok[]
  rooms: Ruang[]
  defenseType?: JenisSidang
  onJenisChange: (jenis: KodeJenis) => void
}

type Outcome = { kind: 'conflict'; error: ApiError; attempt: JadwalBaru } | { kind: 'unknown'; attempt: JadwalBaru }

const inputClass =
  'block w-full rounded border bg-white px-3 py-2 text-slate-900 focus-visible:outline-2 focus-visible:outline-offset-1 focus-visible:outline-brand-blue'
const primaryButton =
  'rounded bg-brand-navy px-4 py-2 font-medium text-white hover:bg-brand-navy-dark focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-brand-blue disabled:cursor-not-allowed disabled:bg-slate-400'
const secondaryButton =
  'rounded border border-slate-300 bg-white px-4 py-2 text-sm font-medium hover:bg-slate-100 focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-brand-blue disabled:cursor-not-allowed disabled:opacity-50'

function FieldError({ id, message }: { id: string; message?: string }) {
  if (!message) return null
  return (
    <p id={id} className="text-sm text-red-700">
      {message}
    </p>
  )
}

export function ScheduleForm({ jenis, initialGroup, groups, rooms, defenseType, onJenisChange }: ScheduleFormProps) {
  const queryClient = useQueryClient()
  const navigate = useNavigate()
  const schema = useMemo(() => makeScheduleSchema(defenseType), [defenseType])
  const startGroup = groups.find((g) => g.kode_kelompok === initialGroup)

  const {
    register,
    handleSubmit,
    setValue,
    setError,
    control,
    formState: { errors, isSubmitting },
  } = useForm<ScheduleValues>({
    resolver: zodResolver(schema),
    defaultValues: {
      kode_kelompok: startGroup?.kode_kelompok ?? '',
      tanggal: '',
      kode_ruang: '',
      mulai: '',
      panel: startGroup ? [startGroup.pembimbing] : [],
    },
  })
  const [kodeKelompok, tanggal, kodeRuang, mulai, panel] = useWatch({
    control,
    name: ['kode_kelompok', 'tanggal', 'kode_ruang', 'mulai', 'panel'],
  })

  const [lecturerInput, setLecturerInput] = useState('')
  const [lecturerError, setLecturerError] = useState<string | null>(null)
  const [outcome, setOutcome] = useState<Outcome | null>(null)
  const [formError, setFormError] = useState<string | null>(null)
  const [checkResult, setCheckResult] = useState<'saved' | 'not-saved' | 'failed' | null>(null)

  const group = groups.find((g) => g.kode_kelompok === kodeKelompok)
  const pembimbing = group?.pembimbing ?? outcome?.attempt.panel[0]

  // Free slots load as soon as group, date, and a complete panel are chosen (no search button).
  const panelReady = defenseType
    ? panel.length >= defenseType.panel_min && panel.length <= defenseType.panel_maks
    : panel.length > 0
  const search = kodeKelompok && tanggal && panelReady ? { kode_kelompok: kodeKelompok, jenis, tanggal, panel } : null
  const slots = useQuery({
    queryKey: queryKeys.freeSlots(search),
    queryFn: ({ signal }) => findFreeSlots(search!, signal),
    enabled: search !== null,
  })
  const currentSlots = search ? slots.data?.slot : undefined
  const dates = defenseType ? workingDays(defenseType.jendela_mulai, defenseType.jendela_selesai) : []
  const selectedSlot = currentSlots?.find((s) => s.kode_ruang === kodeRuang && formatTime(s.mulai) === mulai)
  // Option B: start times that still have a free room, then the free rooms at that time.
  const startOptions = (currentSlots ?? []).filter(
    (s, i, all) => all.findIndex((o) => o.mulai === s.mulai) === i,
  )
  const roomOptions = (currentSlots ?? []).filter((s) => formatTime(s.mulai) === mulai).map((s) => s.kode_ruang)

  const mutation = useMutation({ mutationFn: createSchedule })

  const clearSlotPick = () => {
    setValue('kode_ruang', '')
    setValue('mulai', '')
  }

  const setPanel = (next: string[]) => {
    setValue('panel', next, { shouldValidate: true })
    clearSlotPick()
  }

  const addLecturer = () => {
    const kode = lecturerInput.trim()
    if (!LECTURER_CODE.test(kode)) {
      setLecturerError('Kode dosen 2–10 huruf atau angka')
    } else if (panel.includes(kode)) {
      setLecturerError('Dosen sudah ada di panel')
    } else {
      setPanel([...panel, kode])
      setLecturerInput('')
      setLecturerError(null)
    }
  }

  const onSubmit = async (values: ScheduleValues) => {
    if (!selectedSlot) {
      setError('mulai', { type: 'manual', message: 'Pilih jam dan ruang dari hasil slot kosong' }, { shouldFocus: true })
      return
    }
    setOutcome(null)
    setFormError(null)
    setCheckResult(null)
    const body: JadwalBaru = {
      kode_kelompok: values.kode_kelompok,
      jenis,
      kode_ruang: values.kode_ruang,
      mulai: toWibDateTime(values.tanggal, values.mulai),
      panel: values.panel,
    }
    try {
      const jadwal = await mutation.mutateAsync(body)
      void queryClient.invalidateQueries({ queryKey: queryKeys.schedules })
      void queryClient.invalidateQueries({ queryKey: queryKeys.groups })
      const state: ScheduledState = { scheduled: jadwal }
      await navigate(`/kelompok/belum-terjadwal?jenis=${jenis}`, { state })
    } catch (error) {
      if (isApiError(error) && error.status === 409) {
        setOutcome({ kind: 'conflict', error, attempt: body })
        // The rejected slot is shown in the summary; the pick is cleared so a fresh one comes from the reloaded slots.
        clearSlotPick()
        // Inputs stay; free slots, the calendar, and the lists reload so the next pick is valid.
        void queryClient.invalidateQueries({ queryKey: queryKeys.schedules })
        void queryClient.invalidateQueries({ queryKey: queryKeys.groups })
        if (error.kode === 'KAPASITAS_RUANG_KURANG') {
          void queryClient.invalidateQueries({ queryKey: queryKeys.rooms })
        }
      } else if (isApiError(error) && (error.status === 0 || error.status >= 500)) {
        // The result is unknown: never resend automatically.
        setOutcome({ kind: 'unknown', attempt: body })
      } else {
        setFormError(applyServerErrors(error, setError, SCHEDULE_FIELDS))
      }
    }
  }

  const checkSchedule = async () => {
    if (outcome?.kind !== 'unknown') return
    const key = queryKeys.unscheduledGroups({ jenis, ...GROUP_OPTIONS_PARAMS })
    void queryClient.invalidateQueries({ queryKey: queryKeys.schedules })
    try {
      await queryClient.refetchQueries({ queryKey: key }, { throwOnError: true })
      const list = queryClient.getQueryData<HalamanKelompok>(key)
      const stillUnscheduled = list?.data.some((g) => g.kode_kelompok === outcome.attempt.kode_kelompok)
      setCheckResult(stillUnscheduled ? 'not-saved' : 'saved')
    } catch {
      setCheckResult('failed')
    }
  }

  const slotSearchConflict = isApiError(slots.error) && slots.error.status === 409 ? slots.error : null
  const canAddLecturer = !defenseType || panel.length < defenseType.panel_maks

  return (
    <form noValidate onSubmit={handleSubmit(onSubmit)} className="space-y-5 rounded-lg border border-slate-200 bg-white p-4 sm:p-6">
      {outcome?.kind === 'conflict' && (
        <ConflictNotice
          error={outcome.error}
          attempt={outcome.attempt}
          jenis={jenis}
          kodeKelompok={outcome.attempt.kode_kelompok}
          tanggal={tanggal}
          pembimbing={pembimbing}
        />
      )}

      {outcome?.kind === 'unknown' && (
        <div role="alert" className="space-y-3 rounded-lg border border-amber-200 bg-amber-50 p-4 text-sm text-amber-900">
          <p className="font-semibold">
            <span aria-hidden="true">⚠ </span>Tidak dapat memastikan apakah jadwal tersimpan.
          </p>
          <p>Periksa koneksi Anda, lalu cek jadwal sebelum menekan Jadwalkan lagi.</p>
          <button type="button" onClick={() => void checkSchedule()} className={secondaryButton}>
            Cek jadwal
          </button>
          {checkResult === 'saved' && (
            <p role="status">
              Jadwal {outcome.attempt.kode_kelompok} sudah tersimpan.{' '}
              <Link to={`/kelompok/belum-terjadwal?jenis=${jenis}`} className="font-medium text-brand-blue underline">
                Kembali ke daftar belum terjadwal
              </Link>
            </p>
          )}
          {checkResult === 'not-saved' && <p role="status">Jadwal belum tersimpan. Anda bisa menekan Jadwalkan lagi.</p>}
          {checkResult === 'failed' && <p role="status">Masih tidak dapat terhubung ke server. Coba lagi nanti.</p>}
        </div>
      )}

      {formError && (
        <p role="alert" className="rounded border border-red-200 bg-red-50 px-3 py-2 text-sm text-red-800">
          {formError}
        </p>
      )}

      <div className="space-y-1">
        <label htmlFor="kode_kelompok" className="block text-sm font-medium text-slate-800">
          Kelompok
        </label>
        <select
          id="kode_kelompok"
          aria-invalid={errors.kode_kelompok ? true : undefined}
          aria-describedby={errors.kode_kelompok ? 'kode_kelompok-error' : undefined}
          className={`${inputClass} ${errors.kode_kelompok ? 'border-red-600' : 'border-slate-400'}`}
          {...register('kode_kelompok', {
            onChange: (e: ChangeEvent<HTMLSelectElement>) => {
              const next = groups.find((g) => g.kode_kelompok === e.target.value)
              setValue('panel', next ? [next.pembimbing] : [])
              clearSlotPick()
            },
          })}
        >
          <option value="">Pilih kelompok</option>
          {groups.map((g) => (
            <option key={g.kode_kelompok} value={g.kode_kelompok}>
              {g.kode_kelompok} – {g.nama}
            </option>
          ))}
          {kodeKelompok && !group && <option value={kodeKelompok}>{kodeKelompok}</option>}
        </select>
        <FieldError id="kode_kelompok-error" message={errors.kode_kelompok?.message} />
        {initialGroup && !startGroup && (
          <p className="text-sm text-slate-700">
            {initialGroup} tidak ada di daftar belum terjadwal sidang {JENIS_LABELS[jenis].toLowerCase()}.
          </p>
        )}
      </div>

      <div className="grid gap-4 sm:grid-cols-2">
        <div className="space-y-1">
          <label htmlFor="jenis" className="block text-sm font-medium text-slate-800">
            Jenis
          </label>
          <select
            id="jenis"
            value={jenis}
            onChange={(e) => onJenisChange(e.target.value as KodeJenis)}
            className={`${inputClass} border-slate-400`}
          >
            {JENIS_OPTIONS.map((j) => (
              <option key={j} value={j}>
                {JENIS_LABELS[j]}
              </option>
            ))}
          </select>
        </div>
        <div className="space-y-1">
          <label htmlFor="tanggal" className="block text-sm font-medium text-slate-800">
            Tanggal
          </label>
          <select
            id="tanggal"
            aria-invalid={errors.tanggal ? true : undefined}
            aria-describedby="tanggal-hint tanggal-error"
            className={`${inputClass} ${errors.tanggal ? 'border-red-600' : 'border-slate-400'}`}
            {...register('tanggal', { onChange: clearSlotPick })}
          >
            <option value="">Pilih tanggal</option>
            {dates.map((d) => (
              <option key={d} value={d}>
                {formatDateOnly(d)}
              </option>
            ))}
          </select>
          {!defenseType && (
            <p id="tanggal-hint" className="text-xs text-slate-600">
              Jendela tanggal sidang {JENIS_LABELS[jenis].toLowerCase()} belum diatur.
            </p>
          )}
          <FieldError id="tanggal-error" message={errors.tanggal?.message} />
        </div>
      </div>

      <fieldset className="space-y-2" aria-describedby="panel-hint panel-error">
        <legend className="text-sm font-medium text-slate-800">Panel</legend>
        <ul className="flex flex-wrap gap-2">
          {panel.map((kode) => (
            <li key={kode} className="flex items-center gap-1 rounded border border-slate-300 bg-brand-sky-light px-2 py-1 text-sm text-brand-navy">
              {kode === pembimbing ? `${kode} (pembimbing)` : kode}
              {kode !== pembimbing && (
                <button
                  type="button"
                  aria-label={`Hapus ${kode}`}
                  onClick={() => setPanel(panel.filter((d) => d !== kode))}
                  className="rounded p-0.5 hover:bg-white focus-visible:outline-2 focus-visible:outline-brand-blue"
                >
                  <CloseIcon />
                </button>
              )}
            </li>
          ))}
        </ul>
        {canAddLecturer && (
          <div className="flex flex-wrap items-start gap-2">
            <div>
              <label htmlFor="add-lecturer" className="sr-only">
                Kode dosen penguji
              </label>
              <input
                id="add-lecturer"
                value={lecturerInput}
                placeholder="Kode dosen, mis. D04"
                aria-invalid={lecturerError ? true : undefined}
                aria-describedby={lecturerError ? 'add-lecturer-error' : undefined}
                onChange={(e) => setLecturerInput(e.target.value)}
                onKeyDown={(e) => {
                  if (e.key === 'Enter') {
                    e.preventDefault()
                    addLecturer()
                  }
                }}
                className={`${inputClass} w-48 ${lecturerError ? 'border-red-600' : 'border-slate-400'}`}
              />
              <FieldError id="add-lecturer-error" message={lecturerError ?? undefined} />
            </div>
            <button type="button" onClick={addLecturer} className={secondaryButton}>
              + Tambah dosen
            </button>
          </div>
        )}
        {defenseType && (
          <p id="panel-hint" className="text-xs text-slate-600">
            {defenseType.panel_min}–{defenseType.panel_maks} dosen, termasuk pembimbing.
          </p>
        )}
        <FieldError id="panel-error" message={errors.panel?.message ?? errors.panel?.root?.message} />
      </fieldset>

      <div className="space-y-2" aria-live="polite">
        {search && slots.isFetching && !slots.data && <p className="text-sm text-slate-700">Mencari slot kosong…</p>}
        {search && slotSearchConflict && (
          <ConflictNotice error={slotSearchConflict} jenis={jenis} kodeKelompok={search.kode_kelompok} tanggal={tanggal} />
        )}
        {search && slots.isError && !slotSearchConflict && (
          <div role="alert" className="flex flex-wrap items-center gap-3 rounded border border-red-200 bg-red-50 px-3 py-2 text-sm text-red-800">
            <span>
              {isApiError(slots.error) && slots.error.status !== 0 ? slots.error.pesan : 'Tidak dapat terhubung ke server'}
            </span>
            <button type="button" onClick={() => void slots.refetch()} className={secondaryButton}>
              Coba lagi
            </button>
          </div>
        )}
        {currentSlots && (
          <p className="text-sm text-slate-700">
            {currentSlots.length === 0
              ? 'Tidak ada slot kosong. Coba tanggal atau panel lain.'
              : `${startOptions.length} jam mulai tersedia pada ${formatDateOnly(tanggal)}.`}
          </p>
        )}
      </div>

      <div className="grid gap-4 sm:grid-cols-2">
        <div className="space-y-1">
          <label htmlFor="mulai" className="block text-sm font-medium text-slate-800">
            Jam mulai
          </label>
          <select
            id="mulai"
            disabled={startOptions.length === 0}
            aria-invalid={errors.mulai ? true : undefined}
            aria-describedby={errors.mulai ? 'mulai-error' : undefined}
            className={`${inputClass} ${errors.mulai ? 'border-red-600' : 'border-slate-400'} disabled:bg-slate-100`}
            {...register('mulai', {
              onChange: (e: ChangeEvent<HTMLSelectElement>) => {
                const stillFree = currentSlots?.some(
                  (s) => formatTime(s.mulai) === e.target.value && s.kode_ruang === kodeRuang,
                )
                if (!stillFree) setValue('kode_ruang', '')
              },
            })}
          >
            <option value="">{search ? 'Pilih jam' : 'Lengkapi tanggal dan panel'}</option>
            {startOptions.map((s) => (
              <option key={s.mulai} value={formatTime(s.mulai)}>
                {formatTime(s.mulai)}–{formatTime(s.selesai)}
              </option>
            ))}
          </select>
          <FieldError id="mulai-error" message={errors.mulai?.message} />
        </div>
        <div className="space-y-1">
          <label htmlFor="kode_ruang" className="block text-sm font-medium text-slate-800">
            Ruang
          </label>
          <select
            id="kode_ruang"
            disabled={roomOptions.length === 0}
            aria-invalid={errors.kode_ruang ? true : undefined}
            aria-describedby={errors.kode_ruang ? 'kode_ruang-error' : undefined}
            className={`${inputClass} ${errors.kode_ruang ? 'border-red-600' : 'border-slate-400'} disabled:bg-slate-100`}
            {...register('kode_ruang')}
          >
            <option value="">Pilih ruang</option>
            {roomOptions.map((kode) => {
              const room = rooms.find((r) => r.kode === kode)
              return (
                <option key={kode} value={kode}>
                  {kode}
                  {room ? ` – ${room.nama}` : ''}
                  {room?.kapasitas ? ` (kapasitas ${room.kapasitas})` : ''}
                </option>
              )
            })}
          </select>
          <FieldError id="kode_ruang-error" message={errors.kode_ruang?.message} />
        </div>
      </div>

      <p className="text-sm text-slate-700">
        Selesai: {selectedSlot ? `${formatTime(selectedSlot.selesai)} WIB` : '–'}
        {defenseType && (
          <span className="block text-xs text-slate-600">
            Durasi sidang {JENIS_LABELS[jenis].toLowerCase()} {defenseType.durasi_menit} menit (diatur di Jenis sidang).
          </span>
        )}
      </p>

      <button type="submit" disabled={isSubmitting} className={`${primaryButton} w-full`}>
        {isSubmitting ? 'Memproses…' : 'Jadwalkan'}
      </button>
    </form>
  )
}