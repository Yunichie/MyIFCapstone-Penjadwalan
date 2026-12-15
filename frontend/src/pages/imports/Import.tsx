import { useState } from 'react'
import { useForm, useWatch } from 'react-hook-form'
import { zodResolver } from '@hookform/resolvers/zod'
import { z } from 'zod'
import { useQueryClient } from '@tanstack/react-query'
import { useSearchParams } from 'react-router'
import { isApiError } from '@/api/errors'
import { importAccounts, importGroups } from '@/api/imports'
import { queryKeys } from '@/api/query-keys'
import type { LaporanImpor } from '@/api/types'

type ImportKind = 'akun' | 'kelompok'

// Same limit as the backend (maxCSVBody, 5 MiB).
const MAX_BYTES = 5 << 20

const KINDS: Record<ImportKind, { label: string; columns: string; note: string; example: string }> = {
  akun: {
    label: 'Akun',
    columns: 'identitas,nama,email,peran',
    note: 'Akun baru memakai kata sandi awal dan wajib menggantinya saat pertama masuk.',
    example: 'identitas,nama,email,peran\n5025231001,Mahasiswa Fiktif,m1@contoh.test,mahasiswa',
  },
  kelompok: {
    label: 'Kelompok',
    columns: 'kode_kelompok,nama,pembimbing,anggota',
    note: 'Kolom anggota opsional, berisi NRP dipisah titik koma. Pembimbing harus akun berperan dosen.',
    example: 'kode_kelompok,nama,pembimbing,anggota\nCP-2026-1-07,Kelompok Tujuh,D01,5025231001;5025231002',
  },
}

const importSchema = z.object({
  jenis: z.enum(['akun', 'kelompok']),
  berkas: z
    .custom<FileList>((v) => (v as FileList | undefined)?.[0] instanceof File, 'Pilih berkas CSV')
    .refine((files) => files[0].size <= MAX_BYTES, 'Maksimal 5 MB'),
})
type ImportValues = z.infer<typeof importSchema>

const inputClass =
  'block w-full rounded border bg-white px-3 py-2 text-slate-900 focus-visible:outline-2 focus-visible:outline-offset-1 focus-visible:outline-brand-blue'
const primaryButton =
  'rounded bg-brand-navy px-4 py-2 text-sm font-medium text-white hover:bg-brand-navy-dark focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-brand-blue disabled:cursor-not-allowed disabled:bg-slate-400'

function Report({ kind, report }: { kind: ImportKind; report: LaporanImpor }) {
  return (
    <section aria-labelledby="report-title" className="space-y-3 rounded-lg border border-slate-200 bg-white p-4 sm:p-6">
      <h2 id="report-title" className="text-lg font-semibold text-brand-navy">
        Laporan impor {KINDS[kind].label.toLowerCase()}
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

/** /impor: CSV import of accounts (BASE-01) or groups (M6-02) with a per-row report. */
export function Import() {
  const [searchParams] = useSearchParams()
  const queryClient = useQueryClient()
  const [formError, setFormError] = useState<string | null>(null)
  const [result, setResult] = useState<{ kind: ImportKind; report: LaporanImpor } | null>(null)
  const {
    register,
    handleSubmit,
    control,
    formState: { errors, isSubmitting },
  } = useForm<ImportValues>({
    resolver: zodResolver(importSchema),
    defaultValues: { jenis: searchParams.get('jenis') === 'kelompok' ? 'kelompok' : 'akun' },
  })
  const kind = useWatch({ control, name: 'jenis' })

  const onSubmit = async (values: ImportValues) => {
    setFormError(null)
    setResult(null)
    try {
      const csv = await values.berkas[0].text()
      const report = values.jenis === 'akun' ? await importAccounts(csv) : await importGroups(csv)
      if (values.jenis === 'kelompok') void queryClient.invalidateQueries({ queryKey: queryKeys.groups })
      setResult({ kind: values.jenis, report })
    } catch (error) {
      setFormError(
        isApiError(error) && error.status !== 0 && error.status < 500
          ? error.pesan
          : 'Tidak dapat terhubung ke server. Periksa koneksi lalu coba lagi.',
      )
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
            <option value="akun">Akun</option>
            <option value="kelompok">Kelompok</option>
          </select>
        </div>

        <div className="space-y-1 text-sm text-slate-700">
          <p>
            Kolom: <code className="rounded bg-slate-100 px-1">{KINDS[kind].columns}</code>
          </p>
          <p>{KINDS[kind].note} Baris yang valid tetap diproses walau ada baris yang gagal.</p>
          <pre className="overflow-x-auto rounded bg-slate-100 p-2 text-xs">{KINDS[kind].example}</pre>
        </div>

        <div className="space-y-1">
          <label htmlFor="import-berkas" className="block text-sm font-medium text-slate-800">
            Berkas CSV
          </label>
          <input
            id="import-berkas"
            type="file"
            accept=".csv,text/csv"
            {...register('berkas')}
            aria-invalid={errors.berkas ? true : undefined}
            aria-describedby={errors.berkas ? 'import-berkas-error' : undefined}
            className={`${inputClass} ${errors.berkas ? 'border-red-600' : 'border-slate-400'} text-sm`}
          />
          {errors.berkas && (
            <p id="import-berkas-error" className="text-sm text-red-700">
              {errors.berkas.message}
            </p>
          )}
        </div>

        <div className="flex justify-end">
          <button type="submit" disabled={isSubmitting} className={primaryButton}>
            {isSubmitting ? 'Mengimpor…' : 'Impor'}
          </button>
        </div>
      </form>

      {result && <Report kind={result.kind} report={result.report} />}
    </section>
  )
}