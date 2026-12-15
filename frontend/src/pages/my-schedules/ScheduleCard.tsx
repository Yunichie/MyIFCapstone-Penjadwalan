import type { Jadwal, KodeJenis } from '@/api/types'
import { formatDate, formatTime } from '@/lib/datetime'
import { JENIS_LABELS } from '@/lib/defense'

export function ScheduleCard({ jadwal }: { jadwal: Jadwal }) {
  const rows = [
    ['Tanggal', formatDate(jadwal.mulai)],
    ['Waktu', `${formatTime(jadwal.mulai)}–${formatTime(jadwal.selesai)} WIB`],
    ['Ruang', jadwal.kode_ruang],
    ['Penguji', jadwal.panel.join(', ')],
  ]
  return (
    <article className="rounded-lg border border-slate-300 bg-white p-4">
      <h2 className="font-semibold text-brand-navy">
        Sidang {JENIS_LABELS[jadwal.jenis].toLowerCase()} · {jadwal.kode_kelompok}
      </h2>
      <dl className="mt-3 grid grid-cols-[6rem_1fr] gap-y-1 text-sm">
        {rows.map(([label, value]) => (
          <div key={label} className="contents">
            <dt className="text-slate-600">{label}</dt>
            <dd>{value}</dd>
          </div>
        ))}
      </dl>
    </article>
  )
}

export function UnscheduledCard({ jenis }: { jenis: KodeJenis }) {
  return (
    <article className="rounded-lg border border-dashed border-slate-300 bg-white p-4">
      <h2 className="font-semibold text-brand-navy">Sidang {JENIS_LABELS[jenis].toLowerCase()}</h2>
      <p className="mt-3 text-sm text-slate-700">Belum dijadwalkan.</p>
    </article>
  )
}