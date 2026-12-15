import { useSession } from '@/store/session'
import { CoordinatorHome } from './home/CoordinatorHome'
import { LecturerHome } from './home/LecturerHome'
import { StudentHome } from './home/StudentHome'

/** Home page after login: a per-role summary of what needs attention. Mitra has no features. */
export function Home() {
  const role = useSession((s) => s.session?.peran)
  if (!role) return null

  return (
    <section aria-labelledby="home-title" className="space-y-6">
      <h1 id="home-title" className="text-2xl font-semibold">
        Beranda
      </h1>
      {role === 'koordinator' && <CoordinatorHome />}
      {role === 'dosen' && <LecturerHome />}
      {role === 'mahasiswa' && <StudentHome />}
      {role === 'mitra' && <p className="text-slate-700">Belum ada fitur penjadwalan untuk peran mitra.</p>}
    </section>
  )
}