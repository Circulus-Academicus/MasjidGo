import {
  apiClient,
  clearAuthTokens,
  setStoredAccessToken,
  setStoredRefreshToken,
} from '@/services/apiClient'
import { fail, ok, type ServiceResult } from '@/services/shared'
import type { JamaahMosqueMembership, JamaahProfile } from '@/types/jamaah'
import { MIN_PASSWORD_LENGTH } from '@/utils/validators'

interface BackendUser {
  id: string
  phone: string
  email?: string
  name: string
  system_role: 'jamaah' | 'admin' | 'system'
  status: string
  created_at: string
}

interface BackendAuthResponse {
  access_token: string
  refresh_token: string
  token_type: string
  expires_in: number
  user: BackendUser
}

interface BackendRegisterResponse {
  message: string
  email: string
  user_id: string
  dev_token?: string
}

interface BackendMosqueMembership {
  mosque_id: string
  member_role: 'owner' | 'treasurer' | 'committee'
  mosque?: {
    id: string
    name: string
  }
}

function formatJoinedAt(isoDate?: string): string {
  const date = isoDate ? new Date(isoDate) : new Date()
  if (Number.isNaN(date.getTime())) return ''
  return new Intl.DateTimeFormat('id-ID', { month: 'long', year: 'numeric' }).format(date)
}

function mapUserToProfile(
  user: BackendUser,
  mosques: JamaahMosqueMembership[] = [],
): JamaahProfile {
  return {
    id: user.id,
    name: user.name,
    email: user.email ?? '',
    phone: user.phone ?? '',
    city: '',
    joinedAt: formatJoinedAt(user.created_at),
    systemRole: user.system_role,
    mosques,
    stats: { kajian: 0, tiket: 0, donasi: 0 },
  }
}

async function fetchUserMosques(): Promise<JamaahMosqueMembership[]> {
  const res = await apiClient.get<BackendMosqueMembership[]>('/me/mosques')
  if (!res.ok || !Array.isArray(res.data)) return []

  return res.data.map((m) => ({
    id: m.mosque?.id ?? m.mosque_id,
    name: m.mosque?.name ?? 'Masjid',
    role: m.member_role,
  }))
}

async function persistAuthAndBuildProfile(
  authData: BackendAuthResponse,
  persistLong: boolean,
): Promise<JamaahProfile> {
  setStoredAccessToken(authData.access_token, persistLong)
  setStoredRefreshToken(authData.refresh_token, persistLong)
  const mosques = await fetchUserMosques()
  return mapUserToProfile(authData.user, mosques)
}

export async function loginRequest(
  email: string,
  password: string,
  rememberMe = true,
): Promise<ServiceResult<JamaahProfile>> {
  if (!password) return fail('Kata sandi wajib diisi.')

  const res = await apiClient.post<BackendAuthResponse>('/auth/login', {
    email,
    password,
  })

  if (!res.ok) return res

  const profile = await persistAuthAndBuildProfile(res.data, rememberMe)
  return ok(profile)
}

export async function registerRequest(input: {
  name: string
  email: string
  phone?: string
  password: string
}): Promise<ServiceResult<JamaahProfile>> {
  if (input.password.length < MIN_PASSWORD_LENGTH) {
    return fail(`Kata sandi minimal ${MIN_PASSWORD_LENGTH} karakter.`)
  }

  const res = await apiClient.post<BackendRegisterResponse>('/auth/register', {
    name: input.name,
    email: input.email,
    phone: input.phone?.trim() || '081200000000',
    password: input.password,
  })

  if (!res.ok) return res

  // Pada mode development, backend mengembalikan dev_token untuk aktivasi otomatis.
  if (res.data.dev_token) {
    const verifyRes = await apiClient.post<BackendAuthResponse>('/auth/verify-email', {
      token: res.data.dev_token,
    })

    if (verifyRes.ok && verifyRes.data?.access_token) {
      const profile = await persistAuthAndBuildProfile(verifyRes.data, true)
      return ok(profile)
    }
  }

  return fail(
    res.data.message ||
      'Pendaftaran berhasil. Silakan cek email kamu untuk aktivasi akun sebelum masuk.',
  )
}

export async function fetchMeProfile(): Promise<ServiceResult<JamaahProfile>> {
  const res = await apiClient.get<BackendUser>('/me')
  if (!res.ok) return res

  const mosques = await fetchUserMosques()
  return ok(mapUserToProfile(res.data, mosques))
}

export async function updateMeProfile(
  patch: Pick<JamaahProfile, 'name' | 'phone' | 'city'>,
): Promise<ServiceResult<JamaahProfile>> {
  const res = await apiClient.patch<BackendUser>('/me', {
    name: patch.name,
  })
  if (!res.ok) return res

  const mosques = await fetchUserMosques()
  const profile = mapUserToProfile(res.data, mosques)
  return ok({ ...profile, city: patch.city })
}

/**
 * Meminta backend mencabut refresh token. Token dikirim di body karena token
 * lokal sudah dihapus sebelum fungsi ini dipanggil.
 */
export async function logoutRequest(refreshToken?: string | null): Promise<void> {
  if (refreshToken) {
    await apiClient
      .post('/auth/logout', { refresh_token: refreshToken }, { token: null, skipRefresh: true })
      .catch(() => undefined)
  }

  clearAuthTokens()
}

export async function changePasswordRequest(
  currentPassword: string,
  newPassword: string,
): Promise<ServiceResult<null>> {
  if (currentPassword === newPassword) {
    return fail('Kata sandi baru harus berbeda dari kata sandi saat ini.')
  }

  const res = await apiClient.put<{ message: string }>('/me/password', {
    old_password: currentPassword,
    new_password: newPassword,
  })
  if (!res.ok) return res

  return ok(null)
}

export async function forgotPasswordRequest(email: string): Promise<ServiceResult<null>> {
  if (!email) return fail('Email wajib diisi.')

  const res = await apiClient.post<{ message: string }>('/auth/forgot-password', { email })
  if (!res.ok) return res

  return ok(null)
}

export async function resetPasswordRequest(
  token: string,
  newPassword: string,
): Promise<ServiceResult<null>> {
  if (!token) return fail('Tautan reset tidak valid atau sudah kedaluwarsa.')
  if (newPassword.length < MIN_PASSWORD_LENGTH) {
    return fail(`Kata sandi minimal ${MIN_PASSWORD_LENGTH} karakter.`)
  }

  const res = await apiClient.post<{ message: string }>('/auth/reset-password', {
    token,
    new_password: newPassword,
  })
  if (!res.ok) return res

  return ok(null)
}
