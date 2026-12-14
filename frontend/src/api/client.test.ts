import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { useSession } from '@/store/session'
import { login } from './auth'
import { request, setForbiddenHandler } from './client'
import { ApiError, CODE_NETWORK_ERROR } from './errors'
import { findFreeSlots } from './schedules'

function jsonResponse(status: number, body: unknown, headers: Record<string, string> = {}) {
  return new Response(JSON.stringify(body), {
    status,
    headers: { 'Content-Type': 'application/json', ...headers },
  })
}

const fetchMock = vi.fn<typeof fetch>()

beforeEach(() => {
  vi.stubGlobal('fetch', fetchMock)
  sessionStorage.clear()
  useSession.setState({
    session: {
      token: 'tok',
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
  setForbiddenHandler(null)
})

describe('API client', () => {
  it('sends the token and builds the query (panel comma-separated)', async () => {
    fetchMock.mockResolvedValue(jsonResponse(200, { slot: [] }))
    await findFreeSlots({ kode_kelompok: 'CP-2026-1-07', jenis: 'proposal', tanggal: '2026-12-08', panel: ['D01', 'D04'] })
    const [url, init] = fetchMock.mock.calls[0]
    expect(url).toBe(
      '/api/v1/jadwal/slot-kosong?kode_kelompok=CP-2026-1-07&jenis=proposal&tanggal=2026-12-08&panel=D01%2CD04',
    )
    expect(new Headers(init?.headers).get('Authorization')).toBe('Bearer tok')
  })

  it('turns { error } into an ApiError with kode, pesan, and detail', async () => {
    fetchMock.mockResolvedValue(
      jsonResponse(422, {
        error: { kode: 'VALIDASI_GAGAL', pesan: 'Masukan tidak valid', detail: { panel: 'harus memuat pembimbing D01' } },
      }),
    )
    const error = await request('/jadwal', { method: 'POST', json: {} }).catch((e: unknown) => e)
    expect(error).toBeInstanceOf(ApiError)
    expect(error).toMatchObject({ status: 422, kode: 'VALIDASI_GAGAL', detail: { panel: 'harus memuat pembimbing D01' } })
  })

  it('ends the session on a 401 outside login', async () => {
    fetchMock.mockResolvedValue(jsonResponse(401, { error: { kode: 'TIDAK_TERAUTENTIKASI', pesan: 'Token kedaluwarsa' } }))
    await expect(request('/ruang')).rejects.toBeInstanceOf(ApiError)
    expect(useSession.getState().session).toBeNull()
    expect(useSession.getState().endReason).toBe('expired')
  })

  it('keeps the session and sends no token on a 401 from POST /auth/masuk', async () => {
    fetchMock.mockResolvedValue(
      jsonResponse(401, { error: { kode: 'TIDAK_TERAUTENTIKASI', pesan: 'Identitas atau kata sandi salah' } }),
    )
    await expect(login({ identitas: 'x', kata_sandi: 'y' })).rejects.toMatchObject({ kode: 'TIDAK_TERAUTENTIKASI' })
    expect(new Headers(fetchMock.mock.calls[0][1]?.headers).has('Authorization')).toBe(false)
    expect(useSession.getState().session).not.toBeNull()
  })

  it('marks the session on 403 GANTI_SANDI_WAJIB', async () => {
    fetchMock.mockResolvedValue(
      jsonResponse(403, { error: { kode: 'GANTI_SANDI_WAJIB', pesan: 'Ganti kata sandi awal terlebih dahulu' } }),
    )
    await expect(request('/ruang')).rejects.toMatchObject({ kode: 'GANTI_SANDI_WAJIB' })
    expect(useSession.getState().session?.wajib_ganti_sandi).toBe(true)
  })

  it('calls the central handler on 403 DILARANG', async () => {
    const handler = vi.fn()
    setForbiddenHandler(handler)
    fetchMock.mockResolvedValue(
      jsonResponse(403, { error: { kode: 'DILARANG', pesan: 'Peran Anda tidak boleh mengakses ini' } }),
    )
    await expect(request('/ruang')).rejects.toMatchObject({ kode: 'DILARANG' })
    expect(handler).toHaveBeenCalledOnce()
  })

  it('turns a network failure into an ApiError with status 0', async () => {
    fetchMock.mockRejectedValue(new TypeError('Failed to fetch'))
    await expect(request('/ruang')).rejects.toMatchObject({ status: 0, kode: CODE_NETWORK_ERROR })
  })

  it('reads Retry-After on a 429', async () => {
    fetchMock.mockResolvedValue(
      jsonResponse(429, { error: { kode: 'TERLALU_BANYAK_PERMINTAAN', pesan: 'Coba lagi nanti' } }, { 'Retry-After': '120' }),
    )
    await expect(login({ identitas: 'x', kata_sandi: 'y' })).rejects.toMatchObject({ retryAfter: 120 })
  })
})