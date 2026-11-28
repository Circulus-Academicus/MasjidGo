import { api } from './api'
import type { AuthResponse, User, MosqueMember } from '@/types'

export interface RegisterPayload {
  name: string
  phone: string
  email: string
  password: string
  captcha_token?: string
}

export interface RegisterResult {
  message: string
  email: string
  user_id: string
}

export interface LoginPayload {
  email?: string
  phone?: string
  password: string
  captcha_token?: string
}

export interface UpdateProfilePayload {
  name?: string
  email?: string
  last_lat?: number
  last_lng?: number
}

export interface ChangePasswordPayload {
  old_password: string
  new_password: string
}

export const authService = {
  register(payload: RegisterPayload): Promise<RegisterResult> {
    return api.post<RegisterResult>('/auth/register', payload)
  },

  login(payload: LoginPayload): Promise<AuthResponse> {
    return api.post<AuthResponse>('/auth/login', payload)
  },

  verifyEmail(token: string): Promise<AuthResponse> {
    return api.get<AuthResponse>('/auth/verify-email', { params: { token } })
  },

  resendVerification(email: string, captcha_token?: string): Promise<{ message: string }> {
    return api.post<{ message: string }>('/auth/resend-verification', { email, captcha_token })
  },

  refreshToken(refreshToken: string): Promise<AuthResponse> {
    return api.post<AuthResponse>('/auth/refresh', { refresh_token: refreshToken })
  },

  logout(): Promise<{ message: string }> {
    return api.post<{ message: string }>('/auth/logout')
  },

  getMe(): Promise<User> {
    return api.get<User>('/me/')
  },

  updateMe(payload: UpdateProfilePayload): Promise<User> {
    return api.patch<User>('/me/', payload)
  },

  getMyMosques(): Promise<MosqueMember[]> {
    return api.get<MosqueMember[]>('/me/mosques')
  },

  changePassword(payload: ChangePasswordPayload): Promise<{ message: string }> {
    return api.put<{ message: string }>('/me/password', payload)
  },
}
