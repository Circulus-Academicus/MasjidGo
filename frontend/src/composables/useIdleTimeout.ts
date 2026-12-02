import { onBeforeUnmount, ref, watch } from 'vue'
import { useRouter } from 'vue-router'

import { useToast } from '@/composables/useToast'
import {
  SESSION_EXPIRED_EVENT,
  broadcastActivity,
  subscribeSessionMessages,
} from '@/services/sessionSync'
import { useAuthStore } from '@/stores/auth'
import { getIdlePhase, getSecondsLeft, readIdleConfig, type IdlePhase } from '@/utils/idle'

const ACTIVITY_EVENTS = [
  'mousemove',
  'mousedown',
  'keydown',
  'scroll',
  'touchstart',
  'click',
] as const
const TICK_MS = 1000
const BROADCAST_THROTTLE_MS = 1000

/**
 * Session timeout: keluar otomatis bila pengguna tidak beraktivitas.
 * - Peringatan muncul sebelum waktu habis; di fase ini gerakan mouse tidak
 *   membatalkan, pengguna harus memilih "Tetap masuk".
 * - Aktivitas di satu tab menahan timer tab lain; logout di satu tab
 *   menutup sesi di semua tab.
 * - Bila server menolak refresh token, sesi lokal ikut dibersihkan.
 */
export function useIdleTimeout() {
  const auth = useAuthStore()
  const router = useRouter()
  const toast = useToast()
  const config = readIdleConfig(import.meta.env)

  const phase = ref<IdlePhase>('active')
  const secondsLeft = ref(Math.ceil(config.timeoutMs / 1000))

  let lastActivity = Date.now()
  let lastBroadcast = 0
  let ticker: ReturnType<typeof setInterval> | null = null
  let unsubscribeRemote: (() => void) | null = null

  function resetTimer() {
    lastActivity = Date.now()
    phase.value = 'active'
    secondsLeft.value = Math.ceil(config.timeoutMs / 1000)
  }

  function goToLogin(message: string, tone: 'info' | 'warning') {
    toast.show(message, tone, 6000)

    void router.push({
      path: '/masuk',
      query: { redirect: router.currentRoute.value.fullPath },
    })
  }

  function onActivity() {
    // Saat peringatan tampil, hanya tombol "Tetap masuk" yang boleh memperpanjang sesi.
    if (phase.value !== 'active') return

    lastActivity = Date.now()

    if (lastActivity - lastBroadcast >= BROADCAST_THROTTLE_MS) {
      lastBroadcast = lastActivity
      broadcastActivity()
    }
  }

  function tick() {
    const idleMs = Date.now() - lastActivity
    const next = getIdlePhase(idleMs, config)

    if (next === 'expired') {
      expire()
      return
    }

    phase.value = next
    secondsLeft.value = getSecondsLeft(idleMs, config)
  }

  function expire() {
    stop()
    auth.logout()
    resetTimer()
    goToLogin('Sesi berakhir karena tidak ada aktivitas. Silakan masuk lagi.', 'warning')
  }

  function stayLoggedIn() {
    resetTimer()
    lastBroadcast = Date.now()
    broadcastActivity()
  }

  function logoutNow() {
    stop()
    auth.logout()
    resetTimer()
    void router.push('/masuk')
  }

  function onVisibilityChange() {
    // Tab di latar belakang bisa menunda timer; periksa ulang saat kembali dilihat.
    if (document.visibilityState === 'visible') tick()
  }

  function onSessionExpired() {
    if (!auth.isLoggedIn) return

    stop()
    auth.logout()
    resetTimer()
    goToLogin('Sesi kamu sudah berakhir. Silakan masuk lagi.', 'warning')
  }

  function start() {
    if (ticker) return

    resetTimer()

    for (const name of ACTIVITY_EVENTS) {
      window.addEventListener(name, onActivity, { passive: true })
    }

    document.addEventListener('visibilitychange', onVisibilityChange)
    window.addEventListener(SESSION_EXPIRED_EVENT, onSessionExpired)

    unsubscribeRemote = subscribeSessionMessages((message) => {
      if (message.type === 'activity') {
        resetTimer()
        return
      }

      // Tab lain sudah keluar: bersihkan sesi di sini tanpa menyiarkan ulang.
      if (!auth.isLoggedIn) return

      stop()
      auth.logout({ broadcast: false })
      resetTimer()
      goToLogin('Kamu sudah keluar dari tab lain.', 'info')
    })

    ticker = setInterval(tick, TICK_MS)
  }

  function stop() {
    if (ticker) {
      clearInterval(ticker)
      ticker = null
    }

    for (const name of ACTIVITY_EVENTS) {
      window.removeEventListener(name, onActivity)
    }

    document.removeEventListener('visibilitychange', onVisibilityChange)
    window.removeEventListener(SESSION_EXPIRED_EVENT, onSessionExpired)

    unsubscribeRemote?.()
    unsubscribeRemote = null
  }

  watch(
    () => auth.isLoggedIn,
    (loggedIn) => {
      if (loggedIn) start()
      else {
        stop()
        resetTimer()
      }
    },
    { immediate: true },
  )

  onBeforeUnmount(stop)

  return { phase, secondsLeft, stayLoggedIn, logoutNow }
}
