import { useState } from 'react'
import { useMutation } from '@tanstack/react-query'
import { isApiError } from '@/api/errors'
import { exportSchedules } from '@/api/schedules'
import type { KodeJenis } from '@/api/types'

/** GET /jadwal/ekspor as a token-authorized blob download (M6-09). */
export function ExportButton({ jenis }: { jenis: KodeJenis }) {
  const [error, setError] = useState<string | null>(null)
  const mutation = useMutation({ mutationFn: exportSchedules })

  const download = async () => {
    setError(null)
    try {
      const { blob, filename } = await mutation.mutateAsync(jenis)
      const url = URL.createObjectURL(blob)
      const link = document.createElement('a')
      link.href = url
      // Content-Disposition is not exposed by the server's CORS headers in production.
      link.download = filename ?? `jadwal-${jenis}.csv`
      link.click()
      // Revoking right after click() can cancel the download in some browsers.
      setTimeout(() => URL.revokeObjectURL(url), 1000)
    } catch (e) {
      setError(isApiError(e) && e.status !== 0 && e.status < 500 ? e.pesan : 'Gagal mengunduh CSV. Coba lagi.')
    }
  }

  return (
    <div className="flex flex-col items-start gap-1">
      <button
        type="button"
        onClick={() => void download()}
        disabled={mutation.isPending}
        className="rounded border border-slate-300 bg-white px-4 py-2 text-sm font-medium hover:bg-slate-100 focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-brand-blue disabled:cursor-not-allowed disabled:opacity-50"
      >
        {mutation.isPending ? 'Mengunduh…' : 'Ekspor CSV'}
      </button>
      {error && (
        <p role="alert" className="text-sm text-red-700">
          {error}
        </p>
      )}
    </div>
  )
}