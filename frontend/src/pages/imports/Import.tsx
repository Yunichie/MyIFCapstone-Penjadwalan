import { useState } from 'react'
import { useForm, useWatch, type UseFormRegisterReturn } from 'react-hook-form'
import { zodResolver } from '@hookform/resolvers/zod'
import { z } from 'zod'
import { useQueryClient } from '@tanstack/react-query'
import { useSearchParams } from 'react-router'
import { isApiError } from '@/api/errors'
import { importAccounts, importGroups } from '@/api/imports'
import { queryKeys } from '@/api/query-keys'
import type { LaporanImpor } from '@/api/types'
import { ImportFormatError, readRooms, toAccountCsv, toGroupCsv } from './converters'
import { importRooms } from './import-rooms'

type ImportKind = 'dosen' | 'mahasiswa' | 'kelompok' | 'ruang'

// Same limit as the backend (maxCSVBody, 5 MiB).
const MAX_BYTES = 5 << 20

const KINDS: Record<ImportKind, { label: string; columns: string; note: string }> = {
  dosen: {
    label: 'Dosen',
    columns: 'kode_dosen,nama,email',
    note: 'Akun baru memakai kata sandi awal dan wajib menggantinya saat pertama masuk.',
  },
  mahasiswa: {
    label: 'Mahasiswa',
    columns: 'nrp,nama,email',
    note: 'Kolom lain (mis. angkatan, ipk) diabaikan. Akun baru wajib mengganti kata sandi awal.',
  },
  kelompok: {
    label: 'Kelompok',
    columns: 'kode_kelompok,nama,pembimbing',
    note: 'Impor dosen dan mahasiswa lebih dulu, karena pembimbing dan anggota harus sudah punya akun. Tanpa berkas anggota, anggota yang sudah ada tidak diubah.',
  },
  ruang: {
    label: 'Ruang',
    columns: 'kode,nama,kapasitas,aktif',
    note: 'Kapasitas boleh kosong, aktif berisi true atau false. Ruang yang kodenya sudah ada akan diperbarui.',
  },
}
const KIND_OPTIONS = Object.keys(KINDS) as ImportKind[]

const optionalFile = z
  .custom<FileList>()
  .optional()
  .refine((files) => !files?.[0] || files[0].size <= MAX_BYTES, 'Maksimal 5 MB')

const importSchema = z.object({
  jenis: z.enum(['dosen', 'mahasiswa', 'kelompok', 'ruang']),
  berkas: z
    .custom<FileList>((v) => (v as FileList | undefined)?.[0] instanceof File, 'Pilih berkas CSV')
    .refine((files) => files[0].size <= MAX_BYTES, 'Maksimal 5 MB'),
  anggota: optionalFile,
})
type ImportValues = z.infer<typeof importSchema>

interface Result {
  kind: ImportKind
  report: LaporanImpor
}

const inputClass =
  'block w-full rounded border bg-white px-3 py-2 text-slate-900 focus-visible:outline-2 focus-visible:outline-offset-1 focus-visible:outline-brand-blue'
const primaryButton =
  'rounded bg-brand-navy px-4 py-2 text-sm font-medium text-white hover:bg-brand-navy-dark focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-brand-blue disabled:cursor-not-allowed disabled:bg-slate-400'

function errorMessage(error: unknown): string {
  if (error instanceof ImportFormatError) return error.message
  return isApiError(error) && error.status !== 0 && error.status < 500
    ? error.pesan
    : 'Tidak dapat terhubung ke server. Periksa koneksi lalu coba lagi.'
}

interface FileFieldProps extends UseFormRegisterReturn {
  id: string
  label: string
  hint?: string
  error?: string
}

function FileField({ id, label, hint, error, ...props }: FileFieldProps) {
  const describedBy = error ? `${id}-error` : hint ? `${id}-hint` : undefined
  return (
    <div className="space-y-1">
      <label htmlFor={id} className="block text-sm font-medium text-slate-800">
        {label}
      </label>
      <input
        id={id}
        type="file"
        accept=".csv,text/csv"
        {...props}
        aria-invalid={error ? true : undefined}
        aria-describedby={describedBy}
        className={`${inputClass} ${error ? 'border-red-600' : 'border-slate-400'} text-sm`}
      />
      {error ? (
        <p id={`${id}-error`} className="text-sm text-red-700">
          {error}
        </p>
      ) : (
        hint && (
          <p id={`${id}-hint`} className="text-xs text-slate-600">
            {hint}
          </p>
        )
      )}
    </div>
  )
}

function Report({ result }: { result: Result }) {
  const { report } = result
  return (
    <section aria-labelledby="report-title" className="space-y-3 rounded-lg border border-slate-200 bg-white p-4 sm:p-6">
      <h2 id="report-title" className="text-lg font-semibold text-brand-navy">
        Laporan impor {KINDS[result.kind].label.toLowerCase()}
      </h2>
      <dl className="grid grid-cols-3 gap-3 text-center">
        <div className="rounded border border-slate-200 p-3">
          <dt className="text-xs text-slate-600">Diproses</dt>
          <dd className="text-xl font-semibold">{report.diproses}</dd>
        </div>
        <div className="rounded border border-green-200 bg-green-50 p-3">
          <dt className="text-xs text-green-900">Berhasil</dt>
          <dd className="text-xl font-semibold text-green-900">{report.berhasil}</dd>
        </div>
        <div className="rounded border border-red-200 bg-red-50 p-3">
          <dt className="text-xs text-red-900">Gagal</dt>
          <dd className="text-xl font-semibold text-red-900">{report.gagal.length}</dd>
        </div>
      </dl>
      {report.gagal.length > 0 && (
        <div className="overflow-x-auto rounded border border-slate-200">
          <table className="w-full text-left text-sm">
            <caption className="sr-only">Baris yang gagal</caption>
            <thead className="border-b border-slate-200 bg-slate-100 text-slate-800">
              <tr>
                <th scope="col" className="w-24 px-4 py-2 font-medium">
                  Baris
                </th>
                <th scope="col" className="px-4 py-2 font-medium">
                  Alasan
                </th>
              </tr>
            </thead>
            <tbody>
              {report.gagal.map((row, i) => (
                <tr key={`${row.baris}-${i}`} className="border-b border-slate-100 last:border-0">
                  <td className="px-4 py-2">{row.baris}</td>
                  <td className="px-4 py-2">{row.alasan}</td>
                </tr>
              ))}
            </tbody>
          </table>
        </div>
      )}
    </section>
  )
}

/** /impor: CSV files from the shared seed data, converted to what the backend accepts. */
export function Import() {
  const [searchParams] = useSearchParams()
  const queryClient = useQueryClient()
  const [formError, setFormError] = useState<string | null>(null)
  const [result, setResult] = useState<Result | null>(null)
  const initial = searchParams.get('jenis')
  const {
    register,
    handleSubmit,
    control,
    formState: { errors, isSubmitting },
  } = useForm<ImportValues>({
    resolver: zodResolver(importSchema),
    defaultValues: { jenis: KIND_OPTIONS.includes(initial as ImportKind) ? (initial as ImportKind) : 'dosen' },
  })
  const kind = useWatch({ control, name: 'jenis' })

  const onSubmit = async (values: ImportValues) => {
    setFormError(null)
    setResult(null)
    try {
      const text = await values.berkas[0].text()
      if (values.jenis === 'ruang') {
        const outcome = await importRooms(readRooms(text))
        void queryClient.invalidateQueries({ queryKey: queryKeys.rooms })
        void queryClient.invalidateQueries({ queryKey: queryKeys.schedules })
        setResult({ kind: 'ruang', report: outcome.report })
        if (outcome.error) setFormError(`Impor berhenti di baris ${outcome.stoppedAt}. ${errorMessage(outcome.error)}`)
        return
      }
      let report: LaporanImpor
      if (values.jenis === 'kelompok') {
        const members = values.anggota?.[0] ? await values.anggota[0].text() : undefined
        report = await importGroups(toGroupCsv(text, members))
        void queryClient.invalidateQueries({ queryKey: queryKeys.groups })
      } else {
        report = await importAccounts(toAccountCsv(text, values.jenis))
      }
      setResult({ kind: values.jenis, report })
    } catch (error) {
      setFormError(errorMessage(error))
    }
  }

  return (
    <section aria-labelledby="import-title" className="space-y-4">
      <h1 id="import-title" className="text-2xl font-semibold">
        Impor
      </h1>

      <form
        noValidate
        onSubmit={handleSubmit(onSubmit)}
        className="space-y-4 rounded-lg border border-slate-200 bg-white p-4 sm:p-6"
      >
        {formError && (
          <p role="alert" className="rounded border border-red-200 bg-red-50 px-3 py-2 text-sm text-red-900">
            {formError}
          </p>
        )}
        <div className="space-y-1">
          <label htmlFor="import-jenis" className="block text-sm font-medium text-slate-800">
            Jenis data
          </label>
          <select id="import-jenis" {...register('jenis')} className={`${inputClass} border-slate-400 sm:max-w-xs`}>
            {KIND_OPTIONS.map((k) => (
              <option key={k} value={k}>
                {KINDS[k].label}
              </option>
            ))}
          </select>
        </div>

        <div className="space-y-1 text-sm text-slate-700">
          <p>
            Kolom wajib: <code className="rounded bg-slate-100 px-1">{KINDS[kind].columns}</code>
          </p>
          <p>{KINDS[kind].note} Baris yang valid tetap diproses walau ada baris yang gagal.</p>
        </div>

        <FileField
          id="import-berkas"
          label={kind === 'kelompok' ? 'Berkas kelompok' : 'Berkas CSV'}
          error={errors.berkas?.message}
          {...register('berkas')}
        />
        {kind === 'kelompok' && (
          <FileField
            id="import-anggota"
            label="Berkas anggota kelompok (opsional)"
            hint="Kolom wajib: kode_kelompok,nrp"
            error={errors.anggota?.message}
            {...register('anggota')}
          />
        )}

        <div className="flex justify-end">
          <button type="submit" disabled={isSubmitting} className={primaryButton}>
            {isSubmitting ? 'Mengimpor…' : 'Impor'}
          </button>
        </div>
      </form>

      {result && <Report result={result} />}
    </section>
  )
}