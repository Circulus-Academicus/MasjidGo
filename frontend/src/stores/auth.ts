import { computed, ref } from 'vue'
import { defineStore } from 'pinia'

import { guestProfile } from '@/mocks/profile'
import {
  clearStoredTokens,
  getStoredAccessToken,
  getStoredRefreshToken,
  setStoredTokens,
} from '@/services/apiClient'
import type { ApiRegisterResponse } from '@/services/apiTypes'
import {
  changePasswordRequest,
  fetchMyMosquesRequest,
  fetchProfileRequest,
  forgotPasswordRequest,
  loginRequest,
  logoutRequest,
  registerRequest,
  resendVerificationRequest,
  resetPasswordRequest,
  updateProfileRequest,
  verifyEmailRequest,
} from '@/services/authService'
import { mapApiMosqueMembers, mapApiUser } from '@/services/mappers'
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
 * Sesi jamaah. Profil disimpan di perangkat untuk tampilan cepat, sedangkan
 * sesi sesungguhnya memakai access/refresh token dari backend. Kata sandi tidak
 * pernah disimpan.
 */
export const useAuthStore = defineStore('auth', () => {
  const saved = readSession()

  const user = ref<JamaahProfile | null>(saved?.user ?? null)
  const remember = ref(saved?.remember ?? true)
  let hasHydrated = false
  let hydratePromise: Promise<void> | null = null

  const isLoggedIn = computed(() => user.value !== null)

  /** Profil aktif; berisi data kosong bila belum masuk. */
  const profile = computed(() => user.value ?? guestProfile)

  function startSession(
    next: JamaahProfile,
    tokens: { accessToken: string; refreshToken: string },
    persistLong: boolean,
  ) {
    user.value = next
    remember.value = persistLong
    setStoredTokens(tokens, persistLong)
    writeSession(next, persistLong)
  }

  async function login(
    email: string,
    password: string,
    rememberMe: boolean,
    captchaToken?: string,
  ): Promise<ServiceResult<JamaahProfile>> {
    const result = await loginRequest({ email, password, captchaToken })

    if (!result.ok) return result

    const mapped = mapApiUser(result.data.user)

    startSession(
      mapped,
      {
        accessToken: result.data.accessToken,
        refreshToken: result.data.refreshToken,
      },
      rememberMe,
    )

    const mosquesResult = await fetchMyMosquesRequest()
    if (mosquesResult.ok && user.value) {
      user.value = {
        ...user.value,
        mosques: mapApiMosqueMembers(mosquesResult.data),
      }
      writeSession(user.value, remember.value)
    }

    hasHydrated = true

    return { ok: true, data: user.value ?? mapped }
  }

  /**
   * Registrasi tidak langsung membuat sesi: backend mengirim tautan verifikasi
   * email lebih dulu. Pemanggil mengarahkan pengguna ke halaman verifikasi.
   */
  async function register(input: {
    name: string
    phone: string
    email: string
    password: string
    captchaToken?: string
  }): Promise<ServiceResult<ApiRegisterResponse>> {
    return registerRequest(input)
  }

  async function verifyEmail(token: string): Promise<ServiceResult<string>> {
    return verifyEmailRequest(token)
  }

  async function resendVerification(
    email: string,
    captchaToken?: string,
  ): Promise<ServiceResult<string>> {
    return resendVerificationRequest(email, captchaToken)
  }

  /** Muat ulang profil dan keanggotaan masjid dari server. */
  async function hydrate(): Promise<void> {
    if (!user.value && !getStoredAccessToken()) {
      hasHydrated = true
      return
    }

    // Sesi lama tanpa token (mis. dari versi dummy) tidak bisa dipakai lagi.
    if (!getStoredAccessToken()) {
      user.value = null
      clearSession()
      clearStoredTokens()
      hasHydrated = true
      return
    }

    const [profileResult, mosquesResult] = await Promise.all([
      fetchProfileRequest(),
      fetchMyMosquesRequest(),
    ])

    if (!profileResult.ok) {
      // Token refresh juga gagal: paksa keluar agar UI tidak menampilkan sesi palsu.
      if (!getStoredAccessToken()) {
        user.value = null
        clearSession()
        clearStoredTokens()
      }

      hasHydrated = true
      return
    }

    const mapped = mapApiUser(profileResult.data)
    const previous = user.value

    user.value = {
      ...mapped,
      phone: previous?.phone ?? mapped.phone,
      city: previous?.city ?? '',
      avatarUrl: mapped.avatarUrl || previous?.avatarUrl,
      lastLat: mapped.lastLat ?? previous?.lastLat ?? null,
      lastLng: mapped.lastLng ?? previous?.lastLng ?? null,
      mosques: mosquesResult.ok
        ? mapApiMosqueMembers(mosquesResult.data)
        : (previous?.mosques ?? []),
      stats: previous?.stats ?? mapped.stats,
    }

    writeSession(user.value, remember.value)
    hasHydrated = true
  }

  /** Pastikan sesi sudah disinkronkan dengan server minimal sekali saat aplikasi dimuat. */
  async function ensureHydrated(): Promise<void> {
    if (hasHydrated) return
    if (!hydratePromise) {
      hydratePromise = hydrate().finally(() => {
        hydratePromise = null
      })
    }
    await hydratePromise
  }

  /** Nama alternatif untuk memuat ulang profil dari server. */
  async function refreshProfile(): Promise<void> {
    await hydrate()
  }

  /**
   * Keluar: refresh token diambil sebelum dihapus supaya backend bisa
   * mencabutnya, lalu tab lain diberi tahu agar ikut keluar.
   */
  function logout(options?: { broadcast?: boolean }) {
    const accessToken = getStoredAccessToken()
    const refreshToken = getStoredRefreshToken()

    user.value = null
    hasHydrated = false
    clearSession()
    clearStoredTokens()

    void logoutRequest(refreshToken, accessToken)

    if (options?.broadcast !== false) {
      broadcastLogout()
    }
  }

  async function updateProfile(patch: {
    name?: string
    phone?: string
    city?: string
  }): Promise<ServiceResult<JamaahProfile>> {
    if (!user.value) {
      return { ok: false, message: 'Kamu belum masuk.' }
    }

    const result = await updateProfileRequest(
      patch.name ? { name: patch.name } : {},
    )

    if (!result.ok) return result

    const mapped = mapApiUser(result.data)

    const next: JamaahProfile = {
      ...user.value,
      name: mapped.name,
      email: mapped.email || user.value.email,
      phone: patch.phone ?? user.value.phone,
      city: patch.city ?? user.value.city,
    }

    user.value = next
    writeSession(next, remember.value)

    return { ok: true, data: next }
  }

  /**
   * Menyimpan foto profil pada sesi perangkat. Saat backend menyediakan
   * endpoint foto profil, ganti pemanggilnya dengan URL hasil unggahan.
   */
  function updateAvatar(avatarUrl: string | null) {
    if (!user.value) return

    const next: JamaahProfile = {
      ...user.value,
      avatarUrl: avatarUrl || undefined,
    }

    user.value = next
    writeSession(next, remember.value)
  }

  /**
   * Menyimpan koordinat terakhir pengguna ke profil database (best-effort).
   */
  async function updateCoordinates(lat: number, lng: number): Promise<void> {
    if (!user.value) return

    const next: JamaahProfile = {
      ...user.value,
      lastLat: lat,
      lastLng: lng,
    }
    user.value = next
    writeSession(next, remember.value)

    await updateProfileRequest({ last_lat: lat, last_lng: lng })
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
    verifyEmail,
    resendVerification,
    hydrate,
    ensureHydrated,
    refreshProfile,
    logout,
    updateProfile,
    updateAvatar,
    updateCoordinates,
    changePassword,
    requestPasswordReset,
    resetPassword,
  }
})
