import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { fireEvent, render, screen } from '@testing-library/react'
import { QueryClient, QueryClientProvider } from '@tanstack/react-query'
import { createMemoryRouter } from 'react-router'
import { RouterProvider } from 'react-router/dom'
import { routes } from '@/app/routes'
import { useSession } from '@/store/session'

const fetchMock = vi.fn<typeof fetch>()
const requests: { path: string; type: string | null; body: string }[] = []

function json(status: number, body: unknown) {
  return new Response(JSON.stringify(body), { status, headers: { 'Content-Type': 'application/json' } })
}

function renderAt(path: string) {
  const queryClient = new QueryClient({ defaultOptions: { queries: { retry: false }, mutations: { retry: false } } })
  render(
    <QueryClientProvider client={queryClient}>
      <RouterProvider router={createMemoryRouter(routes, { initialEntries: [path] })} />
    </QueryClientProvider>,
  )
}

beforeEach(() => {
  requests.length = 0
  vi.stubGlobal('fetch', fetchMock)
  fetchMock.mockImplementation((input, init) => {
    requests.push({
      path: new URL(String(input), 'http://localhost').pathname,
      type: new Headers(init?.headers).get('Content-Type'),
      body: String(init?.body),
    })
    return Promise.resolve(json(200, { diproses: 2, berhasil: 1, gagal: [{ baris: 3, alasan: 'pembimbing D99 bukan dosen' }] }))
  })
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

describe('import', () => {
  it('requires a file before sending', async () => {
    renderAt('/impor')
    fireEvent.click(await screen.findByRole('button', { name: 'Impor' }))
    expect(await screen.findByText('Pilih berkas CSV')).toBeTruthy()
    expect(requests).toHaveLength(0)
  })

  it('sends the group CSV as text/csv and shows the per-row report', async () => {
    renderAt('/impor?jenis=kelompok')
    const csv = 'kode_kelompok,nama,pembimbing\nCP-2026-1-07,Kelompok Tujuh,D01\nCP-2026-1-08,Kelompok Delapan,D99\n'
    const file = new File([csv], 'kelompok.csv', { type: 'text/csv' })
    fireEvent.change(await screen.findByLabelText('Berkas CSV'), { target: { files: [file] } })
    fireEvent.click(screen.getByRole('button', { name: 'Impor' }))

    expect(await screen.findByText('pembimbing D99 bukan dosen')).toBeTruthy()
    expect(screen.getByRole('heading', { name: 'Laporan impor kelompok' })).toBeTruthy()
    expect(requests[0]).toEqual({ path: '/api/v1/impor/kelompok', type: 'text/csv', body: csv })
  })
})