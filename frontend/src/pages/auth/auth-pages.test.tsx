import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { fireEvent, render, screen, waitFor } from '@testing-library/react'
import { QueryClient, QueryClientProvider } from '@tanstack/react-query'
import { createMemoryRouter } from 'react-router'
import { RouterProvider } from 'react-router/dom'
import { routes } from '@/app/routes'
import { useSession, type SessionData } from '@/store/session'

const HOUR = 60 * 60 * 1000
const fetchMock = vi.fn<typeof fetch>()

function jsonResponse(status: number, body: unknown, headers: Record<string, string> = {}) {
  return new Response(JSON.stringify(body), { status, headers: { 'Content-Type': 'application/json', ...headers } })
}

function errorResponse(status: number, kode: string, pesan: string, detail?: Record<string, unknown>) {
  return jsonResponse(status, { error: { kode, pesan, ...(detail ? { detail } : {}) } })
}

function tokenBody(overrides: Record<string, unknown> = {}) {
  return {
    token: 'a.eyJzdWIiOiJEMDEifQ.b', // payload {"sub":"D01"}
    kedaluwarsa: new Date(Date.now() + 2 * HOUR).toISOString(),
    peran: 'dosen',
    wajib_ganti_sandi: false,
    ...overrides,
  }
}

function makeSession(overrides: Partial<SessionData> = {}): SessionData {
  return {
    token: 'a.eyJzdWIiOiJEMDEifQ.b',
    peran: 'dosen',
    kedaluwarsa: new Date(Date.now() + 2 * HOUR).toISOString(),
    wajib_ganti_sandi: false,
    ...overrides,
  }
}

function renderAt(path: string, state?: unknown) {
  const router = createMemoryRouter(routes, { initialEntries: [{ pathname: path, state }] })
  const queryClient = new QueryClient({ defaultOptions: { queries: { retry: false } } })
  render(
    <QueryClientProvider client={queryClient}>
      <RouterProvider router={router} />
    </QueryClientProvider>,
  )
  return router
}

function type(label: string, value: string) {
  fireEvent.change(screen.getByLabelText(label), { target: { value } })
}

beforeEach(() => {
  vi.stubGlobal('fetch', fetchMock)
  sessionStorage.clear()
  useSession.setState({ session: null, endReason: null })
})

afterEach(() => {
  fetchMock.mockReset()
  vi.unstubAllGlobals()
})

describe('login page', () => {
  it('validates required fields without calling the server', async () => {
    renderAt('/auth/masuk')
    fireEvent.click(await screen.findByRole('button', { name: 'Masuk' }))
    expect(await screen.findAllByText('Wajib diisi')).toHaveLength(2)
    expect(fetchMock).not.toHaveBeenCalled()
  })

  it('logs in, stores the session, and returns to the original page', async () => {
    fetchMock.mockResolvedValue(jsonResponse(200, tokenBody()))
    const router = renderAt('/auth/masuk', { from: '/tidak-berhak' })
    type('Identitas', '  D01  ')
    type('Kata sandi', 'rahasia-123')
    fireEvent.click(screen.getByRole('button', { name: 'Masuk' }))

    expect(await screen.findByRole('heading', { name: 'Anda tidak berhak' })).toBeTruthy()
    expect(router.state.location.pathname).toBe('/tidak-berhak')
    expect(useSession.getState().session?.peran).toBe('dosen')

    const [url, init] = fetchMock.mock.calls[0]
    expect(String(url)).toBe('/api/v1/auth/masuk')
    expect(JSON.parse(String(init?.body))).toEqual({ identitas: 'D01', kata_sandi: 'rahasia-123' })
    expect(new Headers(init?.headers).has('Authorization')).toBe(false)
  })

  it('goes to change password when wajib_ganti_sandi is true', async () => {
    fetchMock.mockResolvedValue(jsonResponse(200, tokenBody({ wajib_ganti_sandi: true })))
    const router = renderAt('/auth/masuk')
    type('Identitas', 'D01')
    type('Kata sandi', 'sandi-awal')
    fireEvent.click(screen.getByRole('button', { name: 'Masuk' }))

    expect(await screen.findByText('Anda harus mengganti kata sandi sebelum melanjutkan.')).toBeTruthy()
    expect(router.state.location.pathname).toBe('/auth/ganti-sandi')
  })

  it('shows wrong credentials on the form and stays on login (401)', async () => {
    fetchMock.mockResolvedValue(errorResponse(401, 'TIDAK_TERAUTENTIKASI', 'Identitas atau kata sandi salah'))
    const router = renderAt('/auth/masuk')
    type('Identitas', 'D01')
    type('Kata sandi', 'salah-123')
    fireEvent.click(screen.getByRole('button', { name: 'Masuk' }))

    expect((await screen.findByRole('alert')).textContent).toBe('Identitas atau kata sandi salah')
    expect(router.state.location.pathname).toBe('/auth/masuk')
    expect(useSession.getState().session).toBeNull()
    expect((screen.getByLabelText('Identitas') as HTMLInputElement).value).toBe('D01')
  })

  it('disables the button with a countdown after too many attempts (429, retry_after from body)', async () => {
    fetchMock.mockResolvedValue(
      errorResponse(429, 'TERLALU_BANYAK_PERMINTAAN', 'Coba lagi nanti', { retry_after: 30 }),
    )
    renderAt('/auth/masuk')
    type('Identitas', 'D01')
    type('Kata sandi', 'salah-123')
    fireEvent.click(screen.getByRole('button', { name: 'Masuk' }))

    const button = await screen.findByRole('button', { name: 'Coba lagi dalam 30 detik' })
    expect((button as HTMLButtonElement).disabled).toBe(true)
    expect(screen.getByRole('alert').textContent).toBe('Coba lagi nanti')
  })

  it('shows a network error without crashing', async () => {
    fetchMock.mockRejectedValue(new TypeError('Failed to fetch'))
    renderAt('/auth/masuk')
    type('Identitas', 'D01')
    type('Kata sandi', 'rahasia-123')
    fireEvent.click(screen.getByRole('button', { name: 'Masuk' }))

    expect((await screen.findByRole('alert')).textContent).toBe('Tidak dapat terhubung ke server')
    expect((screen.getByRole('button', { name: 'Masuk' }) as HTMLButtonElement).disabled).toBe(false)
  })
})

describe('change password page', () => {
  it('rejects a new password shorter than 8 bytes or equal to the old one', async () => {
    useSession.setState({ session: makeSession({ wajib_ganti_sandi: true }) })
    renderAt('/auth/ganti-sandi')
    type('Kata sandi lama', 'sandi-awal')
    type('Kata sandi baru', 'pendek')
    fireEvent.click(await screen.findByRole('button', { name: 'Simpan' }))
    expect(await screen.findByText('Minimal 8 karakter')).toBeTruthy()

    type('Kata sandi baru', 'sandi-awal')
    fireEvent.click(screen.getByRole('button', { name: 'Simpan' }))
    expect(await screen.findByText('Tidak boleh sama dengan kata sandi lama atau kata sandi awal')).toBeTruthy()
    expect(fetchMock).not.toHaveBeenCalled()
  })

  it('shows a wrong old password on its field (422)', async () => {
    useSession.setState({ session: makeSession({ wajib_ganti_sandi: true }) })
    fetchMock.mockResolvedValue(
      errorResponse(422, 'VALIDASI_GAGAL', 'Masukan tidak valid', { kata_sandi_lama: 'salah' }),
    )
    renderAt('/auth/ganti-sandi')
    type('Kata sandi lama', 'keliru-123')
    type('Kata sandi baru', 'sandi-baru-123')
    fireEvent.click(await screen.findByRole('button', { name: 'Simpan' }))

    expect(await screen.findByText('Salah')).toBeTruthy()
    expect(screen.queryByRole('alert')).toBeNull()
  })

  it('clears the flag and goes home after 204', async () => {
    useSession.setState({ session: makeSession({ wajib_ganti_sandi: true }) })
    fetchMock.mockResolvedValue(new Response(null, { status: 204 }))
    const router = renderAt('/auth/ganti-sandi')
    type('Kata sandi lama', 'sandi-awal')
    type('Kata sandi baru', 'sandi-baru-123')
    fireEvent.click(await screen.findByRole('button', { name: 'Simpan' }))

    expect(await screen.findByRole('heading', { name: 'Beranda' })).toBeTruthy()
    expect(router.state.location.pathname).toBe('/')
    expect(useSession.getState().session?.wajib_ganti_sandi).toBe(false)
    const [, init] = fetchMock.mock.calls[0]
    expect(new Headers(init?.headers).get('Authorization')).toBe('Bearer a.eyJzdWIiOiJEMDEifQ.b')
  })

  it('shows and hides the password', async () => {
    renderAt('/auth/masuk')
    const input = (await screen.findByLabelText('Kata sandi')) as HTMLInputElement
    expect(input.type).toBe('password')
    fireEvent.click(screen.getByRole('button', { name: 'Tampilkan kata sandi' }))
    expect(input.type).toBe('text')
    fireEvent.click(screen.getByRole('button', { name: 'Sembunyikan kata sandi' }))
    expect(input.type).toBe('password')
  })

  it('goes back home when a voluntary change is cancelled', async () => {
    useSession.setState({ session: makeSession() })
    const router = renderAt('/auth/ganti-sandi')
    fireEvent.click(await screen.findByRole('button', { name: 'Kembali ke beranda' }))

    expect(await screen.findByRole('heading', { name: 'Beranda' })).toBeTruthy()
    expect(router.state.location.pathname).toBe('/')
    expect(useSession.getState().session).not.toBeNull()
    // Home loads its dashboard, but the password is never sent.
    expect(fetchMock.mock.calls.some(([url]) => String(url).includes('/auth/ganti-sandi'))).toBe(false)
  })

  it('logs out when a mandatory change is cancelled', async () => {
    useSession.setState({ session: makeSession({ wajib_ganti_sandi: true }) })
    const router = renderAt('/auth/ganti-sandi')
    fireEvent.click(await screen.findByRole('button', { name: 'Kembali ke halaman masuk' }))

    await waitFor(() => expect(router.state.location.pathname).toBe('/auth/masuk'))
    expect(useSession.getState().session).toBeNull()
    expect(router.state.location.state).toBeNull()
  })
})