/** Panjang minimal kata sandi baru (daftar, ganti, dan reset). */
export const MIN_PASSWORD_LENGTH = 8

/** Validasi email sederhana; validasi final tetap dilakukan backend. */
export function isValidEmail(value: string): boolean {
  return /^\S+@\S+\.\S+$/.test(value.trim())
}

export function isValidNewPassword(value: string): boolean {
  return value.length >= MIN_PASSWORD_LENGTH
}

const AUTH_PATHS = [
  '/masuk',
  '/login',
  '/portal/masuk',
  '/daftar',
  '/register',
  '/lupa-password',
  '/reset-password',
]

/**
 * Tujuan kembali setelah masuk. Hanya jalur internal yang diterima agar
 * parameter `redirect` tidak bisa dipakai membawa pengguna ke situs lain.
 */
export function getSafeRedirect(value: unknown, fallback = '/'): string {
  if (typeof value !== 'string') return fallback
  if (!value.startsWith('/') || value.startsWith('//') || value.includes('\\')) return fallback
  if (AUTH_PATHS.some((path) => value === path || value.startsWith(`${path}?`))) return fallback

  return value
}

/** Nomor telepon/WhatsApp: 9-15 digit, boleh diawali + dan memakai spasi atau tanda hubung. */
export function isValidPhone(value: string): boolean {
  const trimmed = value.trim()
  const digits = trimmed.replace(/\D/g, '')

  return /^[+\d\s()-]+$/.test(trimmed) && digits.length >= 9 && digits.length <= 15
}

export const PROOF_MAX_BYTES = 5 * 1024 * 1024
export const PROOF_ACCEPT = '.pdf,.jpg,.jpeg,.png'

const PROOF_TYPES = ['application/pdf', 'image/jpeg', 'image/png']

/** Pesan galat untuk berkas bukti kepengurusan, atau null bila berkas valid. */
export function getProofError(file: { type: string; size: number }): string | null {
  if (!PROOF_TYPES.includes(file.type)) return 'Format berkas harus PDF, JPG, atau PNG.'
  if (file.size > PROOF_MAX_BYTES) return 'Ukuran berkas maksimal 5 MB.'

  return null
}
