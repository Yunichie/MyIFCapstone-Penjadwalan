import { Navigate, Outlet, useLocation } from 'react-router'
import type { Peran } from '@/api/types'
import { isSessionValid, useSession } from '@/store/session'

export const ROUTE_LOGIN = '/auth/masuk'
export const ROUTE_CHANGE_PASSWORD = '/auth/ganti-sandi'
export const ROUTE_FORBIDDEN = '/tidak-berhak'

/** Navigation state passed to the login page: the page to return to after login. */
export interface LoginLocationState {
  from?: string
}

/**
 * Protected route (FE-03): requires a session that has not expired.
 * While wajib_ganti_sandi is true, every route redirects to change password
 * (the server also answers 403 GANTI_SANDI_WAJIB for other endpoints).
 */
export function RequireAuth() {
  const session = useSession((s) => s.session)
  const endReason = useSession((s) => s.endReason)
  const location = useLocation()

  if (!isSessionValid(session)) {
    const state: LoginLocationState | undefined =
      endReason === 'logout' ? undefined : { from: `${location.pathname}${location.search}` }
    return <Navigate to={ROUTE_LOGIN} replace state={state} />
  }

  if (session.wajib_ganti_sandi && location.pathname !== ROUTE_CHANGE_PASSWORD) {
    return <Navigate to={ROUTE_CHANGE_PASSWORD} replace />
  }

  return <Outlet />
}

/** Routes only for logged-out users (login page). Logged-in users go to the home page. */
export function GuestOnly() {
  const session = useSession((s) => s.session)
  if (isSessionValid(session)) return <Navigate to="/" replace />
  return <Outlet />
}

/** Restricts a group of routes to certain roles (FE-04). Role comes from the login response. */
export function RequireRole({ roles }: { roles: readonly Peran[] }) {
  const role = useSession((s) => s.session?.peran)
  if (!role || !roles.includes(role)) {
    return <Navigate to={ROUTE_FORBIDDEN} replace />
  }
  return <Outlet />
}