import { Link } from 'react-router'

/** 403 DILARANG (FE-04): no partial data, with a way back to the home page. */
export function Forbidden() {
  return (
    <section
      aria-labelledby="forbidden-title"
      className="mx-auto max-w-md rounded-lg border border-slate-200 bg-white p-6 text-center"
    >
      <h1 id="forbidden-title" className="text-xl font-semibold">
        <span aria-hidden="true">⚠ </span>Anda tidak berhak
      </h1>
      <p className="mt-2 text-slate-700">membuka halaman ini.</p>
      <Link
        to="/"
        replace
        className="mt-4 inline-block rounded border border-slate-300 px-4 py-2 font-medium hover:bg-slate-100 focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-brand-blue"
      >
        Kembali ke beranda
      </Link>
    </section>
  )
}