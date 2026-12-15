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

let postResponse: () => Response
let putResponse: () => Response
const bodies: Record<string, unknown> = {}

function routeFetch(input: RequestInfo | URL, init?: RequestInit): Promise<Response> {
  const url = new URL(String(input), 'http://localhost')
  const key = `${init?.method ?? 'GET'} ${url.pathname}`
  if (init?.body) bodies[key] = JSON.parse(String(init.body))
  switch (key) {
    case 'GET /api/v1/ruang':
      return Promise.resolve(json(200, { data: [{ kode: 'R-101', nama: 'Ruang 101', kapasitas: null, aktif: true }] }))
    case 'POST /api/v1/ruang':
      return Promise.resolve(postResponse())
    case 'GET /api/v1/ruang/R-101/ketersediaan':
      return Promise.resolve(json(200, { kode_ruang: 'R-101', blok: [] }))
    case 'PUT /api/v1/ruang/R-101/ketersediaan':
      return Promise.resolve(putResponse())
    case 'GET /api/v1/jadwal':
      return Promise.resolve(
        json(200, {
          data: [
            {
              id: 12,
              kode_kelompok: 'CP-2026-1-03',
              nama_kelompok: 'Kelompok Tiga',
              jenis: 'proposal',
              kode_ruang: 'R-101',
              mulai: '2026-12-08T10:00:00+07:00',
              selesai: '2026-12-08T10:30:00+07:00',
              panel: ['D01', 'D07'],
              status: 'terjadwal',
              dibuat_pada: '2026-12-01T10:00:00+07:00',
              diubah_pada: '2026-12-01T10:00:00+07:00',
            },
          ],
          halaman: 1,
          per_halaman: 100,
          total: 1,
        }),
      )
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

beforeEach(() => {
  vi.stubGlobal('fetch', fetchMock)
  fetchMock.mockImplementation(routeFetch)
  for (const key of Object.keys(bodies)) delete bodies[key]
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

describe('rooms', () => {
  it('adds a room with an unknown capacity', async () => {
    postResponse = () => json(201, { kode: 'R-102', nama: 'Ruang 102', kapasitas: null, aktif: true })
    renderAt('/ruang')
    expect(await screen.findByText('Tidak diketahui')).toBeTruthy()

    fireEvent.click(screen.getByRole('button', { name: 'Tambah ruang' }))
    const dialog = screen.getByRole('dialog')
    fireEvent.change(within(dialog).getByLabelText('Kode'), { target: { value: 'R-102' } })
    fireEvent.change(within(dialog).getByLabelText('Nama'), { target: { value: 'Ruang 102' } })
    fireEvent.click(within(dialog).getByRole('button', { name: 'Simpan' }))

    expect(await screen.findByText('Ruang R-102 ditambahkan.')).toBeTruthy()
    expect(bodies['POST /api/v1/ruang']).toEqual({ kode: 'R-102', nama: 'Ruang 102', kapasitas: null, aktif: true })
  })

  it('shows RUANG_SUDAH_ADA on the code field and keeps the dialog open', async () => {
    postResponse = () => json(409, { error: { kode: 'RUANG_SUDAH_ADA', pesan: 'Kode ruang R-101 sudah dipakai' } })
    renderAt('/ruang')
    fireEvent.click(await screen.findByRole('button', { name: 'Tambah ruang' }))
    const dialog = screen.getByRole('dialog')
    fireEvent.change(within(dialog).getByLabelText('Kode'), { target: { value: 'R-101' } })
    fireEvent.change(within(dialog).getByLabelText('Nama'), { target: { value: 'Ruang lain' } })
    fireEvent.click(within(dialog).getByRole('button', { name: 'Simpan' }))

    expect(await within(dialog).findByText('Kode ruang R-101 sudah dipakai')).toBeTruthy()
    expect(within(dialog).getByLabelText('Kode').getAttribute('aria-invalid')).toBe('true')
  })
})

describe('room availability', () => {
  it('saves the marked cells as merged blocks', async () => {
    putResponse = () =>
      json(200, {
        kode_ruang: 'R-101',
        blok: [{ mulai: '2026-12-08T09:00:00+07:00', selesai: '2026-12-08T10:00:00+07:00' }],
      })
    renderAt('/ruang/R-101/ketersediaan?minggu=2026-12-07')
    expect(await screen.findByText(/belum punya blok ketersediaan/)).toBeTruthy()

    fireEvent.click(screen.getByRole('button', { name: /8 Des 09:00$/ }))
    fireEvent.click(screen.getByRole('button', { name: /8 Des 09:30$/ }))
    fireEvent.click(screen.getByRole('button', { name: 'Simpan' }))

    expect(await screen.findByText('Ketersediaan ruang R-101 disimpan.')).toBeTruthy()
    expect(bodies['PUT /api/v1/ruang/R-101/ketersediaan']).toEqual({
      blok: [{ mulai: '2026-12-08T09:00:00+07:00', selesai: '2026-12-08T10:00:00+07:00' }],
    })
    await waitFor(() => expect(screen.getByRole('button', { name: /8 Des 09:00$/ }).getAttribute('aria-pressed')).toBe('true'))
  })

  it('selects and clears the whole visible week', async () => {
    renderAt('/ruang/R-101/ketersediaan?minggu=2026-12-07')
    fireEvent.click(await screen.findByRole('button', { name: 'Pilih semua minggu ini' }))
    expect(screen.getByRole('button', { name: /11 Des 19:30$/ }).getAttribute('aria-pressed')).toBe('true')
    fireEvent.click(screen.getByRole('button', { name: 'Kosongkan minggu ini' }))
    expect(screen.getByRole('button', { name: /7 Des 07:00$/ }).getAttribute('aria-pressed')).toBe('false')
  })

  it('on KETERSEDIAAN_DIPAKAI lists the schedules that need unmarked hours and marks them red', async () => {
    putResponse = () =>
      json(409, { error: { kode: 'KETERSEDIAAN_DIPAKAI', pesan: 'Waktu yang dihapus sudah dipakai jadwal sidang' } })
    renderAt('/ruang/R-101/ketersediaan?minggu=2026-12-07')
    fireEvent.click(await screen.findByRole('button', { name: /8 Des 09:00$/ }))
    fireEvent.click(screen.getByRole('button', { name: 'Simpan' }))

    const alert = await screen.findByRole('alert')
    expect(await within(alert).findByText(/CP-2026-1-03, sidang proposal/)).toBeTruthy()
    expect(within(alert).getByRole('button', { name: /10:00–10:30 WIB/ })).toBeTruthy()
    expect(screen.getByText('Ada perubahan yang belum disimpan.')).toBeTruthy()

    fireEvent.click(screen.getByRole('button', { name: /8 Des 10:00, dipakai jadwal$/ }))
    expect(await screen.findByText(/Semua jam yang dipakai jadwal sudah ditandai/)).toBeTruthy()
  })
})