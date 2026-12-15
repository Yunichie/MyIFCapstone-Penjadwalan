import { useQuery } from '@tanstack/react-query'
import { queryKeys } from '@/api/query-keys'
import { getReminders } from '@/api/schedules'
import type { Jadwal, Peran } from '@/api/types'
import { addDays, formatDate, formatTime, todayWib, wibDate } from '@/lib/datetime'
import { JENIS_LABELS } from '@/lib/defense'
import { BellIcon } from './icons'

/** /pengingat returns the next working day, so on Friday the reminder is for Monday, not "besok". */
function reminderText(jadwal: Jadwal, peran: Peran): string {
  const tomorrow = wibDate(jadwal.mulai) === addDays(todayWib(), 1)
  const time = `${formatTime(jadwal.mulai)}–${formatTime(jadwal.selesai)} WIB`
  const defense = `sidang ${JENIS_LABELS[jadwal.jenis].toLowerCase()} ${jadwal.kode_kelompok}`
  if (peran === 'dosen') {
    const when = tomorrow ? 'besok' : `pada ${formatDate(jadwal.mulai)}`
    return `Anda menguji ${when} pukul ${time} di ${jadwal.kode_ruang}, ${defense}`
  }
  const when = tomorrow ? 'besok' : formatDate(jadwal.mulai)
  return `Pengingat: ${when} ${time} di ${jadwal.kode_ruang}, ${defense}`
}

/** H-1 reminder (M6-11), in-app only. Renders nothing when there is no defense on the next working day. */
export function ReminderBanner({ peran }: { peran: Peran }) {
  const query = useQuery({ queryKey: queryKeys.reminders, queryFn: ({ signal }) => getReminders(signal) })

  if (query.isError) {
    return (
      <div role="alert" className="flex flex-wrap items-center gap-2 rounded border border-red-200 bg-red-50 px-3 py-2 text-sm text-red-900">
        <span>Pengingat tidak dapat dimuat.</span>
        <button
          type="button"
          onClick={() => void query.refetch()}
          className="font-medium underline focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-brand-blue"
        >
          Coba lagi
        </button>
      </div>
    )
  }
  if (!query.data || query.data.data.length === 0) return null

  const tomorrow = query.data.data.every((j) => wibDate(j.mulai) === addDays(todayWib(), 1))
  return (
    <div role="status" className="flex gap-3 rounded-lg border-l-4 border-brand-gold bg-brand-navy px-4 py-3 text-white shadow-md">
      <span className="mt-0.5 shrink-0 text-brand-gold">
        <BellIcon />
      </span>
      <div>
        <p className="font-semibold">{tomorrow ? 'Pengingat sidang besok' : 'Pengingat sidang hari kerja berikutnya'}</p>
        <ul className="mt-1 space-y-1 text-sm">
          {query.data.data.map((jadwal) => (
            <li key={jadwal.id}>{reminderText(jadwal, peran)}</li>
          ))}
        </ul>
      </div>
    </div>
  )
}