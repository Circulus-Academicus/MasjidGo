import { fail, ok, type ServiceResult } from '@/services/shared'

const DEFAULT_API_BASE_URL = 'http://localhost:8080/api/v1'
const ACCESS_TOKEN_KEY = 'masjidgo:access_token'

export const API_BASE_URL = (import.meta.env.VITE_API_BASE_URL || DEFAULT_API_BASE_URL).replace(
  /\/+$/,
  '',
)

export interface ApiRequestOptions extends Omit<RequestInit, 'body' | 'headers'> {
  body?: unknown
  headers?: Record<string, string>
  token?: string | null
  idempotencyKey?: string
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

export function getStoredAccessToken(): string | null {
  if (typeof window === 'undefined') return null

  try {
    return (
      window.localStorage.getItem(ACCESS_TOKEN_KEY) ??
      window.sessionStorage.getItem(ACCESS_TOKEN_KEY)
    )
  } catch {
    return null
  }
}

export function setStoredAccessToken(token: string | null, persistLong = true): void {
  if (typeof window === 'undefined') return

  try {
    window.localStorage.removeItem(ACCESS_TOKEN_KEY)
    window.sessionStorage.removeItem(ACCESS_TOKEN_KEY)

    if (token) {
      const storage = persistLong ? window.localStorage : window.sessionStorage
      storage.setItem(ACCESS_TOKEN_KEY, token)
    }
  } catch {
    // Abaikan bila penyimpanan peramban diblokir.
  }
}

export function buildApiUrl(path: string): string {
  const normalizedPath = path.startsWith('/') ? path : `/${path}`
  return `${API_BASE_URL}${normalizedPath}`
}

/**
 * HTTP client berbasis Fetch untuk berkomunikasi dengan backend MasjidGo (`/api/v1`).
 * Otomatis menyertakan header `Content-Type`, `Authorization` (Bearer token), dan `Idempotency-Key` bila ada.
 */
export async function apiRequest<T>(
  path: string,
  options: ApiRequestOptions = {},
): Promise<ServiceResult<T>> {
  const { body, headers = {}, token, idempotencyKey, ...rest } = options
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

  let serializedBody: BodyInit | undefined
  if (body instanceof FormData) {
    serializedBody = body
  } else if (body !== undefined) {
    requestHeaders['Content-Type'] = requestHeaders['Content-Type'] ?? 'application/json'
    serializedBody = JSON.stringify(body)
  }

  try {
    const response = await fetch(buildApiUrl(path), {
      ...rest,
      headers: requestHeaders,
      body: serializedBody,
    })

    const contentType = response.headers.get('content-type') ?? ''
    const isJson = contentType.includes('application/json')
    const payload: unknown = isJson ? await response.json() : null

    if (!response.ok) {
      const errMessage =
        (payload as ApiErrorEnvelope | null)?.error?.message ??
        `Permintaan gagal dengan status ${response.status}.`
      return fail(errMessage)
    }

    if (payload && typeof payload === 'object' && 'data' in payload) {
      return ok((payload as ApiSuccessEnvelope<T>).data)
    }

    return ok(payload as T)
  } catch {
    return fail('Tidak dapat terhubung ke server. Periksa koneksimu lalu coba lagi.')
  }
}

export const apiClient = {
  baseUrl: API_BASE_URL,
  get: <T>(path: string, options?: Omit<ApiRequestOptions, 'method' | 'body'>) =>
    apiRequest<T>(path, { ...options, method: 'GET' }),
  post: <T>(path: string, body?: unknown, options?: Omit<ApiRequestOptions, 'method' | 'body'>) =>
    apiRequest<T>(path, { ...options, method: 'POST', body }),
  put: <T>(path: string, body?: unknown, options?: Omit<ApiRequestOptions, 'method' | 'body'>) =>
    apiRequest<T>(path, { ...options, method: 'PUT', body }),
  patch: <T>(path: string, body?: unknown, options?: Omit<ApiRequestOptions, 'method' | 'body'>) =>
    apiRequest<T>(path, { ...options, method: 'PATCH', body }),
  delete: <T>(path: string, options?: Omit<ApiRequestOptions, 'method' | 'body'>) =>
    apiRequest<T>(path, { ...options, method: 'DELETE' }),
}
