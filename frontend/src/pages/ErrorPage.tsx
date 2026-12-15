import { isRouteErrorResponse, useRouteError } from 'react-router'
import { NotFound } from './NotFound'

/**
 * errorElement (FE-03): catches render/route errors so the screen is never
 * blank. Technical details go to the console only, never to the user.
 */
export function ErrorPage() {
  const error = useRouteError()

  if (isRouteErrorResponse(error) && error.status === 404) {
    return <NotFound />
  }

  console.error(error)

  return (
    <main className="flex min-h-dvh items-center justify-center bg-slate-50 px-4 text-slate-900">
      <section role="alert" aria-labelledby="error-title" className="max-w-md text-center">
        <h1 id="error-title" className="text-xl font-semibold">
          <span aria-hidden="true">⚠ </span>Terjadi kesalahan
        </h1>
        <p className="mt-2 text-slate-700">Halaman ini gagal ditampilkan. Muat ulang halaman lalu coba lagi.</p>
        <div className="mt-4 flex justify-center gap-2">
          <button
            type="button"
            onClick={() => window.location.reload()}
            className="rounded bg-brand-navy px-4 py-2 font-medium text-white hover:bg-brand-navy-dark focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-brand-blue"
          >
            Muat ulang
          </button>
          <a
            href="#/"
            className="rounded border border-slate-300 px-4 py-2 font-medium hover:bg-slate-100 focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-brand-blue"
          >
            Ke beranda
          </a>
        </div>
      </section>
    </main>
  )
}