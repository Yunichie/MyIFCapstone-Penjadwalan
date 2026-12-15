import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { fireEvent, render, screen, waitFor, within } from '@testing-library/react'
import { QueryClient, QueryClientProvider } from '@tanstack/react-query'
import { createMemoryRouter } from 'react-router'
import { RouterProvider } from 'react-router/dom'
import { routes } from '@/app/routes'
import { useSession } from '@/store/session'

const fetchMock = vi.fn<typeof fetch>()

function json(status: number, body: unknown) {
  return new Response(JSON.stringify(body), { status, headers: { 'Content-Type': 'application/json' } })
}

const scheduled = {
  id: 12,
  kode_kelompok: 'CP-2026-1-03',
  nama_kelompok: 'Kelompok Tiga',
  jenis: 'proposal',
  kode_ruang: 'R-101',
  mulai: '2026-12-08T07:00:00+07:00',
  selesai: '2026-12-08T07:30:00+07:00',
  panel: ['D01', 'D07'],
  status: 'terjadwal',
  dibuat_pada: '2026-12-01T10:00:00+07:00',
  diubah_pada: '2026-12-01T10:00:00+07:00',
}

const unscheduledGroup = { kode_kelompok: 'CP-2026-1-01', nama: 'Kelompok Satu', pembimbing: 'D01', anggota: [] }
let schedules = [scheduled]
let unscheduled = [unscheduledGroup]
let patchResponse: () => Response
let cancelResponse: () => Response
const calls: string[] = []

function routeFetch(input: RequestInfo | URL, init?: RequestInit): Promise<Response> {
  const url = new URL(String(input), 'http://localhost')
  const key = `${init?.method ?? 'GET'} ${url.pathname}`
  calls.push(`${key}${url.search}`)
  switch (key) {
    case 'GET /api/v1/jenis-sidang':
      return Promise.resolve(
        json(200, {
          data: [
            { kode: 'proposal', jendela_mulai: '2026-12-07', jendela_selesai: '2026-12-18', durasi_menit: 30, panel_min: 2, panel_maks: 3 },
          ],
        }),
      )
    case 'GET /api/v1/ruang':
      return Promise.resolve(
        json(200, {
          data: [
            { kode: 'R-101', nama: 'Ruang 101', kapasitas: 10, aktif: true },
            { kode: 'R-102', nama: 'Ruang 102', kapasitas: 10, aktif: true },
          ],
        }),
      )
    case 'GET /api/v1/kelompok/belum-terjadwal':
      return Promise.resolve(
        json(200, { data: unscheduled, halaman: 1, per_halaman: 10, total: unscheduled.length }),
      )
    case 'GET /api/v1/jadwal': {
      const data = schedules.filter((j) => j.mulai.startsWith(url.searchParams.get('tanggal') ?? ''))
      return Promise.resolve(json(200, { data, halaman: 1, per_halaman: 100, total: data.length }))
    }
    case 'PATCH /api/v1/jadwal/12':
      return Promise.resolve(patchResponse())
    case 'POST /api/v1/jadwal/12/batal':
      return Promise.resolve(cancelResponse())
    default:
      return Promise.resolve(json(404, { error: { kode: 'TIDAK_DITEMUKAN', pesan: key } }))
  }
}

function renderAt(path: string) {
  const queryClient = new QueryClient({ defaultOptions: { queries: { retry: false }, mutations: { retry: false } } })
  render(
    <QueryClientProvider client={queryClient}>
      <RouterProvider router={createMemoryRouter(routes, { initialEntries: [path] })} />
    </QueryClientProvider>,
  )
}

const blockName = 'CP-2026-1-03, 07:00–07:30, ruang R-101, panel D01, D07'

beforeEach(() => {
  vi.stubGlobal('fetch', fetchMock)
  fetchMock.mockImplementation(routeFetch)
  schedules = [scheduled]
  unscheduled = [unscheduledGroup]
  cancelResponse = () => {
    schedules = []
    unscheduled = [...unscheduled, { kode_kelompok: 'CP-2026-1-03', nama: 'Kelompok Tiga', pembimbing: 'D01', anggota: [] }]
    return json(200, { ...scheduled, status: 'dibatalkan' })
  }
  calls.length = 0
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

describe('calendar', () => {
  it('shows the week Monday–Friday with schedules and the unscheduled groups', async () => {
    renderAt('/jadwal?jenis=proposal&minggu=2026-12-09')

    expect(await screen.findByRole('button', { name: blockName })).toBeTruthy()
    expect(screen.getByText('7–11 Des 2026')).toBeTruthy()
    expect(screen.getByRole('link', { name: 'Jadwalkan CP-2026-1-01' })).toBeTruthy()
    const days = calls.filter((c) => c.startsWith('GET /api/v1/jadwal?'))
    expect(days).toHaveLength(5)
    expect(days[0]).toContain('tanggal=2026-12-07')
    expect(days[4]).toContain('tanggal=2026-12-11')
  })

  it('cancels a schedule after confirmation and reloads the calendar', async () => {
    renderAt('/jadwal?jenis=proposal&minggu=2026-12-07')
    fireEvent.click(await screen.findByRole('button', { name: blockName }))
    fireEvent.click(screen.getByRole('button', { name: 'Batalkan jadwal' }))
    expect(screen.getByText(/tidak dapat dikembalikan/)).toBeTruthy()
    fireEvent.click(screen.getByRole('button', { name: 'Ya, batalkan' }))

    expect(await screen.findByText('Jadwal CP-2026-1-03 dibatalkan.')).toBeTruthy()
    expect(calls).toContain('POST /api/v1/jadwal/12/batal')
    await waitFor(() => expect(screen.queryByRole('button', { name: blockName })).toBeNull())
    // The cancelled group is back in the "Belum terjadwal" panel without a manual refresh (FT3).
    expect(await screen.findByRole('link', { name: 'Jadwalkan CP-2026-1-03' })).toBeTruthy()
  })

  it('on 409 JADWAL_DIBATALKAN says it is already cancelled and reloads', async () => {
    cancelResponse = () => {
      schedules = []
      return json(409, { error: { kode: 'JADWAL_DIBATALKAN', pesan: 'Jadwal sudah dibatalkan' } })
    }
    renderAt('/jadwal?jenis=proposal&minggu=2026-12-07')
    fireEvent.click(await screen.findByRole('button', { name: blockName }))
    fireEvent.click(screen.getByRole('button', { name: 'Batalkan jadwal' }))
    fireEvent.click(screen.getByRole('button', { name: 'Ya, batalkan' }))

    expect(await screen.findByText(/Jadwal sudah dibatalkan dan tidak bisa diubah/)).toBeTruthy()
    expect(screen.queryByRole('button', { name: 'Ya, batalkan' })).toBeNull()
    await waitFor(() => expect(calls.filter((c) => c.startsWith('GET /api/v1/jadwal?')).length).toBeGreaterThan(5))
  })

  it('on a rejected move shows the server message and the unchanged schedule', async () => {
    patchResponse = () =>
      json(409, { error: { kode: 'BENTROK_RUANG', pesan: 'Ruang R-102 sudah dipakai pada waktu itu' } })
    renderAt('/jadwal?jenis=proposal&minggu=2026-12-07')
    fireEvent.click(await screen.findByRole('button', { name: blockName }))
    fireEvent.click(screen.getByRole('button', { name: 'Pindahkan' }))
    fireEvent.change(screen.getByLabelText('Ruang', { selector: '#move-ruang' }), { target: { value: 'R-102' } })
    fireEvent.click(screen.getByRole('button', { name: 'Simpan pemindahan' }))

    const dialog = screen.getByRole('dialog')
    const alert = await within(dialog).findByRole('alert')
    expect(within(alert).getByText('Ruang R-102 sudah dipakai pada waktu itu')).toBeTruthy()
    expect(within(alert).getByText(/Jadwal lama tidak berubah/)).toBeTruthy()
    expect((screen.getByLabelText('Ruang', { selector: '#move-ruang' }) as HTMLSelectElement).value).toBe('R-102')
  })
})