import { useEffect } from 'react'
import { isSessionValid, useSession } from '@/store/session'

/**
 * Ends the session once `kedaluwarsa` passes (decision 2.4): checked when the
 * app opens, scheduled with a timer until the expiry time, and re-checked when
 * the tab becomes visible again (timers can be delayed while a laptop sleeps).
 */
export function useSessionWatcher(): void {
  const expiresAt = useSession((s) => s.session?.kedaluwarsa)

  useEffect(() => {
    if (!expiresAt) return

    const check = () => {
      const { session, expire } = useSession.getState()
      if (session && !isSessionValid(session)) expire()
    }

    check()
    const remaining = Date.parse(expiresAt) - Date.now()
    // +1 s so the check runs safely after the expiry instant.
    const timer = remaining > 0 ? window.setTimeout(check, remaining + 1000) : undefined

    const onVisibilityChange = () => {
      if (document.visibilityState === 'visible') check()
    }
    document.addEventListener('visibilitychange', onVisibilityChange)

    return () => {
      if (timer !== undefined) window.clearTimeout(timer)
      document.removeEventListener('visibilitychange', onVisibilityChange)
    }
  }, [expiresAt])
}