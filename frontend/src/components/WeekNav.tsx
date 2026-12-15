import { addDays, formatWeekRange } from '@/lib/datetime'

const navButton =
  'rounded border border-slate-300 bg-white px-3 py-1.5 text-sm hover:bg-slate-100 focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-brand-blue'

export function WeekNav({ monday, onChange }: { monday: string; onChange: (monday: string) => void }) {
  return (
    <nav aria-label="Minggu" className="flex items-center gap-2">
      <button type="button" aria-label="Minggu sebelumnya" onClick={() => onChange(addDays(monday, -7))} className={navButton}>
        ‹
      </button>
      <span className="min-w-36 text-center text-sm font-medium" aria-live="polite">
        {formatWeekRange(monday)}
      </span>
      <button type="button" aria-label="Minggu berikutnya" onClick={() => onChange(addDays(monday, 7))} className={navButton}>
        ›
      </button>
    </nav>
  )
}