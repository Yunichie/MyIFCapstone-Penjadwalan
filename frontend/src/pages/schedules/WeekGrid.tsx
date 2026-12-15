import type { Jadwal } from '@/api/types'
import { formatDate, formatDayHeader, formatTime, HALF_HOURS, minutesOfDay, WORK_START_MINUTES } from '@/lib/datetime'

const ROW_REM = 3.5

interface Placed {
  jadwal: Jadwal
  lane: number
  lanes: number
}

/** Side-by-side lanes for schedules that overlap (several rooms at the same time). */
function placeInLanes(items: Jadwal[]): Placed[] {
  const sorted = [...items].sort((a, b) => a.mulai.localeCompare(b.mulai) || a.kode_ruang.localeCompare(b.kode_ruang))
  const placed: Placed[] = []
  let cluster: Placed[] = []
  let laneEnds: string[] = []
  let clusterEnd = ''

  const closeCluster = () => {
    cluster.forEach((p) => (p.lanes = laneEnds.length))
    cluster = []
    laneEnds = []
  }

  for (const jadwal of sorted) {
    if (cluster.length > 0 && jadwal.mulai >= clusterEnd) closeCluster()
    let lane = laneEnds.findIndex((end) => end <= jadwal.mulai)
    if (lane === -1) lane = laneEnds.length
    laneEnds[lane] = jadwal.selesai
    clusterEnd = cluster.length === 0 || jadwal.selesai > clusterEnd ? jadwal.selesai : clusterEnd
    const item = { jadwal, lane, lanes: 1 }
    cluster.push(item)
    placed.push(item)
  }
  closeCluster()
  return placed
}

interface WeekGridProps {
  days: string[]
  schedulesByDay: Record<string, Jadwal[]>
  showRoom: boolean
  onSelect: (jadwal: Jadwal) => void
}

/** Monday–Friday × 07:00–20:00 grid, one row per 30 minutes. */
export function WeekGrid({ days, schedulesByDay, showRoom, onSelect }: WeekGridProps) {
  return (
    <div className="overflow-x-auto rounded-lg border border-slate-200 bg-white">
      <div className="grid min-w-[44rem] grid-cols-[4rem_repeat(5,minmax(0,1fr))]">
        <div className="border-b border-slate-200 bg-slate-100" />
        {days.map((day) => (
          <div
            key={day}
            className="border-b border-l border-slate-200 bg-slate-100 px-2 py-2 text-center text-sm font-medium text-slate-800"
          >
            {formatDayHeader(day)}
          </div>
        ))}

        <div>
          {HALF_HOURS.map((time) => (
            <div
              key={time}
              style={{ height: `${ROW_REM}rem` }}
              className="border-b border-slate-100 px-2 pt-1 text-xs text-slate-600 last:border-0"
            >
              {time}
            </div>
          ))}
        </div>

        {days.map((day) => (
          <div
            key={day}
            role="group"
            aria-label={formatDate(`${day}T00:00:00+07:00`)}
            className="relative border-l border-slate-200"
          >
            {HALF_HOURS.map((time) => (
              <div key={time} style={{ height: `${ROW_REM}rem` }} className="border-b border-slate-100 last:border-0" />
            ))}
            {placeInLanes(schedulesByDay[day] ?? []).map(({ jadwal, lane, lanes }) => {
              const top = ((minutesOfDay(jadwal.mulai) - WORK_START_MINUTES) / 30) * ROW_REM
              const height = ((minutesOfDay(jadwal.selesai) - minutesOfDay(jadwal.mulai)) / 30) * ROW_REM
              const time = `${formatTime(jadwal.mulai)}–${formatTime(jadwal.selesai)}`
              return (
                <button
                  key={jadwal.id}
                  type="button"
                  onClick={() => onSelect(jadwal)}
                  aria-label={`${jadwal.kode_kelompok}, ${time}, ruang ${jadwal.kode_ruang}, panel ${jadwal.panel.join(', ')}`}
                  style={{
                    top: `${top}rem`,
                    height: `${height}rem`,
                    left: `${(lane / lanes) * 100}%`,
                    width: `${100 / lanes}%`,
                  }}
                  className="absolute flex flex-col items-stretch justify-start overflow-hidden rounded border border-white border-l-4 border-l-brand-navy bg-brand-sky-light px-1 py-1 text-left text-xs leading-tight text-brand-navy hover:bg-brand-sky/30 focus-visible:z-10 focus-visible:outline-2 focus-visible:outline-brand-blue"
                >
                  <span className="block truncate font-semibold">{jadwal.kode_kelompok}</span>
                  <span className="block truncate">{showRoom ? jadwal.kode_ruang : jadwal.panel.join(', ')}</span>
                  {showRoom && <span className="block truncate">{jadwal.panel.join(', ')}</span>}
                </button>
              )
            })}
          </div>
        ))}
      </div>
    </div>
  )
}