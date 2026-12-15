import { useEffect, useId, useRef, useState } from 'react'
import { Link, useLocation } from 'react-router'
import { UserIcon } from '@/components/icons'
import { getSubjectFromToken } from '@/lib/token'
import { useSession } from '@/store/session'
import { ROUTE_CHANGE_PASSWORD } from './guards'
import { ROLE_LABELS } from './menu'

/**
 * Profile button in the header: opens a panel with identity + role,
 * "Ganti sandi", and "Keluar". Closes on outside click, Escape, or navigation.
 * Identity comes from the token's `sub` (label only, decision 2.4).
 */
export function ProfileMenu() {
  const session = useSession((s) => s.session)
  const logout = useSession((s) => s.logout)
  const [open, setOpen] = useState(false)
  const [openedAt, setOpenedAt] = useState<string | null>(null)
  const location = useLocation()
  const rootRef = useRef<HTMLDivElement>(null)
  const buttonRef = useRef<HTMLButtonElement>(null)
  const panelId = useId()

  // Close after navigating (e.g. clicking "Ganti sandi").
  const isOpen = open && openedAt === location.key

  useEffect(() => {
    if (!isOpen) return
    const onPointerDown = (e: PointerEvent) => {
      if (!rootRef.current?.contains(e.target as Node)) setOpen(false)
    }
    const onKeyDown = (e: KeyboardEvent) => {
      if (e.key === 'Escape') {
        setOpen(false)
        buttonRef.current?.focus()
      }
    }
    document.addEventListener('pointerdown', onPointerDown)
    document.addEventListener('keydown', onKeyDown)
    return () => {
      document.removeEventListener('pointerdown', onPointerDown)
      document.removeEventListener('keydown', onKeyDown)
    }
  }, [isOpen])

  if (!session) return null
  const subject = getSubjectFromToken(session.token)
  const role = ROLE_LABELS[session.peran]

  return (
    <div ref={rootRef} className="relative">
      <button
        ref={buttonRef}
        type="button"
        onClick={() => {
          setOpen(!isOpen)
          setOpenedAt(location.key)
        }}
        aria-expanded={isOpen}
        aria-controls={panelId}
        aria-label="Profil"
        className="flex h-10 w-10 items-center justify-center rounded-full border border-slate-300 bg-white text-slate-700 hover:bg-slate-100 focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-brand-blue"
      >
        <UserIcon />
      </button>

      {isOpen && (
        <div
          id={panelId}
          className="absolute right-0 z-20 mt-2 w-56 rounded-lg border border-slate-200 bg-white py-2 text-sm shadow-lg"
        >
          <div className="border-b border-slate-200 px-4 pb-2">
            {subject && <p className="font-semibold text-slate-900">{subject}</p>}
            <p className="text-slate-600">{role}</p>
          </div>
          <ul className="pt-1">
            <li>
              <Link
                to={ROUTE_CHANGE_PASSWORD}
                className="block px-4 py-2 text-slate-800 hover:bg-slate-100 focus-visible:outline-2 focus-visible:-outline-offset-2 focus-visible:outline-brand-blue"
              >
                Ganti sandi
              </Link>
            </li>
            <li>
              <button
                type="button"
                onClick={logout}
                className="block w-full px-4 py-2 text-left text-red-700 hover:bg-red-50 focus-visible:outline-2 focus-visible:-outline-offset-2 focus-visible:outline-brand-blue"
              >
                Keluar
              </button>
            </li>
          </ul>
        </div>
      )}
    </div>
  )
}