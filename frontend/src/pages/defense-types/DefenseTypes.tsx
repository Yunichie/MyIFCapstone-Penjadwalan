import { useState } from 'react'
import { useForm } from 'react-hook-form'
import { zodResolver } from '@hookform/resolvers/zod'
import { z } from 'zod'
import { useQuery, useQueryClient } from '@tanstack/react-query'
import { configureDefenseType, listDefenseTypes } from '@/api/defense-types'
import { isApiError } from '@/api/errors'
import { queryKeys } from '@/api/query-keys'
import type { JenisSidang } from '@/api/types'
import { LoadError } from '@/components/LoadError'
import { TextField } from '@/components/TextField'
import { WORK_END_MINUTES, WORK_START_MINUTES } from '@/lib/datetime'
import { JENIS_LABELS } from '@/lib/defense'
import { applyServerErrors } from '@/lib/form-errors'

const REQUIRED = 'Wajib diisi'
const defenseTypeSchema = z
  .object({
    jendela_mulai: z.string().min(1, REQUIRED),
    jendela_selesai: z.string().min(1, REQUIRED),
    durasi_menit: z.number({ error: REQUIRED }).int().min(30, 'Minimal 30').multipleOf(30, 'Harus kelipatan 30'),
    panel_min: z.number({ error: REQUIRED }).int('Harus bilangan bulat').min(1, 'Minimal 1'),
    panel_maks: z.number({ error: REQUIRED }).int('Harus bilangan bulat').min(1, 'Minimal 1'),
  })
  .refine((v) => !v.jendela_mulai || !v.jendela_selesai || v.jendela_selesai >= v.jendela_mulai, {
    path: ['jendela_selesai'],
    message: 'Tidak boleh sebelum jendela mulai',
  })
  .refine((v) => v.panel_maks >= v.panel_min, {
    path: ['panel_maks'],
    message: 'Tidak boleh kurang dari panel minimal',
  })
type DefenseTypeValues = z.infer<typeof defenseTypeSchema>
const FIELDS = ['jendela_mulai', 'jendela_selesai', 'durasi_menit', 'panel_min', 'panel_maks'] as const

// Every multiple of 30 that fits inside one working day.
const DURATIONS = Array.from({ length: (WORK_END_MINUTES - WORK_START_MINUTES) / 30 }, (_, i) => (i + 1) * 30)

const primaryButton =
  'rounded bg-brand-navy px-4 py-2 text-sm font-medium text-white hover:bg-brand-navy-dark focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-brand-blue disabled:cursor-not-allowed disabled:bg-slate-400'

function toValues(type: JenisSidang): DefenseTypeValues {
  return {
    jendela_mulai: type.jendela_mulai,
    jendela_selesai: type.jendela_selesai,
    durasi_menit: type.durasi_menit,
    panel_min: type.panel_min,
    panel_maks: type.panel_maks,
  }
}

function DefenseTypeCard({ type }: { type: JenisSidang }) {
  const queryClient = useQueryClient()
  const [formError, setFormError] = useState<string | null>(null)
  const [message, setMessage] = useState<string | null>(null)
  const durationId = `durasi-${type.kode}`
  const {
    register,
    handleSubmit,
    setError,
    setValue,
    reset,
    formState: { errors, isSubmitting },
  } = useForm<DefenseTypeValues>({ resolver: zodResolver(defenseTypeSchema), defaultValues: toValues(type) })

  const durations = DURATIONS.includes(type.durasi_menit) ? DURATIONS : [type.durasi_menit, ...DURATIONS]

  const onSubmit = async (values: DefenseTypeValues) => {
    setFormError(null)
    setMessage(null)
    try {
      const saved = await configureDefenseType(type.kode, values)
      reset(toValues(saved))
      setMessage('Tersimpan.')
      void queryClient.invalidateQueries({ queryKey: queryKeys.defenseTypes })
      void queryClient.invalidateQueries({ queryKey: queryKeys.schedules })
    } catch (error) {
      if (isApiError(error) && error.kode === 'JENIS_SUDAH_DIPAKAI') {
        setValue('durasi_menit', type.durasi_menit)
        setError('durasi_menit', { type: 'server', message: error.pesan }, { shouldFocus: true })
        return
      }
      setFormError(applyServerErrors(error, setError, FIELDS))
    }
  }

  return (
    <form
      noValidate
      onSubmit={handleSubmit(onSubmit)}
      aria-labelledby={`title-${type.kode}`}
      className="space-y-4 rounded-lg border border-slate-200 bg-white p-4 sm:p-6"
    >
      <h2 id={`title-${type.kode}`} className="text-lg font-semibold text-brand-navy">
        Sidang {JENIS_LABELS[type.kode].toLowerCase()}
      </h2>
      {formError && (
        <p role="alert" className="rounded border border-red-200 bg-red-50 px-3 py-2 text-sm text-red-900">
          {formError}
        </p>
      )}
      {message && (
        <p role="status" className="rounded border border-green-200 bg-green-50 px-3 py-2 text-sm text-green-900">
          {message}
        </p>
      )}
      <div className="grid gap-4 sm:grid-cols-2">
        <TextField label="Jendela mulai" type="date" {...register('jendela_mulai')} error={errors.jendela_mulai?.message} />
        <TextField
          label="Jendela selesai"
          type="date"
          {...register('jendela_selesai')}
          error={errors.jendela_selesai?.message}
        />
      </div>
      <div className="space-y-1">
        <label htmlFor={durationId} className="block text-sm font-medium text-slate-800">
          Durasi
        </label>
        <select
          id={durationId}
          {...register('durasi_menit', { valueAsNumber: true })}
          aria-invalid={errors.durasi_menit ? true : undefined}
          aria-describedby={errors.durasi_menit ? `${durationId}-error` : `${durationId}-hint`}
          className={`block w-full rounded border bg-white px-3 py-2 text-slate-900 focus-visible:outline-2 focus-visible:outline-offset-1 focus-visible:outline-brand-blue ${errors.durasi_menit ? 'border-red-600' : 'border-slate-400'}`}
        >
          {durations.map((m) => (
            <option key={m} value={m}>
              {m} menit
            </option>
          ))}
        </select>
        {errors.durasi_menit ? (
          <p id={`${durationId}-error`} className="text-sm text-red-700">
            {errors.durasi_menit.message}
          </p>
        ) : (
          <p id={`${durationId}-hint`} className="text-xs text-slate-600">
            Tidak bisa diubah bila sudah ada jadwal terjadwal.
          </p>
        )}
      </div>
      <div className="grid gap-4 sm:grid-cols-2">
        <TextField
          label="Panel minimal"
          type="number"
          min={1}
          {...register('panel_min', { valueAsNumber: true })}
          error={errors.panel_min?.message}
        />
        <TextField
          label="Panel maksimal"
          type="number"
          min={1}
          {...register('panel_maks', { valueAsNumber: true })}
          error={errors.panel_maks?.message}
        />
      </div>
      <div className="flex justify-end">
        <button type="submit" disabled={isSubmitting} className={primaryButton}>
          {isSubmitting ? 'Menyimpan…' : 'Simpan'}
        </button>
      </div>
    </form>
  )
}

/** /jenis-sidang: date window, duration, and panel size per defense type (M6-01). */
export function DefenseTypes() {
  const query = useQuery({
    queryKey: queryKeys.defenseTypes,
    queryFn: ({ signal }) => listDefenseTypes(signal),
  })

  return (
    <section aria-labelledby="defense-types-title">
      <h1 id="defense-types-title" className="text-2xl font-semibold">
        Jenis sidang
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
            Belum ada jenis sidang.
          </div>
        ) : (
          <div className="grid gap-4 lg:grid-cols-2">
            {query.data.data.map((type) => (
              <DefenseTypeCard key={type.kode} type={type} />
            ))}
          </div>
        )}
      </div>
    </section>
  )
}