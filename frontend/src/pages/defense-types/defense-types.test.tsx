import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { fireEvent, render, screen, within } from '@testing-library/react'
import { QueryClient, QueryClientProvider } from '@tanstack/react-query'
import { createMemoryRouter } from 'react-router'
import { RouterProvider } from 'react-router/dom'
import { routes } from '@/app/routes'
import { useSession } from '@/store/session'

const fetchMock = vi.fn<typeof fetch>()

function json(status: number, body: unknown) {
  return new Response(JSON.stringify(body), { status, headers: { 'Content-Type': 'application/json' } })
}

const proposal = {
  kode: 'proposal',
  jendela_mulai: '2026-12-07',
  jendela_selesai: '2026-12-18',
  durasi_menit: 30,
  panel_min: 2,
  panel_maks: 3,
}

beforeEach(() => {
  vi.stubGlobal('fetch', fetchMock)
  fetchMock.mockImplementation((_input, init) =>
    Promise.resolve(
      init?.method === 'PUT'
        ? json(409, { error: { kode: 'JENIS_SUDAH_DIPAKAI', pesan: 'Durasi tidak bisa diubah karena sudah ada jadwal' } })
        : json(200, { data: [proposal] }),
    ),
  )
  useSession.setState({
    session: {
      token: 'a.eyJzdWIiOiJLT08ifQ.b',
      peran: 'koordinator',
      kedaluwarsa: new Date(Date.now() + 3_600_000).toISOString(),
      wajib_ganti_sandi: false,
    },
    endReason: null,
  })
})

afterEach(() => {
  fetchMock.mockReset()
  vi.unstubAllGlobals()
})

describe('defense types', () => {
  it('on 409 JENIS_SUDAH_DIPAKAI resets the duration and shows the message on the field', async () => {
    const queryClient = new QueryClient({ defaultOptions: { queries: { retry: false }, mutations: { retry: false } } })
    render(
      <QueryClientProvider client={queryClient}>
        <RouterProvider router={createMemoryRouter(routes, { initialEntries: ['/jenis-sidang'] })} />
      </QueryClientProvider>,
    )
    const form = await screen.findByRole('form', { name: 'Sidang proposal' })
    const duration = within(form).getByLabelText('Durasi') as HTMLSelectElement
    fireEvent.change(duration, { target: { value: '60' } })
    fireEvent.change(within(form).getByLabelText('Panel maksimal'), { target: { value: '4' } })
    fireEvent.click(within(form).getByRole('button', { name: 'Simpan' }))

    expect(await within(form).findByText('Durasi tidak bisa diubah karena sudah ada jadwal')).toBeTruthy()
    expect(duration.value).toBe('30')
    expect((within(form).getByLabelText('Panel maksimal') as HTMLInputElement).value).toBe('4')
  })
})