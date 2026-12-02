import { computed, ref } from 'vue'
import { defineStore } from 'pinia'

import { guestProfile } from '@/mocks/profile'
import { clearAuthTokens, getStoredAccessToken, getStoredRefreshToken } from '@/services/apiClient'
import {
  changePasswordRequest,
  fetchMeProfile,
  forgotPasswordRequest,
  loginRequest,
  logoutRequest,
  registerRequest,
  resetPasswordRequest,
  updateMeProfile,
} from '@/services/authService'
import { broadcastLogout } from '@/services/sessionSync'
import type { ServiceResult } from '@/services/shared'
import type { JamaahProfile } from '@/types/jamaah'

const SESSION_KEY = 'masjidgo:session'

type StorageKind = 'local' | 'session'

function getStorage(kind: StorageKind): Storage | null {
  try {
    return kind === 'local' ? window.localStorage : window.sessionStorage
  } catch {
    // Penyimpanan diblokir (mis. mode privat tertentu).
    return null
  }
}

function isProfile(value: unknown): value is JamaahProfile {
  if (typeof value !== 'object' || value === null) return false

  const candidate = value as Record<string, unknown>

  return (
    typeof candidate.name === 'string' &&
    typeof candidate.email === 'string' &&
    typeof candidate.stats === 'object' &&
    candidate.stats !== null
  )
}

function readSession(): { user: JamaahProfile; remember: boolean } | null {
  const kinds: StorageKind[] = ['local', 'session']

  for (const kind of kinds) {
    try {
      const raw = getStorage(kind)?.getItem(SESSION_KEY)

      if (!raw) continue

      const parsed: unknown = JSON.parse(raw)

      if (isProfile(parsed)) return { user: parsed, remember: kind === 'local' }
    } catch {
      // Data sesi rusak: abaikan dan anggap belum masuk.
    }
  }

  return null
}

function writeSession(user: JamaahProfile, remember: boolean) {
  clearSession()

  try {
    getStorage(remember ? 'local' : 'session')?.setItem(SESSION_KEY, JSON.stringify(user))
  } catch {
    // Gagal menyimpan: sesi tetap aktif selama halaman terbuka.
  }
}

function clearSession() {
  for (const kind of ['local', 'session'] as const) {
    try {
      getStorage(kind)?.removeItem(SESSION_KEY)
    } catch {
      // Diabaikan.
    }
  }
}

/**
 * Sesi jamaah. Hanya data profil yang disimpan di perangkat; kata sandi tidak
 * pernah disimpan. Verifikasi sesungguhnya dilakukan backend lewat `authService`.
 */
export const useAuthStore = defineStore('auth', () => {
  const saved = readSession()

  const user = ref<JamaahProfile | null>(saved?.user ?? null)
  const remember = ref(saved?.remember ?? true)

  const isLoggedIn = computed(() => user.value !== null)

  /** Profil aktif; berisi data kosong bila belum masuk. */
  const profile = computed(() => user.value ?? guestProfile)

  function startSession(next: JamaahProfile, persistLong: boolean) {
    user.value = next
    remember.value = persistLong
    writeSession(next, persistLong)
  }

  async function login(
    email: string,
    password: string,
    rememberMe: boolean,
  ): Promise<ServiceResult<JamaahProfile>> {
    const result = await loginRequest(email, password, rememberMe)

    if (result.ok) startSession(result.data, rememberMe)

    return result
  }

  async function register(input: {
    name: string
    email: string
    phone?: string
    password: string
  }): Promise<ServiceResult<JamaahProfile>> {
    const result = await registerRequest(input)

    if (result.ok) startSession(result.data, true)

    return result
  }

  async function refreshProfile(): Promise<void> {
    if (!getStoredAccessToken()) return

    const result = await fetchMeProfile()
    if (result.ok) {
      startSession(result.data, remember.value)
    }
  }

  if (getStoredAccessToken()) {
    void refreshProfile()
  }

  /**
   * Keluar: refresh token diambil dulu sebelum dihapus supaya backend bisa
   * mencabutnya, lalu tab lain diberi tahu agar ikut keluar.
   */
  function logout(options?: { broadcast?: boolean }) {
    const refreshToken = getStoredRefreshToken()

    user.value = null
    clearSession()
    clearAuthTokens()
    void logoutRequest(refreshToken)

    if (options?.broadcast !== false) broadcastLogout()
  }

  async function updateProfile(patch: Pick<JamaahProfile, 'name' | 'phone' | 'city'>) {
    if (!user.value) return

    const next = { ...user.value, ...patch }
    user.value = next
    writeSession(next, remember.value)

    if (getStoredAccessToken()) {
      const result = await updateMeProfile(patch)
      if (result.ok) {
        const merged = { ...result.data, city: patch.city || result.data.city }
        user.value = merged
        writeSession(merged, remember.value)
      }
    }
  }

  function changePassword(currentPassword: string, newPassword: string) {
    return changePasswordRequest(currentPassword, newPassword)
  }

  function requestPasswordReset(email: string) {
    return forgotPasswordRequest(email.trim())
  }

  function resetPassword(token: string, newPassword: string) {
    return resetPasswordRequest(token, newPassword)
  }

  return {
    user,
    isLoggedIn,
    profile,
    login,
    register,
    refreshProfile,
    logout,
    updateProfile,
    changePassword,
    requestPasswordReset,
    resetPassword,
  }
})
