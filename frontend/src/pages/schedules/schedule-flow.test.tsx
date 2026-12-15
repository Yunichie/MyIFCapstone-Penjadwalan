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

const group = { kode_kelompok: 'CP-2026-1-07', nama: 'Kelompok Tujuh', pembimbing: 'D01', anggota: [] }
const slot = (kode_ruang: string, time: string, end: string) => ({
  kode_ruang,
  mulai: `2026-12-08T${time}:00+07:00`,
  selesai: `2026-12-08T${end}:00+07:00`,
})

let unscheduled = [group]
let freeSlots = [slot('R-101', '09:00', '09:30'), slot('R-102', '10:00', '10:30')]
let postResponse: () => Response
const postBodies: unknown[] = []
let slotCalls = 0

function routeFetch(input: RequestInfo | URL, init?: RequestInit): Promise<Response> {
  const url = new URL(String(input), 'http://localhost')
  const key = `${init?.method ?? 'GET'} ${url.pathname}`
  switch (key) {
    case 'GET /api/v1/kelompok/belum-terjadwal':
      return Promise.resolve(json(200, { data: unscheduled, halaman: 1, per_halaman: 20, total: unscheduled.length }))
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
    case 'GET /api/v1/jadwal/slot-kosong':
      slotCalls++
      return Promise.resolve(
        json(200, { kode_kelompok: group.kode_kelompok, jenis: 'proposal', tanggal: '2026-12-08', panel: ['D01', 'D04'], slot: freeSlots }),
      )
    case 'POST /api/v1/jadwal':
      postBodies.push(JSON.parse(String(init?.body)))
      return Promise.resolve(postResponse())
    default:
      return Promise.resolve(json(404, { error: { kode: 'TIDAK_DITEMUKAN', pesan: key } }))
  }
}

function renderAt(path: string) {
  const queryClient = new QueryClient({ defaultOptions: { queries: { retry: false }, mutations: { retry: false } } })
  const router = createMemoryRouter(routes, { initialEntries: [path] })
  render(
    <QueryClientProvider client={queryClient}>
      <RouterProvider router={router} />
    </QueryClientProvider>,
  )
  return router
}

async function fillFormAndPickSlot() {
  fireEvent.click(await screen.findByRole('link', { name: 'Jadwalkan CP-2026-1-07' }))
  expect(await screen.findByText('D01 (pembimbing)')).toBeTruthy()
  fireEvent.change(screen.getByLabelText('Tanggal'), { target: { value: '2026-12-08' } })
  // The panel is still below panel_min, so free slots are not requested yet.
  expect(slotCalls).toBe(0)
  fireEvent.change(screen.getByLabelText('Kode dosen penguji'), { target: { value: 'D04' } })
  fireEvent.click(screen.getByRole('button', { name: '+ Tambah dosen' }))
  await screen.findByRole('option', { name: '09:00–09:30' })
  fireEvent.change(screen.getByLabelText('Jam mulai'), { target: { value: '09:00' } })
  fireEvent.change(screen.getByLabelText('Ruang'), { target: { value: 'R-101' } })
  expect(screen.getByText('Selesai: 09:30 WIB')).toBeTruthy()
}

beforeEach(() => {
  vi.stubGlobal('fetch', fetchMock)
  fetchMock.mockImplementation(routeFetch)
  unscheduled = [group]
  freeSlots = [slot('R-101', '09:00', '09:30'), slot('R-102', '10:00', '10:30')]
  postBodies.length = 0
  slotCalls = 0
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

describe('core flow: unscheduled → schedule form → free slots', () => {
  it('lists only the free rooms for the chosen start time', async () => {
    freeSlots = [slot('R-101', '09:00', '09:30'), slot('R-102', '09:00', '09:30'), slot('R-101', '10:00', '10:30')]
    renderAt('/kelompok/belum-terjadwal?jenis=proposal')
    await fillFormAndPickSlot()
    const room = screen.getByLabelText('Ruang')
    expect(within(room).getAllByRole('option').map((o) => o.textContent)).toEqual([
      'Pilih ruang',
      'R-101 – Ruang 101 (kapasitas 10)',
      'R-102 – Ruang 102 (kapasitas 10)',
    ])
    // R-101 is free at 10:00 too, so it stays; R-102 is not, so it is cleared.
    fireEvent.change(screen.getByLabelText('Jam mulai'), { target: { value: '10:00' } })
    expect((room as HTMLSelectElement).value).toBe('R-101')
    fireEvent.change(screen.getByLabelText('Jam mulai'), { target: { value: '09:00' } })
    fireEvent.change(room, { target: { value: 'R-102' } })
    fireEvent.change(screen.getByLabelText('Jam mulai'), { target: { value: '10:00' } })
    expect((room as HTMLSelectElement).value).toBe('')
    expect(within(room).getAllByRole('option')).toHaveLength(2)
  })

  it('schedules a group and returns to the list without it', async () => {
    postResponse = () => {
      unscheduled = []
      return json(201, {
        id: 1,
        ...postBodies[0] as object,
        nama_kelompok: group.nama,
        selesai: '2026-12-08T09:30:00+07:00',
        status: 'terjadwal',
        dibuat_pada: '2026-12-01T10:00:00+07:00',
        diubah_pada: '2026-12-01T10:00:00+07:00',
      })
    }
    const router = renderAt('/kelompok/belum-terjadwal?jenis=proposal')
    await fillFormAndPickSlot()
    fireEvent.click(screen.getByRole('button', { name: 'Jadwalkan' }))

    expect(await screen.findByText(/CP-2026-1-07 dijadwalkan pada/)).toBeTruthy()
    expect(postBodies[0]).toEqual({
      kode_kelompok: 'CP-2026-1-07',
      jenis: 'proposal',
      kode_ruang: 'R-101',
      mulai: '2026-12-08T09:00:00+07:00',
      panel: ['D01', 'D04'],
    })
    expect(router.state.location.pathname).toBe('/kelompok/belum-terjadwal')
    expect(await screen.findByText('Semua kelompok sudah terjadwal untuk sidang proposal.')).toBeTruthy()
  })

  it('on 409 shows the server message, keeps the inputs, and reloads free slots', async () => {
    postResponse = () => {
      freeSlots = [slot('R-102', '10:00', '10:30')]
      return json(409, { error: { kode: 'BENTROK_RUANG', pesan: 'Ruang R-101 sudah dipakai pada waktu itu' } })
    }
    renderAt('/kelompok/belum-terjadwal?jenis=proposal')
    await fillFormAndPickSlot()
    fireEvent.click(screen.getByRole('button', { name: 'Jadwalkan' }))

    const alert = await screen.findByRole('alert')
    expect(within(alert).getByText('Ruang R-101 sudah dipakai pada waktu itu')).toBeTruthy()
    expect(within(alert).getByText(/Pilih slot lain/)).toBeTruthy()
    await waitFor(() => expect(screen.queryByRole('option', { name: '09:00–09:30' })).toBeNull())
    expect(slotCalls).toBe(2)
    expect(screen.getByRole('option', { name: '10:00–10:30' })).toBeTruthy()
    expect((screen.getByLabelText('Jam mulai') as HTMLSelectElement).value).toBe('')
    expect((screen.getByLabelText('Tanggal') as HTMLInputElement).value).toBe('2026-12-08')
    expect(screen.getByText('D04')).toBeTruthy()
    expect((screen.getByRole('button', { name: 'Jadwalkan' }) as HTMLButtonElement).disabled).toBe(false)
  })

  it.each([
    ['BENTROK_PENGUJI', { kode_dosen: 'D04' }, /Ganti jam atau ganti dosen D04/],
    ['DOSEN_TIDAK_TERSEDIA', { kode_dosen: 'D04' }, /Pilih jam lain atau ganti dosen D04/],
    ['RUANG_TIDAK_TERSEDIA', undefined, /Lihat ketersediaan ruang R-101/],
    ['KELOMPOK_TIDAK_TERSEDIA', undefined, /Lihat waktu hadir kelompok/],
    ['KAPASITAS_RUANG_KURANG', undefined, /Pilih ruang yang lebih besar/],
    ['KELOMPOK_SUDAH_TERJADWAL', undefined, /Lihat jadwalnya di/],
  ])('on 409 %s shows the server message and a hint', async (kode, detail, hint) => {
    postResponse = () => json(409, { error: { kode, pesan: `Pesan ${kode}`, detail } })
    renderAt('/kelompok/belum-terjadwal?jenis=proposal')
    await fillFormAndPickSlot()
    fireEvent.click(screen.getByRole('button', { name: 'Jadwalkan' }))

    const alert = await screen.findByRole('alert')
    expect(within(alert).getByText(`Pesan ${kode}`)).toBeTruthy()
    expect(await within(alert).findByText(hint)).toBeTruthy()
    expect(within(alert).queryByText(kode)).toBeNull()
  })

  it('sends only one request on a double click', async () => {
    let release: (r: Response) => void = () => {}
    fetchMock.mockImplementation((input, init) =>
      init?.method === 'POST'
        ? new Promise((resolve) => {
            postBodies.push(JSON.parse(String(init.body)))
            release = resolve
          })
        : routeFetch(input, init),
    )
    renderAt('/kelompok/belum-terjadwal?jenis=proposal')
    await fillFormAndPickSlot()
    const submit = screen.getByRole('button', { name: 'Jadwalkan' })
    fireEvent.click(submit)
    fireEvent.click(submit)
    await waitFor(() => expect(postBodies).toHaveLength(1))
    expect((screen.getByRole('button', { name: /Memproses|Jadwalkan/ }) as HTMLButtonElement).disabled).toBe(true)
    fireEvent.click(submit)
    expect(postBodies).toHaveLength(1)
    release(json(409, { error: { kode: 'BENTROK_RUANG', pesan: 'Bentrok' } }))
    expect(await screen.findByText('Bentrok')).toBeTruthy()
  })

  it.each([
    ['network failure', () => Promise.reject(new TypeError('Failed to fetch'))],
    ['5xx', () => Promise.resolve(json(500, { error: { kode: 'KESALAHAN_INTERNAL', pesan: 'Terjadi kesalahan' } }))],
  ])('on %s does not resend and "Cek jadwal" tells whether it was saved', async (_, fail) => {
    fetchMock.mockImplementation((input, init) => {
      if (init?.method === 'POST') {
        postBodies.push(JSON.parse(String(init.body)))
        return fail()
      }
      return routeFetch(input, init)
    })
    renderAt('/kelompok/belum-terjadwal?jenis=proposal')
    await fillFormAndPickSlot()
    fireEvent.click(screen.getByRole('button', { name: 'Jadwalkan' }))

    expect(await screen.findByText('Tidak dapat memastikan apakah jadwal tersimpan.')).toBeTruthy()
    expect((screen.getByLabelText('Tanggal') as HTMLInputElement).value).toBe('2026-12-08')
    fireEvent.click(screen.getByRole('button', { name: 'Cek jadwal' }))
    expect(await screen.findByText('Jadwal belum tersimpan. Anda bisa menekan Jadwalkan lagi.')).toBeTruthy()

    unscheduled = []
    fireEvent.click(screen.getByRole('button', { name: 'Cek jadwal' }))
    expect(await screen.findByText(/Jadwal CP-2026-1-07 sudah tersimpan/)).toBeTruthy()
    expect(postBodies).toHaveLength(1)
  })
})