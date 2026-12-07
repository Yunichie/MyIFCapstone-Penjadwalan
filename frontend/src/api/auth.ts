import type { components } from './schema';
import { request } from './client';

export type PermintaanMasuk = components['schemas']['PermintaanMasuk'];
export type Token = components['schemas']['Token'];
export type PermintaanGantiSandi = components['schemas']['PermintaanGantiSandi'];

// POST /api/v1/auth/masuk (operationId: masuk) — publik, tanpa Bearer.
export const masuk = (body: PermintaanMasuk) =>
  request<Token>('/auth/masuk', { method: 'POST', body, publik: true });

// POST /api/v1/auth/ganti-sandi (operationId: gantiSandi) — Bearer; respons 204 tanpa isi.
export const gantiSandi = (body: PermintaanGantiSandi) =>
  request<void>('/auth/ganti-sandi', { method: 'POST', body });