import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { fireEvent, render, screen, within } from '@testing-library/react'
import { QueryClient, QueryClientProvider } from '@tanstack/react-query'
import { createMemoryRouter } from 'react-router'
import { RouterProvider } from 'react-router/dom'
import type { Peran } from '@/api/types'
import { routes } from '@/app/routes'
import { useSession } from '@/store/session'

const fetchMock = vi.fn<typeof fetch>()

function json(status: number, body: unknown) {
  return new Response(JSON.stringify(body), { status, headers: { 'Content-Type': 'application/json' } })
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

const defenseTypes = {
  data: [
    { kode: 'proposal', jendela_mulai: '2026-12-07', jendela_selesai: '2026-12-09', durasi_menit: 30, panel_min: 2, panel_maks: 3 },
    { kode: 'akhir', jendela_mulai: '2027-03-01', jendela_selesai: '2027-03-12', durasi_menit: 60, panel_min: 2, panel_maks: 3 },
  ],
}

let putResponse: () => Response
const bodies: Record<string, unknown> = {}

function routeFetch(input: RequestInfo | URL, init?: RequestInit): Promise<Response> {
  const url = new URL(String(input), 'http://localhost')
  const key = `${init?.method ?? 'GET'} ${url.pathname}`
  if (init?.body) bodies[key] = JSON.parse(String(init.body))
  switch (key) {
    case 'GET /api/v1/jenis-sidang':
      return Promise.resolve(json(200, defenseTypes))
    case 'GET /api/v1/ketersediaan/saya':
      return Promise.resolve(
        json(200, {
          kode_dosen: 'D01',
          jenis: 'proposal',
          blok: [{ mulai: '2026-12-08T09:00:00+07:00', selesai: '2026-12-08T09:30:00+07:00' }],
        }),
      )
    case 'GET /api/v1/kelompok/saya/ketersediaan/proposal':
      return Promise.resolve(json(200, { kode_kelompok: 'CP-2026-1-03', jenis: 'proposal', blok: [] }))
    case 'PUT /api/v1/ketersediaan/saya/proposal':
    case 'PUT /api/v1/kelompok/saya/ketersediaan/proposal':
      return Promise.resolve(putResponse())
    case 'GET /api/v1/jadwal/saya':
    case 'GET /api/v1/pengingat':
      return Promise.resolve(json(200, { data: [schedule] }))
    default:
      return Promise.resolve(json(404, { error: { kode: 'TIDAK_DITEMUKAN', pesan: key } }))
  }
}

function renderAt(path: string, peran: Peran) {
  useSession.setState({
    session: {
      token: 'a.eyJzdWIiOiJEMDEifQ.b',
      peran,
      kedaluwarsa: new Date(Date.now() + 3_600_000).toISOString(),
      wajib_ganti_sandi: false,
    },
    endReason: null,
  })
  const queryClient = new QueryClient({ defaultOptions: { queries: { retry: false }, mutations: { retry: false } } })
  render(
    <QueryClientProvider client={queryClient}>
      <RouterProvider router={createMemoryRouter(routes, { initialEntries: [path] })} />
    </QueryClientProvider>,
  )
}

beforeEach(() => {
  vi.useFakeTimers({ toFake: ['Date'] })
  vi.setSystemTime(new Date('2026-12-07T10:00:00+07:00'))
  vi.stubGlobal('fetch', fetchMock)
  fetchMock.mockImplementation(routeFetch)
  for (const key of Object.keys(bodies)) delete bodies[key]
})

afterEach(() => {
  fetchMock.mockReset()
  vi.unstubAllGlobals()
  vi.useRealTimers()
})

describe('lecturer availability', () => {
  it('shows the reminder and my schedules, and saves only days inside the window', async () => {
    putResponse = () =>
      json(200, {
        kode_dosen: 'D01',
        jenis: 'proposal',
        blok: [{ mulai: '2026-12-08T09:00:00+07:00', selesai: '2026-12-08T10:00:00+07:00' }],
      })
    renderAt('/ketersediaan/saya', 'dosen')

    expect(
      await screen.findByText('Anda menguji besok pukul 09:00–09:30 WIB di R-101, sidang proposal CP-2026-1-03'),
    ).toBeTruthy()
    const aside = screen.getByRole('complementary', { name: 'Jadwal saya' })
    expect(await within(aside).findByText('CP-2026-1-03 (Proposal)')).toBeTruthy()

    expect(await screen.findByRole('button', { name: /8 Des 09:00$/ })).toBeTruthy()
    expect(screen.queryByRole('button', { name: /10 Des 09:00$/ })).toBeNull()

    fireEvent.click(screen.getByRole('button', { name: /8 Des 09:30$/ }))
    fireEvent.click(screen.getByRole('button', { name: 'Simpan' }))

    expect(await screen.findByText('Waktu luang disimpan.')).toBeTruthy()
    expect(bodies['PUT /api/v1/ketersediaan/saya/proposal']).toEqual({
      blok: [{ mulai: '2026-12-08T09:00:00+07:00', selesai: '2026-12-08T10:00:00+07:00' }],
    })
  })

  it('lists the defense that still needs a removed slot on 409 KETERSEDIAAN_DIPAKAI', async () => {
    putResponse = () =>
      json(409, {
        error: { kode: 'KETERSEDIAAN_DIPAKAI', pesan: 'Waktu yang dihapus sudah dipakai jadwal sidang', detail: { jadwal_id: 12 } },
      })
    renderAt('/ketersediaan/saya', 'dosen')

    fireEvent.click(await screen.findByRole('button', { name: /8 Des 09:00$/ }))
    fireEvent.click(screen.getByRole('button', { name: 'Simpan' }))

    const alert = await screen.findByText('Ketersediaan belum disimpan')
    expect(await within(alert.parentElement as HTMLElement).findByText(/CP-2026-1-03, ruang R-101/)).toBeTruthy()
    expect(screen.getByRole('button', { name: /8 Des 09:00, dipakai jadwal$/ })).toBeTruthy()
  })
})

describe('group availability (mahasiswa)', () => {
  it('warns that a group without blocks is always available and saves to its own group', async () => {
    putResponse = () =>
      json(200, {
        kode_kelompok: 'CP-2026-1-03',
        jenis: 'proposal',
        blok: [{ mulai: '2026-12-07T13:00:00+07:00', selesai: '2026-12-07T13:30:00+07:00' }],
      })
    renderAt('/kelompok/saya/ketersediaan', 'mahasiswa')

    expect(await screen.findByText(/dianggap bisa hadir kapan saja/)).toBeTruthy()
    fireEvent.click(screen.getByRole('button', { name: /7 Des 13:00$/ }))
    fireEvent.click(screen.getByRole('button', { name: 'Simpan' }))

    expect(await screen.findByText('Waktu hadir kelompok disimpan.')).toBeTruthy()
    expect(bodies['PUT /api/v1/kelompok/saya/ketersediaan/proposal']).toEqual({
      blok: [{ mulai: '2026-12-07T13:00:00+07:00', selesai: '2026-12-07T13:30:00+07:00' }],
    })
  })
})

describe('my schedules', () => {
  it('shows the group defense card and an unscheduled final defense for a student', async () => {
    renderAt('/jadwal/saya', 'mahasiswa')

    expect(await screen.findByText('Pengingat: besok 09:00–09:30 WIB di R-101, sidang proposal CP-2026-1-03')).toBeTruthy()
    expect(await screen.findByRole('heading', { name: 'Sidang proposal · CP-2026-1-03' })).toBeTruthy()
    expect(screen.getByText('D01, D04')).toBeTruthy()
    expect(screen.getByRole('heading', { name: 'Sidang akhir' })).toBeTruthy()
    expect(screen.getByText('Belum dijadwalkan.')).toBeTruthy()
  })

  it('keeps students out of the lecturer availability page', async () => {
    renderAt('/ketersediaan/saya', 'mahasiswa')
    expect(await screen.findByRole('heading', { name: /tidak berhak/i })).toBeTruthy()
  })
})