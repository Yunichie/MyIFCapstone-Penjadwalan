import { ROLE_LABELS } from '@/app/menu'
import { useSession } from '@/store/session'

/** Home page after login. Mitra only gets this page (no features). */
export function Home() {
  const role = useSession((s) => s.session?.peran)
  if (!role) return null

  return (
    <section aria-labelledby="home-title">
      <h1 id="home-title" className="text-2xl font-semibold">
        Beranda
      </h1>
      <p className="mt-2 text-slate-700">
        Anda masuk sebagai <strong>{ROLE_LABELS[role]}</strong>.
        {role === 'mitra' ? ' Belum ada fitur penjadwalan untuk peran mitra.' : ' Pilih menu di atas untuk mulai.'}
      </p>
    </section>
  )
}