import { defineStore } from 'pinia'
import { ref, computed } from 'vue'
import type { User, MosqueMember, MemberRole } from '@/types'
import { authService, type LoginPayload } from '@/services/authService'

export const useAuthStore = defineStore('auth', () => {
  const user = ref<User | null>(null)
  const token = ref<string | null>(localStorage.getItem('masjidgo_access_token'))
  const refreshToken = ref<string | null>(localStorage.getItem('masjidgo_refresh_token'))
  const myMosques = ref<MosqueMember[]>([])
  const activeMosqueId = ref<string | null>(localStorage.getItem('masjidgo_active_mosque_id'))
  const loading = ref(false)

  const isAuthenticated = computed(() => !!token.value && !!user.value)
  const isEmailVerified = computed(() => !!user.value?.email_verified_at)
  const isAdmin = computed(() => user.value?.system_role === 'admin')
  const isTakmir = computed(() => myMosques.value.length > 0)

  const currentMosqueMember = computed(() => {
    if (!activeMosqueId.value) return myMosques.value[0] || null
    return myMosques.value.find((m) => m.mosque_id === activeMosqueId.value) || myMosques.value[0] || null
  })

  const currentMosque = computed(() => currentMosqueMember.value?.mosque || null)
  const currentMosqueRole = computed<MemberRole | null>(
    () => currentMosqueMember.value?.member_role || null
  )

  function setTokens(accToken: string, refToken: string) {
    token.value = accToken
    refreshToken.value = refToken
    localStorage.setItem('masjidgo_access_token', accToken)
    localStorage.setItem('masjidgo_refresh_token', refToken)
  }

  function clearSession() {
    user.value = null
    token.value = null
    refreshToken.value = null
    myMosques.value = []
    activeMosqueId.value = null
    localStorage.removeItem('masjidgo_access_token')
    localStorage.removeItem('masjidgo_refresh_token')
    localStorage.removeItem('masjidgo_active_mosque_id')
  }

  async function initAuth() {
    if (!token.value) {
      return
    }
    try {
      loading.value = true
      const me = await authService.getMe()
      user.value = me
      await fetchMyMosques()
    } catch {
      clearSession()
    } finally {
      loading.value = false
    }
  }

  async function login(payload: LoginPayload) {
    loading.value = true
    try {
      const res = await authService.login(payload)
      setTokens(res.access_token, res.refresh_token)
      user.value = res.user
      await fetchMyMosques()
      return res
    } finally {
      loading.value = false
    }
  }

  async function logout() {
    try {
      if (token.value) {
        await authService.logout()
      }
    } catch {
      // Ignore network error on logout
    } finally {
      clearSession()
    }
  }

  async function fetchUser() {
    if (!token.value) return null
    try {
      const me = await authService.getMe()
      user.value = me
      return me
    } catch {
      return null
    }
  }

  async function fetchMyMosques() {
    if (!token.value) return
    try {
      const list = await authService.getMyMosques()
      const safeList = Array.isArray(list) ? list : []
      myMosques.value = safeList
      if (safeList.length > 0 && safeList[0]) {
        if (!activeMosqueId.value || !safeList.some((m) => m.mosque_id === activeMosqueId.value)) {
          setActiveMosque(safeList[0].mosque_id)
        }
      }
    } catch {
      myMosques.value = []
    }
  }

  function setActiveMosque(mosqueId: string) {
    activeMosqueId.value = mosqueId
    localStorage.setItem('masjidgo_active_mosque_id', mosqueId)
  }

  return {
    user,
    token,
    refreshToken,
    myMosques,
    activeMosqueId,
    loading,
    isAuthenticated,
    isEmailVerified,
    isAdmin,
    isTakmir,
    currentMosqueMember,
    currentMosque,
    currentMosqueRole,
    setTokens,
    clearSession,
    initAuth,
    login,
    logout,
    fetchUser,
    fetchMyMosques,
    setActiveMosque,
  }
})
