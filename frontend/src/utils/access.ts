import { getSafeRedirect } from '@/utils/validators'

export type AccessMeta = {
  /** Hanya untuk pengguna yang sudah masuk. */
  requiresAuth?: boolean
  /** Hanya untuk tamu (mis. halaman masuk dan daftar). */
  guestOnly?: boolean
}

export type AccessDecision =
  | { allow: true }
  | {
      allow: false
      reason: 'login-required' | 'already-logged-in'
      redirect: { path: string; query?: Record<string, string> }
    }

/**
 * Menentukan apakah halaman boleh dibuka. Tamu hanya boleh membuka fitur umum;
 * donasi, tiket kajian, Jumat Berkah, dan profil butuh login.
 */
export function decideAccess(
  meta: AccessMeta,
  isLoggedIn: boolean,
  target: { fullPath: string; redirectParam?: unknown },
): AccessDecision {
  if (meta.requiresAuth && !isLoggedIn) {
    return {
      allow: false,
      reason: 'login-required',
      redirect: { path: '/masuk', query: { redirect: target.fullPath } },
    }
  }

  if (meta.guestOnly && isLoggedIn) {
    return {
      allow: false,
      reason: 'already-logged-in',
      redirect: { path: getSafeRedirect(target.redirectParam) },
    }
  }

  return { allow: true }
}
