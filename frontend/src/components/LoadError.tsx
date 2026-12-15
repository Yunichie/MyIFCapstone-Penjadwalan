import { isApiError } from '@/api/errors'

/** "Gagal memuat data" state (FE-08), following the error-screen wireframe. */
export function LoadError({ error, onRetry }: { error: unknown; onRetry: () => void }) {
  const message =
    isApiError(error) && error.status !== 0 && error.status < 500
      ? error.pesan
      : 'Periksa koneksi Anda lalu coba lagi.'

  return (
    <div role="alert" className="mx-auto max-w-md rounded-lg border border-slate-200 bg-white p-6 text-center">
      <p className="font-semibold">
        <span aria-hidden="true">⚠ </span>Gagal memuat data
      </p>
      <p className="mt-2 text-sm text-slate-700">{message}</p>
      <button
        type="button"
        onClick={onRetry}
        className="mt-4 rounded border border-slate-300 px-4 py-2 text-sm font-medium hover:bg-slate-100 focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-brand-blue"
      >
        Coba lagi
      </button>
    </div>
  )
}