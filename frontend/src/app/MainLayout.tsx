import { useState } from 'react'
import { NavLink, Outlet, useLocation } from 'react-router'
import { Brand } from '@/components/Brand'
import { CloseIcon, MenuIcon } from '@/components/icons'
import { useSession } from '@/store/session'
import { MENU_BY_ROLE, type MenuItem } from './menu'
import { ProfileMenu } from './ProfileMenu'

const linkClass = ({ isActive }: { isActive: boolean }) =>
  [
    'block rounded px-3 py-2 text-sm whitespace-nowrap focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-brand-blue',
    isActive ? 'bg-brand-navy font-medium text-white' : 'text-slate-700 hover:bg-brand-sky-light hover:text-brand-navy',
  ].join(' ')

function MenuLinks({ items, vertical }: { items: readonly MenuItem[]; vertical?: boolean }) {
  return (
    <ul className={vertical ? 'flex flex-col gap-1' : 'flex items-center gap-1'}>
      {items.map((item) => (
        <li key={item.to}>
          <NavLink to={item.to} end className={linkClass}>
            {item.label}
          </NavLink>
        </li>
      ))}
    </ul>
  )
}

/**
 * Shared layout for every route after login (nested routes, FE-03).
 * One header row (wireframe): logo + name, menu, profile. Below the xl
 * breakpoint the menu moves behind a ☰ button so it fits from 360 px (FE-10).
 */
export function MainLayout() {
  const session = useSession((s) => s.session)
  const location = useLocation()
  const [mobileOpenAt, setMobileOpenAt] = useState<string | null>(null)

  // RequireAuth guarantees a session; this check only narrows the type.
  if (!session) return null

  const menu = MENU_BY_ROLE[session.peran]
  // The mobile menu closes after navigating to another page.
  const mobileOpen = mobileOpenAt === location.key

  return (
    <div className="min-h-dvh bg-slate-50 text-slate-900">
      <header className="border-b border-slate-200 bg-white">
        <div className="mx-auto flex max-w-7xl items-center justify-between gap-4 px-4 py-2">
          <Brand linkHome />

          {menu.length > 0 && (
            <nav aria-label="Menu utama" className="hidden flex-1 justify-center xl:flex">
              <MenuLinks items={menu} />
            </nav>
          )}

          <div className="flex items-center gap-2">
            <ProfileMenu />
            {menu.length > 0 && (
              <button
                type="button"
                onClick={() => setMobileOpenAt(mobileOpen ? null : location.key)}
                aria-expanded={mobileOpen}
                aria-controls="mobile-menu"
                aria-label={mobileOpen ? 'Tutup menu' : 'Buka menu'}
                className="flex h-10 w-10 items-center justify-center rounded border border-slate-300 text-slate-700 hover:bg-slate-100 focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-brand-blue xl:hidden"
              >
                {mobileOpen ? <CloseIcon /> : <MenuIcon />}
              </button>
            )}
          </div>
        </div>

        {mobileOpen && (
          <nav id="mobile-menu" aria-label="Menu utama" className="border-t border-slate-200 px-4 py-2 xl:hidden">
            <MenuLinks items={menu} vertical />
          </nav>
        )}
      </header>

      <main className="mx-auto max-w-7xl px-4 py-6">
        <Outlet />
      </main>
    </div>
  )
}