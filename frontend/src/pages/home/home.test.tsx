import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { render, screen } from '@testing-library/react'
import { QueryClient, QueryClientProvider } from '@tanstack/react-query'
import { createMemoryRouter } from 'react-router'
import { RouterProvider } from 'react-router/dom'
import type { Peran } from '@/api/types'
import { routes } from '@/app/routes'
import { useSession } from '@/store/session'

const fetchMock = vi.fn<typeof fetch>()

function json(body: unknown) {
  return Promise.resolve(new Response(JSON.stringify(body), { headers: { 'Content-Type': 'application/json' } }))
}

const schedule = {
  id: 12,
  kode_kelompok: 'CP-2026-1-03',
  nama_kelompok: 'Kelompok Tiga',
  jenis: 'proposal',
  kode_ruang: 'R-101',
  mulai: '2026-12-08T09:00:00+07:00',
  selesai: '2026-12-08T09:30:00+07:00',
  panel: ['D01', 'D04'],
  status: 'terjadwal',
  dibuat_pada: '2026-12-01T10:00:00+07:00',
  diubah_pada: '2026-12-01T10:00:00+07:00',
}

function routeFetch(input: RequestInfo | URL): Promise<Response> {
  const url = new URL(String(input), 'http://localhost')
  const jenis = url.searchParams.get('jenis')
  switch (url.pathname) {
    case '/api/v1/kelompok/belum-terjadwal':
      return json({ data: [], halaman: 1, per_halaman: 1, total: jenis === 'proposal' ? 7 : 16 })
    case '/api/v1/jadwal':
      return json({ data: [], halaman: 1, per_halaman: 1, total: 3 })
    case '/api/v1/ketersediaan/saya':
      return json({ kode_dosen: 'D01', jenis, blok: jenis === 'akhir' ? [] : [{ mulai: schedule.mulai, selesai: schedule.selesai }] })
    case '/api/v1/kelompok/saya/ketersediaan/proposal':
    case '/api/v1/kelompok/saya/ketersediaan/akhir':
      return json({ kode_kelompok: 'CP-2026-1-03', jenis: url.pathname.split('/').pop(), blok: [] })
    case '/api/v1/jadwal/saya':
      return json({ data: [schedule] })
    default:
      return json({ data: [] })
  }
}

function renderHome(peran: Peran) {
  useSession.setState({
    session: {
      token: 'a.eyJzdWIiOiJEMDEifQ.b',
      peran,
      kedaluwarsa: new Date(Date.now() + 3_600_000).toISOString(),
      wajib_ganti_sandi: false,
    },
    endReason: null,
  })
  const queryClient = new QueryClient({ defaultOptions: { queries: { retry: false } } })
  render(
    <QueryClientProvider client={queryClient}>
      <RouterProvider router={createMemoryRouter(routes, { initialEntries: ['/'] })} />
    </QueryClientProvider>,
  )
}

beforeEach(() => {
  vi.useFakeTimers({ toFake: ['Date'] })
  vi.setSystemTime(new Date('2026-12-07T10:00:00+07:00'))
  vi.stubGlobal('fetch', fetchMock)
  fetchMock.mockImplementation(routeFetch)
})

afterEach(() => {
  fetchMock.mockReset()
  vi.unstubAllGlobals()
  vi.useRealTimers()
})

describe('home dashboard', () => {
  it('shows coordinator counts and shortcuts', async () => {
    renderHome('koordinator')
    expect((await screen.findByRole('link', { name: /Belum terjadwal \(proposal\)\s*7/ })).getAttribute('href')).toBe(
      '/kelompok/belum-terjadwal?jenis=proposal',
    )
    expect(await screen.findByRole('link', { name: /Belum terjadwal \(akhir\)\s*16/ })).toBeTruthy()
    expect(await screen.findByRole('link', { name: /Sidang hari ini\s*3/ })).toBeTruthy()
    expect(screen.getByRole('link', { name: /Impor dosen, mahasiswa/ }).getAttribute('href')).toBe('/impor')
  })

  it('warns a lecturer about a defense type without free time and lists upcoming defenses', async () => {
    renderHome('dosen')
    expect(await screen.findByText(/belum mengisi waktu luang sidang akhir/)).toBeTruthy()
    expect(screen.queryByText(/belum mengisi waktu luang sidang proposal/)).toBeNull()
    expect(screen.getByRole('link', { name: 'Isi waktu luang' }).getAttribute('href')).toBe('/ketersediaan/saya?jenis=akhir')
    expect(await screen.findByRole('heading', { name: 'Sidang proposal · CP-2026-1-03' })).toBeTruthy()
  })

  it('shows a student both defenses and a note only for the unscheduled one', async () => {
    renderHome('mahasiswa')
    expect(await screen.findByRole('heading', { name: 'Sidang proposal · CP-2026-1-03' })).toBeTruthy()
    expect(screen.getByText('Belum dijadwalkan.')).toBeTruthy()
    expect(await screen.findByText(/Waktu hadir kelompok untuk sidang akhir belum diisi/)).toBeTruthy()
    expect(screen.queryByText(/Waktu hadir kelompok untuk sidang proposal/)).toBeNull()
  })
})