import { QueryClient } from '@tanstack/react-query'
import { useSession } from '@/store/session'

// No automatic retries: every page shows "Coba lagi", and POST /jadwal must never be resent on its own.
export const queryClient = new QueryClient({
  defaultOptions: {
    queries: { retry: false },
    mutations: { retry: false },
  },
})

// Cached data belongs to the user who fetched it.
useSession.subscribe((state, prev) => {
  if (prev.session && !state.session) queryClient.clear()
})