import { isApiError } from '@/api/errors'

export const NETWORK_ERROR_MESSAGE = 'Tidak dapat terhubung ke server. Periksa koneksi lalu coba lagi.'

/**
 * Text to show for a failed request: the server's `pesan` for 4xx (it is written for users),
 * a general message for network failures and 5xx, which the user cannot fix.
 */
export function errorMessage(error: unknown, fallback = NETWORK_ERROR_MESSAGE): string {
  return isApiError(error) && error.status !== 0 && error.status < 500 ? error.pesan : fallback
}