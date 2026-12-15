import { useQuery } from '@tanstack/react-query'
import { Link } from 'react-router'
import { listUnscheduledGroups } from '@/api/groups'
import { queryKeys } from '@/api/query-keys'
import { listSchedules } from '@/api/schedules'
import { todayWib } from '@/lib/datetime'

const SHORTCUTS = [
  { to: '/jadwal/baru', label: 'Jadwalkan', description: 'Susun jadwal sidang untuk satu kelompok' },
  { to: '/jadwal', label: 'Kalender', description: 'Lihat, pindahkan, atau batalkan jadwal' },
  { to: '/impor', label: 'Impor', description: 'Impor dosen, mahasiswa, kelompok, dan ruang' },
  { to: '/ruang', label: 'Ruang', description: 'Kelola ruang dan ketersediaannya' },
  { to: '/jenis-sidang', label: 'Jenis sidang', description: 'Atur jendela tanggal, durasi, dan ukuran panel' },
]

function StatCard({ label, value, to }: { label: string; value: number | undefined; to: string }) {
  return (
    <Link
      to={to}
      className="rounded-lg border border-slate-200 bg-white p-4 hover:border-brand-sky focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-brand-blue"
    >
      <p className="text-sm text-slate-700">{label}</p>
      <p className="mt-1 text-3xl font-semibold text-brand-navy">{value ?? '–'}</p>
    </Link>
  )
}

export function CoordinatorHome() {
  const today = todayWib()
  const countParams = { halaman: 1, per_halaman: 1 }
  const proposal = useQuery({
    queryKey: queryKeys.unscheduledGroups({ jenis: 'proposal', ...countParams }),
    queryFn: ({ signal }) => listUnscheduledGroups({ jenis: 'proposal', ...countParams }, signal),
  })
  const akhir = useQuery({
    queryKey: queryKeys.unscheduledGroups({ jenis: 'akhir', ...countParams }),
    queryFn: ({ signal }) => listUnscheduledGroups({ jenis: 'akhir', ...countParams }, signal),
  })
  const todayParams = { tanggal: today, status: 'terjadwal' as const, ...countParams }
  const todays = useQuery({
    queryKey: queryKeys.scheduleList(todayParams),
    queryFn: ({ signal }) => listSchedules(todayParams, signal),
  })
  const failed = proposal.isError || akhir.isError || todays.isError

  return (
    <>
      <div>
        <h2 className="font-semibold text-brand-navy">Ringkasan</h2>
        <div className="mt-3 grid gap-4 sm:grid-cols-3">
          <StatCard label="Belum terjadwal (proposal)" value={proposal.data?.total} to="/kelompok/belum-terjadwal?jenis=proposal" />
          <StatCard label="Belum terjadwal (akhir)" value={akhir.data?.total} to="/kelompok/belum-terjadwal?jenis=akhir" />
          <StatCard label="Sidang hari ini" value={todays.data?.total} to="/jadwal" />
        </div>
        {failed && (
          <p role="alert" className="mt-2 text-sm text-red-800">
            Sebagian ringkasan tidak dapat dimuat.
          </p>
        )}
      </div>

      <div>
        <h2 className="font-semibold text-brand-navy">Menu cepat</h2>
        <ul className="mt-3 grid gap-4 sm:grid-cols-2 lg:grid-cols-3">
          {SHORTCUTS.map((s) => (
            <li key={s.to}>
              <Link
                to={s.to}
                className="block h-full rounded-lg border border-slate-200 bg-white p-4 hover:border-brand-sky hover:bg-brand-sky-light focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-brand-blue"
              >
                <p className="font-medium text-brand-navy">{s.label}</p>
                <p className="mt-1 text-sm text-slate-700">{s.description}</p>
              </Link>
            </li>
          ))}
        </ul>
      </div>
    </>
  )
}