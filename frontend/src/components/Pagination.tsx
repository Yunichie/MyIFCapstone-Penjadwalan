interface PaginationProps {
  halaman: number
  perHalaman: number
  total: number
  onChange: (halaman: number) => void
}

const buttonClass =
  'rounded border border-slate-300 px-3 py-1.5 text-sm hover:bg-slate-100 focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-brand-blue disabled:cursor-not-allowed disabled:opacity-50'

export function Pagination({ halaman, perHalaman, total, onChange }: PaginationProps) {
  const pages = Math.max(1, Math.ceil(total / perHalaman))
  if (pages <= 1 && halaman <= 1) return null

  return (
    <nav aria-label="Paginasi" className="mt-4 flex items-center justify-center gap-3">
      <button type="button" className={buttonClass} disabled={halaman <= 1} onClick={() => onChange(halaman - 1)}>
        ‹ Sebelumnya
      </button>
      <span className="text-sm text-slate-700">
        Halaman {halaman} dari {pages}
      </span>
      <button type="button" className={buttonClass} disabled={halaman >= pages} onClick={() => onChange(halaman + 1)}>
        Berikutnya ›
      </button>
    </nav>
  )
}