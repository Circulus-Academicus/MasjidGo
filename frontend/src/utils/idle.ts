export type IdleConfig = {
  /** Total waktu tanpa aktivitas sebelum pengguna dikeluarkan otomatis. */
  timeoutMs: number
  /** Lama peringatan ditampilkan sebelum waktu habis. */
  warningMs: number
}

export type IdlePhase = 'active' | 'warning' | 'expired'

const DEFAULT_TIMEOUT_SECONDS = 900 // 15 menit
const DEFAULT_WARNING_SECONDS = 60

function toPositiveSeconds(raw: unknown, fallback: number): number {
  const parsed = Number(raw)

  return Number.isFinite(parsed) && parsed > 0 ? parsed : fallback
}

/**
 * Membaca batas idle dari env. Nilai kosong atau tidak valid memakai default
 * (15 menit, peringatan 60 detik). Untuk demo cukup isi di `.env`:
 * VITE_IDLE_TIMEOUT_SECONDS=30 dan VITE_IDLE_WARNING_SECONDS=10.
 */
export function readIdleConfig(env: {
  VITE_IDLE_TIMEOUT_SECONDS?: string
  VITE_IDLE_WARNING_SECONDS?: string
}): IdleConfig {
  const timeout = toPositiveSeconds(env.VITE_IDLE_TIMEOUT_SECONDS, DEFAULT_TIMEOUT_SECONDS)
  const warning = toPositiveSeconds(env.VITE_IDLE_WARNING_SECONDS, DEFAULT_WARNING_SECONDS)

  // Peringatan tidak boleh lebih lama dari batas idle itu sendiri.
  return { timeoutMs: timeout * 1000, warningMs: Math.min(warning, timeout) * 1000 }
}

/** Menentukan fase sesi dari lamanya pengguna tidak beraktivitas. */
export function getIdlePhase(idleMs: number, config: IdleConfig): IdlePhase {
  if (idleMs >= config.timeoutMs) return 'expired'
  if (idleMs >= config.timeoutMs - config.warningMs) return 'warning'

  return 'active'
}

/** Sisa detik sebelum sesi berakhir (dibulatkan ke atas, minimal 0). */
export function getSecondsLeft(idleMs: number, config: IdleConfig): number {
  return Math.max(0, Math.ceil((config.timeoutMs - idleMs) / 1000))
}
