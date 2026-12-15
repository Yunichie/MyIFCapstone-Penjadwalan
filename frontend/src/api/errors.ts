/**
 * Client-only codes for failures that carry no { error } body from the server.
 * Same style as the backend codes (internal/apperr): Indonesian UPPER_SNAKE_CASE.
 * Server codes (VALIDASI_GAGAL, BENTROK_RUANG, ...) are used as-is.
 */
export const CODE_NETWORK_ERROR = 'JARINGAN_GAGAL'
export const CODE_UNKNOWN_RESPONSE = 'RESPONS_TIDAK_DIKENAL'

/**
 * Uniform error from the API layer, built from { error: { kode, pesan, detail? } }.
 * `kode`, `pesan`, and `detail` keep the contract's field names.
 */
export class ApiError extends Error {
  /** HTTP status; 0 when the request never reached the server. */
  readonly status: number
  readonly kode: string
  readonly pesan: string
  readonly detail?: Record<string, unknown>
  /** Seconds from the Retry-After header (429), when readable. */
  readonly retryAfter?: number

  constructor(args: {
    status: number
    kode: string
    pesan: string
    detail?: Record<string, unknown>
    retryAfter?: number
  }) {
    super(args.pesan)
    this.name = 'ApiError'
    this.status = args.status
    this.kode = args.kode
    this.pesan = args.pesan
    this.detail = args.detail
    this.retryAfter = args.retryAfter
  }
}

export function isApiError(error: unknown): error is ApiError {
  return error instanceof ApiError
}