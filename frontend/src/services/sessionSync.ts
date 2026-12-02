/**
 * Sinkronisasi sesi antar-tab lewat BroadcastChannel, plus event DOM untuk
 * memberi tahu aplikasi bahwa sesi ditolak server (refresh token tidak valid).
 */
const CHANNEL_NAME = 'masjidgo:session'

export const SESSION_EXPIRED_EVENT = 'masjidgo:session-expired'

export type SessionMessage = { type: 'logout' } | { type: 'activity' }

let channel: BroadcastChannel | null | undefined

function getChannel(): BroadcastChannel | null {
  if (channel !== undefined) return channel

  try {
    channel = typeof BroadcastChannel === 'undefined' ? null : new BroadcastChannel(CHANNEL_NAME)
  } catch {
    channel = null
  }

  return channel
}

function post(message: SessionMessage): void {
  try {
    getChannel()?.postMessage(message)
  } catch {
    // Abaikan: sinkronisasi antar-tab hanya pelengkap.
  }
}

/** Memberi tahu tab lain bahwa pengguna sudah keluar. */
export function broadcastLogout(): void {
  post({ type: 'logout' })
}

/** Memberi tahu tab lain bahwa pengguna masih aktif (menahan timer idle mereka). */
export function broadcastActivity(): void {
  post({ type: 'activity' })
}

/** Mendengarkan pesan dari tab lain. Mengembalikan fungsi untuk berhenti. */
export function subscribeSessionMessages(handler: (message: SessionMessage) => void): () => void {
  const target = getChannel()
  if (!target) return () => undefined

  const listener = (event: MessageEvent<SessionMessage>) => handler(event.data)
  target.addEventListener('message', listener)

  return () => target.removeEventListener('message', listener)
}

/** Dipanggil apiClient saat server menolak refresh token. */
export function notifySessionExpired(): void {
  if (typeof window === 'undefined') return

  window.dispatchEvent(new Event(SESSION_EXPIRED_EVENT))
}
