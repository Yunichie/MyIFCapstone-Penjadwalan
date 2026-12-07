import type { components } from './schema';
import { useAuthStore } from '../store/authStore';

type BodyGalat = components['schemas']['Error'];

// Dev: relatif (proxy Vite -> Prism/backend). Build: VITE_API_URL mutlak.
const BASE = `${import.meta.env.VITE_API_URL ?? ''}/api/v1`;

export class ApiError extends Error {
  status: number;
  kode: string;
  detail?: Record<string, unknown>;
  retryAfter?: number;

  constructor(
    status: number,
    kode: string,
    pesan: string,
    detail?: Record<string, unknown>,
    retryAfter?: number,
  ) {
    super(pesan);
    this.name = 'ApiError';
    this.status = status;
    this.kode = kode;
    this.detail = detail;
    this.retryAfter = retryAfter;
  }
}

interface Opsi {
  method?: 'GET' | 'POST' | 'PUT' | 'PATCH';
  body?: unknown;
  /** Endpoint tanpa token (security: [] di kontrak). Tidak memicu penanganan 401/403 global. */
  publik?: boolean;
}

export async function request<T>(
  path: string,
  { method = 'GET', body, publik = false }: Opsi = {},
): Promise<T> {
  const headers: Record<string, string> = { Accept: 'application/json' };
  if (body !== undefined) headers['Content-Type'] = 'application/json';

  const { token } = useAuthStore.getState();
  if (!publik && token) headers.Authorization = `Bearer ${token}`;

  let res: Response;
  try {
    res = await fetch(`${BASE}${path}`, {
      method,
      headers,
      body: body === undefined ? undefined : JSON.stringify(body),
    });
  } catch {
    throw new ApiError(0, 'JARINGAN_GAGAL', 'Gagal terhubung ke server');
  }

  if (res.ok) {
    if (res.status === 204) return undefined as T;
    return (await res.json()) as T;
  }
  throw await bacaGalat(res, publik);
}

async function bacaGalat(res: Response, publik: boolean): Promise<ApiError> {
  let body: Partial<BodyGalat> | null;
  try {
    body = (await res.json()) as Partial<BodyGalat>;
  } catch {
    body = null;
  }
  const e = body?.error;
  const retry = Number(res.headers.get('Retry-After'));

  const galat = new ApiError(
    res.status,
    e?.kode ?? (res.status >= 500 ? 'GALAT_SERVER' : 'GALAT_TAK_DIKENAL'),
    e?.pesan ?? res.statusText,
    e?.detail,
    Number.isFinite(retry) && retry > 0 ? retry : undefined,
  );

  if (!publik) tanganiGlobal(galat);
  return galat;
}

/** 401 dan 403 GANTI_SANDI_WAJIB ditangani terpusat (D1 proposal). */
function tanganiGlobal(g: ApiError) {
  if (g.status === 401) {
    useAuthStore.getState().akhiriSesi(window.location.hash.slice(1));
    window.location.replace('#/auth/masuk');
  } else if (g.status === 403 && g.kode === 'GANTI_SANDI_WAJIB') {
    window.location.replace('#/auth/ganti-sandi');
  }
}