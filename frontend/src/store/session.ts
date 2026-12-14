// Session store (decision 2.4): Zustand persisted to sessionStorage.
// A refresh keeps the user logged in; closing the tab clears the session.
import { create } from 'zustand'
import { createJSONStorage, persist } from 'zustand/middleware'
import type { Peran, Token } from '@/api/types'

/** Exactly the four fields from the POST /auth/masuk response (contract names). */
export interface SessionData {
  token: string
  peran: Peran
  kedaluwarsa: string
  wajib_ganti_sandi: boolean
}

/**
 * Why the last session ended (not persisted):
 * - 'expired': 401 from the server or token past `kedaluwarsa` → the login page shows
 *   "sesi berakhir" and returns to the original page after logging in;
 * - 'logout': the user clicked Keluar → no return to the original page.
 */
export type EndReason = 'expired' | 'logout' | null

interface SessionState {
  session: SessionData | null
  endReason: EndReason
  login: (token: Token) => void
  logout: () => void
  expire: () => void
  markMustChangePassword: () => void
  clearMustChangePassword: () => void
}

export const useSession = create<SessionState>()(
  persist(
    (set) => ({
      session: null,
      endReason: null,
      login: (t) =>
        set({
          session: {
            token: t.token,
            peran: t.peran,
            kedaluwarsa: t.kedaluwarsa,
            wajib_ganti_sandi: t.wajib_ganti_sandi,
          },
          endReason: null,
        }),
      logout: () => set({ session: null, endReason: 'logout' }),
      expire: () => set((s) => (s.session ? { session: null, endReason: 'expired' } : s)),
      markMustChangePassword: () =>
        set((s) =>
          s.session && !s.session.wajib_ganti_sandi ? { session: { ...s.session, wajib_ganti_sandi: true } } : s,
        ),
      clearMustChangePassword: () =>
        set((s) => (s.session ? { session: { ...s.session, wajib_ganti_sandi: false } } : s)),
    }),
    {
      name: 'myif-capstone-session',
      storage: createJSONStorage(() => sessionStorage),
      partialize: (s) => ({ session: s.session }),
    },
  ),
)

/** True when a session exists and `kedaluwarsa` has not passed. An unparseable date counts as expired. */
export function isSessionValid(session: SessionData | null, now: number = Date.now()): session is SessionData {
  if (!session) return false
  const expiresAt = Date.parse(session.kedaluwarsa)
  return Number.isFinite(expiresAt) && expiresAt > now
}