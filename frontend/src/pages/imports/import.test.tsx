import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { fireEvent, render, screen } from '@testing-library/react'
import { QueryClient, QueryClientProvider } from '@tanstack/react-query'
import { createMemoryRouter } from 'react-router'
import { RouterProvider } from 'react-router/dom'
import { routes } from '@/app/routes'
import { useSession } from '@/store/session'

const fetchMock = vi.fn<typeof fetch>()
const requests: { key: string; body: string }[] = []
const existingRooms = new Set(['IF-101'])

function json(status: number, body: unknown) {
  return new Response(JSON.stringify(body), { status, headers: { 'Content-Type': 'application/json' } })
}

function route(key: string, body: string): Response {
  if (key === 'POST /api/v1/impor/akun' || key === 'POST /api/v1/impor/kelompok') {
    return json(200, { diproses: 2, berhasil: 1, gagal: [{ baris: 3, alasan: 'pembimbing XYZ bukan dosen' }] })
  }
  if (key === 'POST /api/v1/ruang') {
    const kode = (JSON.parse(body) as { kode: string }).kode
    if (existingRooms.has(kode)) return json(409, { error: { kode: 'RUANG_SUDAH_ADA', pesan: `Kode ruang ${kode} sudah dipakai` } })
    return json(201, JSON.parse(body))
  }
  if (key.startsWith('PATCH /api/v1/ruang/')) return json(200, {})
  return json(404, { error: { kode: 'TIDAK_DITEMUKAN', pesan: key } })
}

function renderAt(path: string) {
  const queryClient = new QueryClient({ defaultOptions: { queries: { retry: false }, mutations: { retry: false } } })
  render(
    <QueryClientProvider client={queryClient}>
      <RouterProvider router={createMemoryRouter(routes, { initialEntries: [path] })} />
    </QueryClientProvider>,
  )
}

function choose(label: string, content: string, name = 'data.csv') {
  fireEvent.change(screen.getByLabelText(label), { target: { files: [new File([content], name, { type: 'text/csv' })] } })
}

beforeEach(() => {
  requests.length = 0
  vi.stubGlobal('fetch', fetchMock)
  fetchMock.mockImplementation((input, init) => {
    const url = new URL(String(input), 'http://localhost')
    const key = `${init?.method ?? 'GET'} ${url.pathname}`
    requests.push({ key, body: String(init?.body) })
    return Promise.resolve(route(key, String(init?.body)))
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

  it('converts dosen.csv to the account format', async () => {
    renderAt('/impor?jenis=dosen')
    choose('Berkas CSV', 'kode_dosen,nama,email\nRWS,"Dr. Ratna Widyasari, S.Kom., M.Kom.",rws@if.its.test\n')
    fireEvent.click(screen.getByRole('button', { name: 'Impor' }))

    expect(await screen.findByRole('heading', { name: 'Laporan impor dosen' })).toBeTruthy()
    expect(requests[0]).toEqual({
      key: 'POST /api/v1/impor/akun',
      body: 'identitas,nama,email,peran\nRWS,"Dr. Ratna Widyasari, S.Kom., M.Kom.",rws@if.its.test,dosen\n',
    })
  })

  it('merges kelompok.csv and anggota_kelompok.csv', async () => {
    renderAt('/impor?jenis=kelompok')
    choose('Berkas kelompok', 'kode_kelompok,nama,pembimbing\nCP-2026-1-01,Tim 01,RWS\nCP-2026-1-02,Tim 02,HPR\n')
    choose(
      'Berkas anggota kelompok (opsional)',
      'kode_kelompok,nrp,nama\nCP-2026-1-01,5025239233,Fitri\nCP-2026-1-01,5025239160,Nurul\nCP-2026-1-02,5025239300,Lintang\n',
    )
    fireEvent.click(screen.getByRole('button', { name: 'Impor' }))

    expect(await screen.findByText('pembimbing XYZ bukan dosen')).toBeTruthy()
    expect(requests[0]).toEqual({
      key: 'POST /api/v1/impor/kelompok',
      body:
        'kode_kelompok,nama,pembimbing,anggota\nCP-2026-1-01,Tim 01,RWS,5025239233;5025239160\nCP-2026-1-02,Tim 02,HPR,5025239300\n',
    })
  })

  it('imports rooms one by one and updates an existing code', async () => {
    renderAt('/impor?jenis=ruang')
    choose('Berkas CSV', 'kode,nama,kapasitas,aktif\nIF-101,Ruang Kelas IF-101,40,true\nIF-LAMA,Ruang Lama,20,false\nX,Rusak,nol,true\n')
    fireEvent.click(screen.getByRole('button', { name: 'Impor' }))

    expect(await screen.findByText('kapasitas harus bilangan bulat minimal 1 atau kosong')).toBeTruthy()
    expect(requests.map((r) => r.key)).toEqual([
      'POST /api/v1/ruang',
      'PATCH /api/v1/ruang/IF-101',
      'POST /api/v1/ruang',
    ])
    expect(JSON.parse(requests[2].body)).toEqual({ kode: 'IF-LAMA', nama: 'Ruang Lama', kapasitas: 20, aktif: false })
  })

  it('names the missing columns when the wrong file is chosen', async () => {
    renderAt('/impor?jenis=mahasiswa')
    choose('Berkas CSV', 'kode_dosen,nama,email\nRWS,Ratna,rws@if.its.test\n')
    fireEvent.click(screen.getByRole('button', { name: 'Impor' }))

    expect(await screen.findByText('Berkas mahasiswa tidak punya kolom nrp')).toBeTruthy()
    expect(requests).toHaveLength(0)
  })
})