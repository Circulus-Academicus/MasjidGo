import { notifySessionExpired } from '@/services/sessionSync'
import { fail, ok, type ServiceResult } from '@/services/shared'

const DEFAULT_API_BASE_URL = '/api/v1'
const ACCESS_TOKEN_KEY = 'masjidgo:access_token'
const REFRESH_TOKEN_KEY = 'masjidgo:refresh_token'

export const API_BASE_URL = (
  import.meta.env.VITE_API_BASE_URL || DEFAULT_API_BASE_URL
).replace(/\/+$/, '')

export interface ApiRequestOptions extends Omit<RequestInit, 'body' | 'headers'> {
  body?: unknown
  headers?: Record<string, string>
  token?: string | null
  idempotencyKey?: string
  captchaToken?: string
  /** Jangan mencoba refresh token pada request ini. */
  skipRefresh?: boolean
}

interface ApiSuccessEnvelope<T> {
  data: T
  meta?: Record<string, unknown>
}

interface ApiErrorEnvelope {
  error?: {
    code?: string
    message?: string
    details?: unknown
  }
}

function getStorage(kind: 'local' | 'session'): Storage | null {
  if (typeof window === 'undefined') return null

  try {
    return kind === 'local' ? window.localStorage : window.sessionStorage
  } catch {
    return null
  }
}

function readToken(key: string): string | null {
  for (const kind of ['local', 'session'] as const) {
    try {
      const token = getStorage(kind)?.getItem(key)
      if (token) return token
    } catch {
      // Penyimpanan diblokir: abaikan.
    }
  }

  return null
}

function writeToken(
  key: string,
  token: string | null,
  persistLong = true,
): void {
  if (typeof window === 'undefined') return

  try {
    window.localStorage.removeItem(key)
    window.sessionStorage.removeItem(key)

    if (token) {
      const storage = persistLong ? window.localStorage : window.sessionStorage
      storage.setItem(key, token)
    }
  } catch {
    // Abaikan bila penyimpanan peramban diblokir.
  }
}

export function getStoredAccessToken(): string | null {
  return readToken(ACCESS_TOKEN_KEY)
}

export function getStoredRefreshToken(): string | null {
  return readToken(REFRESH_TOKEN_KEY)
}

export function setStoredAccessToken(
  token: string | null,
  persistLong = true,
): void {
  writeToken(ACCESS_TOKEN_KEY, token, persistLong)
}

export function setStoredRefreshToken(
  token: string | null,
  persistLong = true,
): void {
  writeToken(REFRESH_TOKEN_KEY, token, persistLong)
}

export function setStoredTokens(
  tokens: {
    accessToken?: string | null
    refreshToken?: string | null
  },
  persistLong = true,
): void {
  if (tokens.accessToken !== undefined) {
    setStoredAccessToken(tokens.accessToken, persistLong)
  }

  if (tokens.refreshToken !== undefined) {
    setStoredRefreshToken(tokens.refreshToken, persistLong)
  }
}

export function clearStoredTokens(): void {
  setStoredAccessToken(null)
  setStoredRefreshToken(null)
}

/** Alias untuk kompatibilitas dengan pemanggil dari versi main. */
export const clearAuthTokens = clearStoredTokens

export function buildApiUrl(path: string): string {
  if (/^https?:\/\//i.test(path)) return path

  const normalizedPath = path.startsWith('/') ? path : `/${path}`
  return `${API_BASE_URL}${normalizedPath}`
}

function readErrorMessage(payload: unknown, status: number): string {
  return (
    (payload as ApiErrorEnvelope | null)?.error?.message ??
    `Permintaan gagal dengan status ${status}.`
  )
}

/**
 * Refresh token sekali untuk banyak request yang gagal bersamaan.
 * Backend memutar refresh token, jadi hasilnya harus disimpan.
 */
let refreshInFlight: Promise<string | null> | null = null

async function refreshAccessToken(): Promise<string | null> {
  if (refreshInFlight) return refreshInFlight

  const refreshToken = getStoredRefreshToken()

  if (!refreshToken) {
    notifySessionExpired()
    return null
  }

  let persistLong = false

  try {
    persistLong =
      typeof window !== 'undefined' &&
      window.localStorage.getItem(REFRESH_TOKEN_KEY) !== null
  } catch {
    // Gunakan session storage jika local storage tidak tersedia.
  }

  refreshInFlight = (async () => {
    try {
      const response = await fetch(buildApiUrl('/auth/refresh'), {
        method: 'POST',
        headers: {
          Accept: 'application/json',
          'Content-Type': 'application/json',
        },
        body: JSON.stringify({ refresh_token: refreshToken }),
      })

      if (!response.ok) {
        clearStoredTokens()

        // Penolakan server mengakhiri sesi.
        // Gangguan server 5xx tidak langsung mengakhiri sesi.
        if (response.status < 500) {
          notifySessionExpired()
        }

        return null
      }

      const payload = (await response.json()) as ApiSuccessEnvelope<{
        access_token?: string
        refresh_token?: string
      }>

      const nextAccess = payload?.data?.access_token
      const nextRefresh = payload?.data?.refresh_token

      if (!nextAccess) {
        clearStoredTokens()
        notifySessionExpired()
        return null
      }

      setStoredAccessToken(nextAccess, persistLong)

      if (nextRefresh) {
        setStoredRefreshToken(nextRefresh, persistLong)
      }

      return nextAccess
    } catch {
      return null
    } finally {
      refreshInFlight = null
    }
  })()

  return refreshInFlight
}

/**
 * HTTP client berbasis Fetch untuk backend MasjidGo (`/api/v1`).
 * Mendukung Authorization, Idempotency-Key, CAPTCHA, dan refresh token.
 */
export async function apiRequest<T>(
  path: string,
  options: ApiRequestOptions = {},
): Promise<ServiceResult<T>> {
  const {
    body,
    headers = {},
    token,
    idempotencyKey,
    captchaToken,
    skipRefresh = false,
    ...rest
  } = options

  const requestHeaders: Record<string, string> = {
    Accept: 'application/json',
    ...headers,
  }

  const bearerToken = token === undefined ? getStoredAccessToken() : token

  if (bearerToken) {
    requestHeaders.Authorization = `Bearer ${bearerToken}`
  }

  if (idempotencyKey) {
    requestHeaders['Idempotency-Key'] = idempotencyKey
  }

  if (captchaToken) {
    requestHeaders['X-Captcha-Token'] = captchaToken
  }

  let serializedBody: BodyInit | undefined

  if (body instanceof FormData) {
    serializedBody = body
  } else if (body !== undefined) {
    requestHeaders['Content-Type'] =
      requestHeaders['Content-Type'] ?? 'application/json'

    serializedBody = JSON.stringify(body)
  }

  try {
    let response = await fetch(buildApiUrl(path), {
      ...rest,
      headers: requestHeaders,
      body: serializedBody,
    })

    if (
      response.status === 401 &&
      !skipRefresh &&
      token === undefined &&
      !path.startsWith('/auth/')
    ) {
      const nextToken = await refreshAccessToken()

      if (nextToken) {
        requestHeaders.Authorization = `Bearer ${nextToken}`

        response = await fetch(buildApiUrl(path), {
          ...rest,
          headers: requestHeaders,
          body: serializedBody,
        })
      }
    }

    const contentType = response.headers.get('content-type') ?? ''
    const isJson = contentType.includes('application/json')
    const payload: unknown = isJson ? await response.json() : null

    if (!response.ok) {
      return fail(readErrorMessage(payload, response.status))
    }

    if (payload && typeof payload === 'object' && 'data' in payload) {
      return ok((payload as ApiSuccessEnvelope<T>).data)
    }

    return ok(payload as T)
  } catch {
    return fail(
      'Tidak dapat terhubung ke server. Periksa koneksimu lalu coba lagi.',
    )
  }
}

export const apiClient = {
  baseUrl: API_BASE_URL,

  get: <T>(
    path: string,
    options?: Omit<ApiRequestOptions, 'method' | 'body'>,
  ) => apiRequest<T>(path, { ...options, method: 'GET' }),

  post: <T>(
    path: string,
    body?: unknown,
    options?: Omit<ApiRequestOptions, 'method' | 'body'>,
  ) => apiRequest<T>(path, { ...options, method: 'POST', body }),

  put: <T>(
    path: string,
    body?: unknown,
    options?: Omit<ApiRequestOptions, 'method' | 'body'>,
  ) => apiRequest<T>(path, { ...options, method: 'PUT', body }),

  patch: <T>(
    path: string,
    body?: unknown,
    options?: Omit<ApiRequestOptions, 'method' | 'body'>,
  ) => apiRequest<T>(path, { ...options, method: 'PATCH', body }),

  delete: <T>(
    path: string,
    options?: Omit<ApiRequestOptions, 'method' | 'body'>,
  ) => apiRequest<T>(path, { ...options, method: 'DELETE' }),
}
