import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { fireEvent, render, screen } from '@testing-library/react'
import { QueryClient, QueryClientProvider } from '@tanstack/react-query'
import { createMemoryRouter } from 'react-router'
import { RouterProvider } from 'react-router/dom'
import { useSession, type SessionData } from '@/store/session'
import { routes } from './routes'

const HOUR = 60 * 60 * 1000

function makeSession(overrides: Partial<SessionData> = {}): SessionData {
  return {
    token: 'a.eyJzdWIiOiJEMDEifQ.b', // payload {"sub":"D01"}
    peran: 'dosen',
    kedaluwarsa: new Date(Date.now() + 2 * HOUR).toISOString(),
    wajib_ganti_sandi: false,
    ...overrides,
  }
}

function renderAt(path: string) {
  const router = createMemoryRouter(routes, { initialEntries: [path] })
  const queryClient = new QueryClient({ defaultOptions: { queries: { retry: false } } })
  render(
    <QueryClientProvider client={queryClient}>
      <RouterProvider router={router} />
    </QueryClientProvider>,
  )
  return router
}

beforeEach(() => {
  // Home loads dashboard data; an empty list is enough for these routing tests.
  vi.stubGlobal('fetch', vi.fn(() => Promise.resolve(new Response('{"data":[]}', { headers: { 'Content-Type': 'application/json' } }))))
  sessionStorage.clear()
  useSession.setState({ session: null, endReason: null })
})

afterEach(() => vi.unstubAllGlobals())

describe('router and guards', () => {
  it('redirects logged-out users to login and remembers the original page', async () => {
    const router = renderAt('/tidak-berhak?asal=uji')
    expect(await screen.findByRole('heading', { name: 'Masuk' })).toBeTruthy()
    expect(router.state.location.pathname).toBe('/auth/masuk')
    expect(router.state.location.state).toEqual({ from: '/tidak-berhak?asal=uji' })
  })

  it('shows the 404 page for unknown routes', async () => {
    renderAt('/does-not-exist')
    expect(await screen.findByRole('heading', { name: 'Halaman tidak ditemukan' })).toBeTruthy()
  })

  it('shows home, identity, and the role-specific menu', async () => {
    useSession.setState({ session: makeSession() })
    renderAt('/')
    expect(await screen.findByRole('heading', { name: 'Beranda' })).toBeTruthy()
    expect(screen.getByRole('link', { name: 'Waktu luang saya' })).toBeTruthy()
    expect(screen.queryByRole('link', { name: 'Kalender' })).toBeNull()

    // Identity, role, change password, and logout live in the profile menu.
    expect(screen.queryByText('D01')).toBeNull()
    fireEvent.click(screen.getByRole('button', { name: 'Profil' }))
    expect(screen.getByText('D01').parentElement?.textContent).toBe('D01Dosen')
    expect(screen.getByRole('link', { name: 'Ganti sandi' })).toBeTruthy()
    fireEvent.click(screen.getByRole('button', { name: 'Keluar' }))
    expect(await screen.findByRole('heading', { name: 'Masuk' })).toBeTruthy()
    expect(useSession.getState().session).toBeNull()
  })

  it('redirects to change password while wajib_ganti_sandi is true', async () => {
    useSession.setState({ session: makeSession({ wajib_ganti_sandi: true }) })
    const router = renderAt('/')
    expect(await screen.findByRole('heading', { name: 'Ganti kata sandi' })).toBeTruthy()
    expect(router.state.location.pathname).toBe('/auth/ganti-sandi')
  })

  it('ends an expired session and tells the user', async () => {
    useSession.setState({ session: makeSession({ kedaluwarsa: new Date(Date.now() - 1000).toISOString() }) })
    renderAt('/')
    expect(await screen.findByText('Sesi Anda berakhir. Silakan masuk kembali.')).toBeTruthy()
    expect(useSession.getState().session).toBeNull()
  })

  it('sends logged-in users from the login page to home', async () => {
    useSession.setState({ session: makeSession() })
    renderAt('/auth/masuk')
    expect(await screen.findByRole('heading', { name: 'Beranda' })).toBeTruthy()
  })
})