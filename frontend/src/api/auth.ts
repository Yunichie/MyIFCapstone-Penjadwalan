// Contract tag: autentikasi
import { request } from './client'
import type { PermintaanGantiSandi, PermintaanMasuk, Token } from './types'

/** POST /auth/masuk (BASE-01). A 401 here means wrong credentials, not an expired session. */
export function login(body: PermintaanMasuk, signal?: AbortSignal): Promise<Token> {
  return request<Token>('/auth/masuk', { method: 'POST', json: body, skipAuth: true, signal })
}

/** POST /auth/ganti-sandi → 204. */
export function changePassword(body: PermintaanGantiSandi): Promise<void> {
  return request<void>('/auth/ganti-sandi', { method: 'POST', json: body })
}