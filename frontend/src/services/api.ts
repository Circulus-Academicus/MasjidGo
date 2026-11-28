import type { ApiResponse, ApiErrorResponse } from '@/types'

const BASE_URL = import.meta.env.VITE_API_BASE_URL || '/api/v1'

export class ApiClientError extends Error {
  status: number
  code: string
  details?: unknown

  constructor(status: number, code: string, message: string, details?: unknown) {
    super(message)
    this.name = 'ApiClientError'
    this.status = status
    this.code = code
    this.details = details
  }
}

interface RequestOptions extends RequestInit {
  params?: Record<string, string | number | boolean | undefined | null>
  token?: string
}

async function request<T>(endpoint: string, options: RequestOptions = {}): Promise<T> {
  const { params, token, headers = {}, ...customConfig } = options

  let url = `${BASE_URL}${endpoint}`
  if (params) {
    const searchParams = new URLSearchParams()
    Object.entries(params).forEach(([key, value]) => {
      if (value !== undefined && value !== null && value !== '') {
        searchParams.append(key, String(value))
      }
    })
    const queryString = searchParams.toString()
    if (queryString) {
      url += (url.includes('?') ? '&' : '?') + queryString
    }
  }

  const reqHeaders: Record<string, string> = {
    Accept: 'application/json',
    ...(headers as Record<string, string>),
  }

  // Token retrieval
  const authToken = token || localStorage.getItem('masjidgo_access_token')
  if (authToken) {
    reqHeaders['Authorization'] = `Bearer ${authToken}`
  }

  const isFormData = customConfig.body instanceof FormData
  if (!isFormData && !reqHeaders['Content-Type'] && customConfig.body) {
    reqHeaders['Content-Type'] = 'application/json'
  }

  const response = await fetch(url, {
    ...customConfig,
    headers: reqHeaders,
  })

  // Handle 204 No Content
  if (response.status === 204) {
    return {} as T
  }

  // Parse JSON
  let data: unknown
  const contentType = response.headers.get('content-type')
  if (contentType && contentType.includes('application/json')) {
    try {
      data = await response.json()
    } catch {
      data = null
    }
  } else if (contentType && (contentType.includes('spreadsheet') || contentType.includes('octet-stream'))) {
    // Binary file download
    const blob = await response.blob()
    return blob as unknown as T
  } else {
    data = await response.text()
  }

  if (!response.ok) {
    const errData = data as ApiErrorResponse | null
    const errCode = errData?.error?.code || `HTTP_${response.status}`
    const errMsg = errData?.error?.message || response.statusText || 'Terjadi kesalahan pada server'
    const errDetails = errData?.error?.details

    // If 401 Unauthorized, notify store or clean token if expired
    if (response.status === 401) {
      // Sesi kedaluwarsa
    }

    throw new ApiClientError(response.status, errCode, errMsg, errDetails)
  }

  // Backend wraps success in { data: ..., meta: ... }
  const successData = data as ApiResponse<T>
  if (successData && typeof successData === 'object' && 'data' in successData) {
    return successData.data
  }

  return data as T
}

export const api = {
  get<T>(endpoint: string, options?: RequestOptions): Promise<T> {
    return request<T>(endpoint, { method: 'GET', ...options })
  },
  post<T>(endpoint: string, body?: unknown, options?: RequestOptions): Promise<T> {
    return request<T>(endpoint, {
      method: 'POST',
      body: body instanceof FormData ? body : body ? JSON.stringify(body) : undefined,
      ...options,
    })
  },
  patch<T>(endpoint: string, body?: unknown, options?: RequestOptions): Promise<T> {
    return request<T>(endpoint, {
      method: 'PATCH',
      body: body ? JSON.stringify(body) : undefined,
      ...options,
    })
  },
  put<T>(endpoint: string, body?: unknown, options?: RequestOptions): Promise<T> {
    return request<T>(endpoint, {
      method: 'PUT',
      body: body ? JSON.stringify(body) : undefined,
      ...options,
    })
  },
  delete<T>(endpoint: string, options?: RequestOptions): Promise<T> {
    return request<T>(endpoint, { method: 'DELETE', ...options })
  },
}
