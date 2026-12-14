import { useEffect } from 'react'
import { Outlet, useNavigate } from 'react-router'
import { setForbiddenHandler } from '@/api/client'
import { useSessionWatcher } from '@/hooks/useSessionWatcher'
import { ROUTE_FORBIDDEN } from './guards'

/**
 * Root route: watches session expiry and registers the API client's
 * 403 DILARANG handler (go to the "Anda tidak berhak" page, no partial data).
 * The client turns 401 and 403 GANTI_SANDI_WAJIB into session store changes,
 * and the guards do the redirecting.
 */
export function Root() {
  useSessionWatcher()
  const navigate = useNavigate()

  useEffect(() => {
    setForbiddenHandler(() => {
      void navigate(ROUTE_FORBIDDEN, { replace: true })
    })
    return () => setForbiddenHandler(null)
  }, [navigate])

  return <Outlet />
}