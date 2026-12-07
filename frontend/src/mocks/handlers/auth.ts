import { http, HttpResponse } from 'msw';
import type { components } from '../../api/schema';

type Peran = components['schemas']['Peran'];
type Token = components['schemas']['Token'];
type PermintaanMasuk = components['schemas']['PermintaanMasuk'];
type PermintaanGantiSandi = components['schemas']['PermintaanGantiSandi'];

// fake accounts
const AKUN = new Map<string, { kata_sandi: string; peran: Peran; wajib_ganti_sandi: boolean }>([
  ['5025231001', { kata_sandi: 'rahasia-awal', peran: 'mahasiswa', wajib_ganti_sandi: true }],
  ['D01', { kata_sandi: 'sandi-dosen-01', peran: 'dosen', wajib_ganti_sandi: false }],
  ['KOR01', { kata_sandi: 'sandi-koordinator', peran: 'koordinator', wajib_ganti_sandi: false }],
]);

const galat = (kode: string, pesan: string, detail?: Record<string, string>) => ({
  error: { kode, pesan, ...(detail ? { detail } : {}) },
});

// fake token
function identitasDariToken(header: string | null): string | null {
  const cocok = /^Bearer mock\.(.+)\.jwt$/.exec(header ?? '');
  return cocok ? cocok[1] : null;
}

export const authHandlers = [
  // Wildcard awal agar cocok untuk alamat relatif (proxy) maupun VITE_API_URL mutlak.
  http.post('*/api/v1/auth/masuk', async ({ request }) => {
    let body: Partial<PermintaanMasuk>;
    try {
      body = (await request.json()) as Partial<PermintaanMasuk>;
    } catch {
      return HttpResponse.json(galat('PERMINTAAN_RUSAK', 'JSON tidak valid'), { status: 400 });
    }

    const detail: Record<string, string> = {};
    if (!body.identitas?.trim()) detail.identitas = 'wajib diisi';
    if (!body.kata_sandi) detail.kata_sandi = 'wajib diisi';
    if (Object.keys(detail).length > 0) {
      return HttpResponse.json(galat('VALIDASI_GAGAL', 'Masukan tidak valid', detail), {
        status: 422,
      });
    }

    // Pemicu uji untuk keadaan galat di D2 proposal.
    if (body.identitas === 'LIMIT') {
      return HttpResponse.json(galat('TERLALU_BANYAK_PERMINTAAN', 'Coba lagi nanti'), {
        status: 429,
        headers: { 'Retry-After': '10' },
      });
    }
    if (body.identitas === 'GALAT') {
      return new HttpResponse(null, { status: 503 });
    }

    const akun = AKUN.get(body.identitas!);
    if (!akun || akun.kata_sandi !== body.kata_sandi) {
      return HttpResponse.json(
        galat('TIDAK_TERAUTENTIKASI', 'Identitas atau kata sandi salah'),
        { status: 401 },
      );
    }

    const token: Token = {
      token: `mock.${body.identitas}.jwt`,
      kedaluwarsa: new Date(Date.now() + 2 * 60 * 60 * 1000).toISOString(),
      peran: akun.peran,
      wajib_ganti_sandi: akun.wajib_ganti_sandi,
    };
    return HttpResponse.json(token, { status: 200 });
  }),

  // POST /auth/ganti-sandi: 204 bila berhasil; kata sandi dan flag di akun ikut berubah.
  http.post('*/api/v1/auth/ganti-sandi', async ({ request }) => {
    const identitas = identitasDariToken(request.headers.get('Authorization'));
    const akun = identitas ? AKUN.get(identitas) : undefined;
    if (!akun) {
      return HttpResponse.json(galat('TIDAK_TERAUTENTIKASI', 'Token tidak valid'), {
        status: 401,
      });
    }

    let body: Partial<PermintaanGantiSandi>;
    try {
      body = (await request.json()) as Partial<PermintaanGantiSandi>;
    } catch {
      return HttpResponse.json(galat('PERMINTAAN_RUSAK', 'JSON tidak valid'), { status: 400 });
    }

    const detail: Record<string, string> = {};
    if (!body.kata_sandi_lama) detail.kata_sandi_lama = 'wajib diisi';
    if (!body.kata_sandi_baru) {
      detail.kata_sandi_baru = 'wajib diisi';
    } else if (body.kata_sandi_baru.length < 8 || body.kata_sandi_baru.length > 72) {
      detail.kata_sandi_baru = 'harus 8 sampai 72 karakter';
    } else if (body.kata_sandi_baru === body.kata_sandi_lama) {
      detail.kata_sandi_baru = 'tidak boleh sama dengan kata sandi lama';
    }
    // ASUMSI sementara: kontrak belum menyebut kode untuk kata sandi lama yang salah.
    if (body.kata_sandi_lama && body.kata_sandi_lama !== akun.kata_sandi) {
      detail.kata_sandi_lama = 'kata sandi lama salah';
    }
    if (Object.keys(detail).length > 0) {
      return HttpResponse.json(galat('VALIDASI_GAGAL', 'Masukan tidak valid', detail), {
        status: 422,
      });
    }

    akun.kata_sandi = body.kata_sandi_baru!;
    akun.wajib_ganti_sandi = false;
    return new HttpResponse(null, { status: 204 });
  }),
];