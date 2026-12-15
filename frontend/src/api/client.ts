// The only place that calls fetch (FE-06). Components use the per-tag
// functions (auth.ts, schedules.ts, ...), not this module directly.
import { useSession } from '@/store/session'
import { ApiError, CODE_NETWORK_ERROR, CODE_UNKNOWN_RESPONSE } from './errors'

/** Empty in development (relative path through the Vite proxy); absolute in production builds. */
const BASE_URL = `${(import.meta.env.VITE_API_URL ?? '').replace(/\/+$/, '')}/api/v1`

type QueryValue = string | number | boolean | readonly string[] | null | undefined

export interface RequestOptions {
  method?: 'GET' | 'POST' | 'PUT' | 'PATCH'
  query?: Record<string, QueryValue>
  /** JSON body (application/json). */
  json?: unknown
  /** Raw CSV body (text/csv), for imports. */
  csv?: string
  /** Only for POST /auth/masuk: no Authorization header, and a 401 does not end the session. */
  skipAuth?: boolean
  signal?: AbortSignal
}

// The 403 DILARANG handler is registered from inside the router (see
// src/app/Root.tsx) so this client does not depend on the router module.
let forbiddenHandler: (() => void) | null = null

export function setForbiddenHandler(handler: (() => void) | null): void {
  forbiddenHandler = handler
}

function buildUrl(path: string, query?: Record<string, QueryValue>): string {
  const params = new URLSearchParams()
  for (const [key, value] of Object.entries(query ?? {})) {
    if (value === undefined || value === null || value === '') continue
    // Arrays are comma-separated (style: form, explode: false), e.g. panel=D01,D04
    params.set(key, Array.isArray(value) ? value.join(',') : String(value))
  }
  const qs = params.toString()
  return `${BASE_URL}${path}${qs ? `?${qs}` : ''}`
}

function toSeconds(value: unknown): number | undefined {
  if (value === null || value === undefined || value === '') return undefined
  const seconds = Number(value)
  return Number.isFinite(seconds) && seconds >= 0 ? seconds : undefined
}

/**
 * Seconds to wait after a 429: the Retry-After header first, then the body's
 * `detail.retry_after`. Without Access-Control-Expose-Headers the header is not
 * readable cross-origin (production build), but the backend also sends it in the body.
 */
function readRetryAfter(res: Response, detail?: Record<string, unknown>): number | undefined {
  return toSeconds(res.headers.get('Retry-After')) ?? toSeconds(detail?.retry_after)
}

async function toApiError(res: Response): Promise<ApiError> {
  let body: unknown = null
  try {
    body = await res.json()
  } catch {
    // body is not JSON (e.g. a proxy/nginx error page)
  }
  const err = (body as { error?: { kode?: unknown; pesan?: unknown; detail?: unknown } } | null)?.error
  if (err && typeof err.kode === 'string' && typeof err.pesan === 'string') {
    const detail = err.detail && typeof err.detail === 'object' ? (err.detail as Record<string, unknown>) : undefined
    return new ApiError({
      status: res.status,
      kode: err.kode,
      pesan: err.pesan,
      detail,
      retryAfter: readRetryAfter(res, detail),
    })
  }
  return new ApiError({
    status: res.status,
    kode: CODE_UNKNOWN_RESPONSE,
    pesan: 'Respons server tidak dikenal',
  })
}

/** Central 401/403 handling as a last line of defence; the server remains the enforcer. */
function handleCentrally(error: ApiError, skipAuth: boolean): void {
  if (error.status === 401 && !skipAuth) {
    useSession.getState().expire()
  } else if (error.status === 403 && error.kode === 'GANTI_SANDI_WAJIB') {
    useSession.getState().markMustChangePassword()
  } else if (error.status === 403 && error.kode === 'DILARANG') {
    forbiddenHandler?.()
  }
}

async function send(path: string, options: RequestOptions): Promise<Response> {
  const { method = 'GET', query, json, csv, skipAuth = false, signal } = options
  const headers = new Headers({ Accept: 'application/json' })
  let body: BodyInit | undefined

  if (json !== undefined) {
    headers.set('Content-Type', 'application/json')
    body = JSON.stringify(json)
  } else if (csv !== undefined) {
    headers.set('Content-Type', 'text/csv')
    body = csv
  }

  if (!skipAuth) {
    const token = useSession.getState().session?.token
    if (token) headers.set('Authorization', `Bearer ${token}`)
  }

  let res: Response
  try {
    res = await fetch(buildUrl(path, query), { method, headers, body, signal })
  } catch (e) {
    if (e instanceof DOMException && e.name === 'AbortError') throw e
    throw new ApiError({
      status: 0,
      kode: CODE_NETWORK_ERROR,
      pesan: 'Tidak dapat terhubung ke server',
    })
  }

  if (!res.ok) {
    const error = await toApiError(res)
    handleCentrally(error, skipAuth)
    throw error
  }
  return res
}

/** Request with a JSON response. A 204 resolves to undefined. */
export async function request<T>(path: string, options: RequestOptions = {}): Promise<T> {
  const res = await send(path, options)
  if (res.status === 204) return undefined as T
  return (await res.json()) as T
}

/** Request with a file response (CSV export), fetched with the token and returned as a blob. */
export async function requestBlob(
  path: string,
  options: RequestOptions = {},
): Promise<{ blob: Blob; filename: string | null }> {
  const res = await send(path, options)
  const disposition = res.headers.get('Content-Disposition') ?? ''
  const match = /filename="?([^";]+)"?/i.exec(disposition)
  return { blob: await res.blob(), filename: match ? match[1] : null }
}