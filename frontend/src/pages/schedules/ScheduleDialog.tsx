import { useState } from 'react'
import { useForm } from 'react-hook-form'
import { zodResolver } from '@hookform/resolvers/zod'
import { z } from 'zod'
import { useMutation, useQueryClient } from '@tanstack/react-query'
import { isApiError, type ApiError } from '@/api/errors'
import { queryKeys } from '@/api/query-keys'
import { cancelSchedule, rescheduleSchedule } from '@/api/schedules'
import type { Jadwal, JadwalUbah, JenisSidang, Ruang } from '@/api/types'
import { Modal } from '@/components/Modal'
import {
  formatDate,
  formatDateOnly,
  formatTime,
  HALF_HOURS,
  minutesOfDay,
  toWibDateTime,
  wibDate,
  WORK_END_MINUTES,
  workingDays,
} from '@/lib/datetime'
import { JENIS_LABELS } from '@/lib/defense'
import { applyServerErrors } from '@/lib/form-errors'

const REQUIRED = 'Wajib diisi'
const moveSchema = z.object({
  tanggal: z.string().min(1, REQUIRED),
  mulai: z.string().min(1, REQUIRED),
  kode_ruang: z.string().min(1, REQUIRED),
})
type MoveValues = z.infer<typeof moveSchema>
const MOVE_FIELDS = ['mulai', 'kode_ruang'] as const

const inputClass =
  'block w-full rounded border border-slate-400 bg-white px-3 py-2 text-slate-900 focus-visible:outline-2 focus-visible:outline-offset-1 focus-visible:outline-brand-blue'
const primaryButton =
  'rounded bg-brand-navy px-4 py-2 text-sm font-medium text-white hover:bg-brand-navy-dark focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-brand-blue disabled:cursor-not-allowed disabled:bg-slate-400'
const dangerButton =
  'rounded bg-red-700 px-4 py-2 text-sm font-medium text-white hover:bg-red-800 focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-brand-blue disabled:cursor-not-allowed disabled:bg-slate-400'
const secondaryButton =
  'rounded border border-slate-300 bg-white px-4 py-2 text-sm font-medium hover:bg-slate-100 focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-brand-blue disabled:cursor-not-allowed disabled:opacity-50'

function describe(jadwal: Jadwal): string {
  return `${formatDate(jadwal.mulai)}, ${formatTime(jadwal.mulai)}–${formatTime(jadwal.selesai)} WIB, ruang ${jadwal.kode_ruang}`
}

function networkOrServerMessage(error: unknown): string {
  return isApiError(error) && error.status !== 0 && error.status < 500
    ? error.pesan
    : 'Tidak dapat terhubung ke server. Periksa koneksi lalu coba lagi.'
}

function Details({ jadwal }: { jadwal: Jadwal }) {
  return (
    <dl className="grid grid-cols-[7rem_1fr] gap-x-3 gap-y-1 text-sm">
      <dt className="text-slate-600">Kelompok</dt>
      <dd>
        {jadwal.kode_kelompok} – {jadwal.nama_kelompok}
      </dd>
      <dt className="text-slate-600">Jenis</dt>
      <dd>{JENIS_LABELS[jadwal.jenis]}</dd>
      <dt className="text-slate-600">Waktu</dt>
      <dd>
        {formatDate(jadwal.mulai)}, {formatTime(jadwal.mulai)}–{formatTime(jadwal.selesai)} WIB
      </dd>
      <dt className="text-slate-600">Ruang</dt>
      <dd>{jadwal.kode_ruang}</dd>
      <dt className="text-slate-600">Panel</dt>
      <dd>{jadwal.panel.join(', ')}</dd>
    </dl>
  )
}

function Conflict({ error, jadwal }: { error: ApiError; jadwal: Jadwal }) {
  return (
    <div role="alert" className="space-y-2 rounded-lg border border-red-200 bg-red-50 p-3 text-sm text-red-900">
      <p className="font-semibold">
        <span aria-hidden="true">⚠ </span>
        {error.pesan}
      </p>
      {error.kode !== 'JADWAL_DIBATALKAN' && (
        <p className="text-slate-800">Jadwal lama tidak berubah: {describe(jadwal)}. Kalender sudah dimuat ulang.</p>
      )}
    </div>
  )
}

interface MoveFormProps {
  jadwal: Jadwal
  defenseType?: JenisSidang
  rooms: Ruang[]
  onBack: () => void
  onDone: (message: string) => void
  onBusyChange: (busy: boolean) => void
}

function MoveForm({ jadwal, defenseType, rooms, onBack, onDone, onBusyChange }: MoveFormProps) {
  const queryClient = useQueryClient()
  const [conflict, setConflict] = useState<ApiError | null>(null)
  const [formError, setFormError] = useState<string | null>(null)
  const {
    register,
    handleSubmit,
    setError,
    formState: { errors, isSubmitting },
  } = useForm<MoveValues>({
    resolver: zodResolver(moveSchema),
    defaultValues: { tanggal: wibDate(jadwal.mulai), mulai: formatTime(jadwal.mulai), kode_ruang: jadwal.kode_ruang },
  })
  const mutation = useMutation({ mutationFn: (body: JadwalUbah) => rescheduleSchedule(jadwal.id, body) })

  const duration = minutesOfDay(jadwal.selesai) - minutesOfDay(jadwal.mulai)
  const times = HALF_HOURS.filter((t) => Number(t.slice(0, 2)) * 60 + Number(t.slice(3)) + duration <= WORK_END_MINUTES)
  const dates = defenseType ? workingDays(defenseType.jendela_mulai, defenseType.jendela_selesai) : [wibDate(jadwal.mulai)]
  const roomOptions = rooms.some((r) => r.kode === jadwal.kode_ruang)
    ? rooms
    : [{ kode: jadwal.kode_ruang, nama: '' }, ...rooms]

  const onSubmit = async (values: MoveValues) => {
    setConflict(null)
    setFormError(null)
    const body: JadwalUbah = {}
    const mulai = toWibDateTime(values.tanggal, values.mulai)
    if (mulai !== jadwal.mulai) body.mulai = mulai
    if (values.kode_ruang !== jadwal.kode_ruang) body.kode_ruang = values.kode_ruang
    if (Object.keys(body).length === 0) {
      setFormError('Tidak ada perubahan. Ubah tanggal, jam, atau ruang.')
      return
    }
    onBusyChange(true)
    try {
      const moved = await mutation.mutateAsync(body)
      void queryClient.invalidateQueries({ queryKey: queryKeys.schedules })
      onDone(`${moved.kode_kelompok} dipindahkan ke ${describe(moved)}.`)
    } catch (error) {
      if (isApiError(error) && error.status === 409) {
        setConflict(error)
        void queryClient.invalidateQueries({ queryKey: queryKeys.schedules })
      } else if (isApiError(error) && error.status === 422) {
        setFormError(applyServerErrors(error, setError, MOVE_FIELDS))
      } else {
        setFormError(networkOrServerMessage(error))
      }
    } finally {
      onBusyChange(false)
    }
  }

  return (
    <form noValidate onSubmit={handleSubmit(onSubmit)} className="space-y-4">
      {conflict && <Conflict error={conflict} jadwal={jadwal} />}
      {formError && (
        <p role="alert" className="rounded border border-red-200 bg-red-50 px-3 py-2 text-sm text-red-800">
          {formError}
        </p>
      )}
      <p className="text-sm text-slate-700">
        {jadwal.kode_kelompok} saat ini: {describe(jadwal)}.
      </p>

      <div className="space-y-1">
        <label htmlFor="move-tanggal" className="block text-sm font-medium text-slate-800">
          Tanggal
        </label>
        <select id="move-tanggal" className={inputClass} {...register('tanggal')}>
          {dates.map((d) => (
            <option key={d} value={d}>
              {formatDateOnly(d)}
            </option>
          ))}
        </select>
      </div>

      <div className="grid gap-4 sm:grid-cols-2">
        <div className="space-y-1">
          <label htmlFor="move-mulai" className="block text-sm font-medium text-slate-800">
            Jam mulai
          </label>
          <select
            id="move-mulai"
            aria-invalid={errors.mulai ? true : undefined}
            aria-describedby={errors.mulai ? 'move-mulai-error' : undefined}
            className={inputClass}
            {...register('mulai')}
          >
            {times.map((t) => (
              <option key={t} value={t}>
                {t}
              </option>
            ))}
          </select>
          {errors.mulai && (
            <p id="move-mulai-error" className="text-sm text-red-700">
              {errors.mulai.message}
            </p>
          )}
        </div>
        <div className="space-y-1">
          <label htmlFor="move-ruang" className="block text-sm font-medium text-slate-800">
            Ruang
          </label>
          <select
            id="move-ruang"
            aria-invalid={errors.kode_ruang ? true : undefined}
            aria-describedby={errors.kode_ruang ? 'move-ruang-error' : undefined}
            className={inputClass}
            {...register('kode_ruang')}
          >
            {roomOptions.map((r) => (
              <option key={r.kode} value={r.kode}>
                {r.nama ? `${r.kode} – ${r.nama}` : r.kode}
              </option>
            ))}
          </select>
          {errors.kode_ruang && (
            <p id="move-ruang-error" className="text-sm text-red-700">
              {errors.kode_ruang.message}
            </p>
          )}
        </div>
      </div>
      <p className="text-xs text-slate-600">Jam selesai dihitung server dari durasi jenis sidang.</p>

      <div className="flex flex-wrap justify-end gap-2">
        <button type="button" onClick={onBack} disabled={isSubmitting} className={secondaryButton}>
          Kembali
        </button>
        <button type="submit" disabled={isSubmitting} className={primaryButton}>
          {isSubmitting ? 'Memproses…' : 'Simpan pemindahan'}
        </button>
      </div>
    </form>
  )
}

interface CancelConfirmProps {
  jadwal: Jadwal
  onBack: () => void
  onDone: (message: string) => void
  onBusyChange: (busy: boolean) => void
}

function CancelConfirm({ jadwal, onBack, onDone, onBusyChange }: CancelConfirmProps) {
  const queryClient = useQueryClient()
  const [error, setError] = useState<unknown>(null)
  const mutation = useMutation({ mutationFn: () => cancelSchedule(jadwal.id) })

  const confirm = async () => {
    setError(null)
    onBusyChange(true)
    try {
      await mutation.mutateAsync()
      void queryClient.invalidateQueries({ queryKey: queryKeys.schedules })
      void queryClient.invalidateQueries({ queryKey: queryKeys.groups })
      onDone(`Jadwal ${jadwal.kode_kelompok} dibatalkan.`)
    } catch (e) {
      setError(e)
      if (isApiError(e) && e.status === 409) {
        void queryClient.invalidateQueries({ queryKey: queryKeys.schedules })
        void queryClient.invalidateQueries({ queryKey: queryKeys.groups })
      }
    } finally {
      onBusyChange(false)
    }
  }

  const alreadyCancelled = isApiError(error) && error.kode === 'JADWAL_DIBATALKAN'

  return (
    <div className="space-y-4">
      {error !== null && (
        <p role="alert" className="rounded border border-red-200 bg-red-50 px-3 py-2 text-sm text-red-800">
          {alreadyCancelled ? 'Jadwal sudah dibatalkan dan tidak bisa diubah. Kalender sudah dimuat ulang.' : networkOrServerMessage(error)}
        </p>
      )}
      <p className="text-sm text-slate-800">
        Batalkan jadwal {jadwal.kode_kelompok} pada {describe(jadwal)}?
      </p>
      <p className="rounded border border-amber-200 bg-amber-50 px-3 py-2 text-sm text-amber-900">
        Jadwal yang dibatalkan tidak dapat dikembalikan. Kelompok akan kembali ke daftar belum terjadwal.
      </p>
      <div className="flex flex-wrap justify-end gap-2">
        <button type="button" onClick={onBack} disabled={mutation.isPending} className={secondaryButton}>
          Kembali
        </button>
        {!alreadyCancelled && (
          <button type="button" onClick={() => void confirm()} disabled={mutation.isPending} className={dangerButton}>
            {mutation.isPending ? 'Memproses…' : 'Ya, batalkan'}
          </button>
        )}
      </div>
    </div>
  )
}

interface ScheduleDialogProps {
  jadwal: Jadwal
  defenseType?: JenisSidang
  rooms: Ruang[]
  onClose: () => void
  onDone: (message: string) => void
}

/** Opened from a calendar block: details, then move (PATCH) or cancel (POST batal) (M6-06). */
export function ScheduleDialog({ jadwal, defenseType, rooms, onClose, onDone }: ScheduleDialogProps) {
  const [mode, setMode] = useState<'detail' | 'move' | 'cancel'>('detail')
  const [busy, setBusy] = useState(false)
  const title = mode === 'move' ? 'Pindahkan jadwal' : mode === 'cancel' ? 'Batalkan jadwal' : 'Detail jadwal'

  return (
    <Modal title={title} onClose={onClose} busy={busy}>
      {mode === 'detail' && (
        <div className="space-y-4">
          <Details jadwal={jadwal} />
          <div className="flex flex-wrap justify-end gap-2">
            <button type="button" onClick={onClose} className={secondaryButton}>
              Tutup
            </button>
            <button type="button" onClick={() => setMode('cancel')} className={dangerButton}>
              Batalkan jadwal
            </button>
            <button type="button" onClick={() => setMode('move')} className={primaryButton}>
              Pindahkan
            </button>
          </div>
        </div>
      )}
      {mode === 'move' && (
        <MoveForm
          jadwal={jadwal}
          defenseType={defenseType}
          rooms={rooms}
          onBack={() => setMode('detail')}
          onDone={onDone}
          onBusyChange={setBusy}
        />
      )}
      {mode === 'cancel' && (
        <CancelConfirm jadwal={jadwal} onBack={() => setMode('detail')} onDone={onDone} onBusyChange={setBusy} />
      )}
    </Modal>
  )
}