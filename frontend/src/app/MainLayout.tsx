import { Link, NavLink, Outlet } from 'react-router'
import { getSubjectFromToken } from '@/lib/token'
import { useSession } from '@/store/session'
import { MENU_BY_ROLE, ROLE_LABELS } from './menu'

/** Shared layout for every route after login (nested routes, FE-03). */
export function MainLayout() {
  const session = useSession((s) => s.session)
  const logout = useSession((s) => s.logout)

  // RequireAuth guarantees a session; this check only narrows the type.
  if (!session) return null

  const subject = getSubjectFromToken(session.token)
  const menu = MENU_BY_ROLE[session.peran]

  return (
    <div className="min-h-dvh bg-slate-50 text-slate-900">
      <header className="border-b border-slate-200 bg-white">
        <div className="mx-auto flex max-w-6xl flex-wrap items-center justify-between gap-3 px-4 py-3">
          <Link
            to="/"
            className="text-lg font-semibold text-slate-900 focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-blue-700"
          >
            MyIF Capstone
          </Link>
          <div className="flex items-center gap-3 text-sm">
            <span className="text-slate-700">
              {subject && <span className="font-medium">{subject}</span>}
              {subject && ' · '}
              {ROLE_LABELS[session.peran]}
            </span>
            <button
              type="button"
              onClick={logout}
              className="rounded border border-slate-300 px-3 py-1.5 font-medium text-slate-800 hover:bg-slate-100 focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-blue-700"
            >
              Keluar
            </button>
          </div>
        </div>

        {menu.length > 0 && (
          <nav aria-label="Menu utama" className="mx-auto max-w-6xl px-4 pb-2">
            <ul className="flex flex-wrap gap-1">
              {menu.map((item) => (
                <li key={item.to}>
                  <NavLink
                    to={item.to}
                    end
                    className={({ isActive }) =>
                      [
                        'block rounded px-3 py-1.5 text-sm focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-blue-700',
                        isActive ? 'bg-blue-700 font-medium text-white' : 'text-slate-700 hover:bg-slate-100',
                      ].join(' ')
                    }
                  >
                    {item.label}
                  </NavLink>
                </li>
              ))}
            </ul>
          </nav>
        )}
      </header>

      <main className="mx-auto max-w-6xl px-4 py-6">
        <Outlet />
      </main>
    </div>
  )
}