function toSafeUrl(value: unknown): string | null {
  if (typeof value !== 'string' || value === '') return null

  try {
    const url = new URL(value)

    return url.protocol === 'https:' || url.protocol === 'http:' ? url.toString() : null
  } catch {
    return null
  }
}

/**
 * Alamat dashboard takmir (aplikasi terpisah dari portal jamaah).
 * Diatur lewat variabel lingkungan `VITE_TAKMIR_URL`; null bila belum diatur.
 */
export const takmirDashboardUrl: string | null = toSafeUrl(import.meta.env.VITE_TAKMIR_URL)
