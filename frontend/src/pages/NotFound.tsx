import { Link } from 'react-router'

/** 404 page for unknown routes (FE-03). */
export function NotFound() {
  return (
    <main className="flex min-h-dvh items-center justify-center bg-slate-50 px-4 text-slate-900">
      <section aria-labelledby="not-found-title" className="max-w-md text-center">
        <p className="text-5xl font-bold text-slate-400">404</p>
        <h1 id="not-found-title" className="mt-2 text-xl font-semibold">
          Halaman tidak ditemukan
        </h1>
        <p className="mt-2 text-slate-700">Alamat yang Anda buka tidak ada di MyIF Capstone.</p>
        <Link
          to="/"
          className="mt-4 inline-block rounded bg-brand-navy px-4 py-2 font-medium text-white hover:bg-brand-navy-dark focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-brand-blue"
        >
          Kembali ke beranda
        </Link>
      </section>
    </main>
  )
}