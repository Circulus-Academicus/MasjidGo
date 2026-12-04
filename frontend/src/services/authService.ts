import { apiClient } from '@/services/apiClient'
import type {
  ApiAuthResponse,
  ApiMessageResponse,
  ApiMosqueMember,
  ApiRegisterResponse,
  ApiUser,
} from '@/services/apiTypes'
import { fail, ok, type ServiceResult } from '@/services/shared'
import { MIN_PASSWORD_LENGTH } from '@/utils/validators'

export type LoginResult = {
  user: ApiUser
  accessToken: string
  refreshToken: string
  expiresIn: number
}

export async function loginRequest(input: {
  email: string
  password: string
  captchaToken?: string
}): Promise<ServiceResult<LoginResult>> {
  if (!input.password) return fail('Kata sandi wajib diisi.')

  const result = await apiClient.post<ApiAuthResponse>(
    '/auth/login',
    {
      email: input.email.trim(),
      password: input.password,
      captcha_token: input.captchaToken || undefined,
    },
    { captchaToken: input.captchaToken, skipRefresh: true },
  )

  if (!result.ok) return result

  if (!result.data.access_token || !result.data.refresh_token) {
    return fail('Server tidak mengirim token sesi. Silakan coba lagi.')
  }

  return ok({
    user: result.data.user,
    accessToken: result.data.access_token,
    refreshToken: result.data.refresh_token,
    expiresIn: result.data.expires_in,
  })
}

export async function registerRequest(input: {
  name: string
  phone: string
  email: string
  password: string
  captchaToken?: string
}): Promise<ServiceResult<ApiRegisterResponse>> {
  if (input.password.length < MIN_PASSWORD_LENGTH) {
    return fail(`Kata sandi minimal ${MIN_PASSWORD_LENGTH} karakter.`)
  }

  return apiClient.post<ApiRegisterResponse>(
    '/auth/register',
    {
      name: input.name.trim(),
      phone: input.phone.trim(),
      email: input.email.trim(),
      password: input.password,
      captcha_token: input.captchaToken || undefined,
    },
    { captchaToken: input.captchaToken, skipRefresh: true },
  )
}

export async function verifyEmailRequest(
  token: string,
): Promise<ServiceResult<string>> {
  if (!token) return fail('Tautan verifikasi tidak valid atau sudah kedaluwarsa.')

  const result = await apiClient.post<ApiMessageResponse>(
    '/auth/verify-email',
    { token },
    { skipRefresh: true },
  )

  if (!result.ok) return result

  return ok(result.data?.message ?? 'Email berhasil diverifikasi.')
}

export async function resendVerificationRequest(
  email: string,
  captchaToken?: string,
): Promise<ServiceResult<string>> {
  const result = await apiClient.post<ApiMessageResponse>(
    '/auth/resend-verification',
    { email: email.trim(), captcha_token: captchaToken || undefined },
    { captchaToken, skipRefresh: true },
  )

  if (!result.ok) return result

  return ok(result.data?.message ?? 'Email aktivasi telah dikirim ulang.')
}

export async function fetchProfileRequest(): Promise<ServiceResult<ApiUser>> {
  return apiClient.get<ApiUser>('/me')
}

export async function fetchMyMosquesRequest(): Promise<ServiceResult<ApiMosqueMember[] | null>> {
  return apiClient.get<ApiMosqueMember[] | null>('/me/mosques')
}

export async function updateProfileRequest(patch: {
  name?: string
  email?: string
  last_lat?: number
  last_lng?: number
}): Promise<ServiceResult<ApiUser>> {
  return apiClient.patch<ApiUser>('/me', patch)
}

export async function changePasswordRequest(
  currentPassword: string,
  newPassword: string,
): Promise<ServiceResult<null>> {
  if (currentPassword === newPassword) {
    return fail('Kata sandi baru harus berbeda dari kata sandi saat ini.')
  }

  if (newPassword.length < MIN_PASSWORD_LENGTH) {
    return fail(`Kata sandi minimal ${MIN_PASSWORD_LENGTH} karakter.`)
  }

  const result = await apiClient.put<ApiMessageResponse>('/me/password', {
    old_password: currentPassword,
    new_password: newPassword,
  })

  if (!result.ok) return result

  return ok(null)
}

export async function forgotPasswordRequest(
  email: string,
): Promise<ServiceResult<{ devToken?: string }>> {
  if (!email) return fail('Email wajib diisi.')

  const result = await apiClient.post<ApiMessageResponse>(
    '/auth/forgot-password',
    { email: email.trim() },
    { skipRefresh: true },
  )

  if (!result.ok) return result

  return ok({ devToken: result.data?.dev_token })
}

export async function resetPasswordRequest(
  token: string,
  newPassword: string,
): Promise<ServiceResult<null>> {
  if (!token) return fail('Tautan reset tidak valid atau sudah kedaluwarsa.')

  if (newPassword.length < MIN_PASSWORD_LENGTH) {
    return fail(`Kata sandi minimal ${MIN_PASSWORD_LENGTH} karakter.`)
  }

  const result = await apiClient.post<ApiMessageResponse>(
    '/auth/reset-password',
    { token, new_password: newPassword },
    { skipRefresh: true },
  )

  if (!result.ok) return result

  return ok(null)
}

/** Logout backend bersifat idempoten. Access & refresh token digunakan untuk pencabutan sesi. */
export async function logoutRequest(
  refreshToken?: string | null,
  accessToken?: string | null,
): Promise<void> {
  await apiClient
    .post<ApiMessageResponse>(
      '/auth/logout',
      refreshToken ? { refresh_token: refreshToken } : undefined,
      {
        skipRefresh: true,
        ...(accessToken ? { token: accessToken } : {}),
      },
    )
    .catch(() => undefined)
}
