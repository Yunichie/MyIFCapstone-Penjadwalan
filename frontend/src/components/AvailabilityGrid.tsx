import { formatDayHeader, HALF_HOURS } from '@/lib/datetime'
import { slotKey } from '@/lib/availability'

interface AvailabilityGridProps {
  days: string[]
  selected: Set<string>
  /** Unmarked cells that a scheduled defense still needs; shown in red. */
  conflicts?: Set<string>
  /** Days outside the defense window; their cells cannot be marked. */
  closedDays?: Set<string>
  /** Without onToggle the grid is read-only. */
  onToggle?: (key: string) => void
  disabled?: boolean
}

/** Monday–Friday × 07:00–20:00, one cell per 30 minutes; a marked cell is available. */
export function AvailabilityGrid({ days, selected, conflicts, closedDays, onToggle, disabled = false }: AvailabilityGridProps) {
  return (
    <div className="overflow-x-auto rounded-lg border border-slate-200 bg-white">
      <table className="w-full min-w-[36rem] table-fixed border-collapse text-sm">
        <thead>
          <tr className="bg-slate-100 text-slate-800">
            <th scope="col" className="w-16 border-b border-slate-200 px-2 py-2">
              <span className="sr-only">Jam</span>
            </th>
            {days.map((day) => (
              <th key={day} scope="col" className="border-b border-l border-slate-200 px-2 py-2 font-medium">
                {formatDayHeader(day)}
              </th>
            ))}
          </tr>
        </thead>
        <tbody>
          {HALF_HOURS.map((time) => (
            <tr key={time}>
              <th scope="row" className="border-b border-slate-100 px-2 py-0 text-left text-xs font-normal text-slate-600">
                {time}
              </th>
              {days.map((day) => {
                const key = slotKey(day, time)
                if (closedDays?.has(day)) {
                  return (
                    <td key={key} className="h-7 border-b border-l border-slate-100 bg-slate-200 p-0">
                      <span className="sr-only">{formatDayHeader(day)} {time}: di luar jendela sidang</span>
                    </td>
                  )
                }
                const on = selected.has(key)
                const conflict = !on && !!conflicts?.has(key)
                const label = `${formatDayHeader(day)} ${time}${conflict ? ', dipakai jadwal' : ''}`
                const color = on ? 'bg-brand-sky' : conflict ? 'bg-red-200' : 'bg-white'
                return (
                  <td key={key} className="h-7 border-b border-l border-slate-100 p-0">
                    {onToggle ? (
                      <button
                        type="button"
                        aria-label={label}
                        aria-pressed={on}
                        disabled={disabled}
                        onClick={() => onToggle(key)}
                        className={`block h-full w-full ${color} ${on ? 'hover:bg-brand-sky/70' : conflict ? 'hover:bg-red-300' : 'hover:bg-brand-sky-light'} focus-visible:outline-2 focus-visible:-outline-offset-2 focus-visible:outline-brand-blue disabled:cursor-not-allowed`}
                      />
                    ) : (
                      <div className={`h-full w-full ${color}`}>
                        <span className="sr-only">
                          {label}: {on ? 'tersedia' : 'tidak tersedia'}
                        </span>
                      </div>
                    )}
                  </td>
                )
              })}
            </tr>
          ))}
        </tbody>
      </table>
    </div>
  )
}

export function AvailabilityLegend({
  showConflicts = false,
  showClosed = false,
}: {
  showConflicts?: boolean
  showClosed?: boolean
}) {
  return (
    <p className="flex flex-wrap items-center gap-2 text-xs text-slate-700">
      <span aria-hidden="true" className="inline-block size-3 rounded-sm border border-slate-300 bg-brand-sky" /> Tersedia
      <span aria-hidden="true" className="ml-3 inline-block size-3 rounded-sm border border-slate-300 bg-white" /> Tidak tersedia
      {showClosed && (
        <>
          <span aria-hidden="true" className="ml-3 inline-block size-3 rounded-sm border border-slate-300 bg-slate-200" />{' '}
          Di luar jendela sidang
        </>
      )}
      {showConflicts && (
        <>
          <span aria-hidden="true" className="ml-3 inline-block size-3 rounded-sm border border-slate-300 bg-red-200" />{' '}
          Dipakai jadwal, harus ditandai
        </>
      )}
    </p>
  )
}