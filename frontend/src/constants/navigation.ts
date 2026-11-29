import type { IconName } from '@/components/ui/icons'

export type NavItem = {
  label: string
  shortLabel?: string
  to: string
  icon: IconName
  /** Baru bisa dibuka setelah masuk; tamu melihat penanda gembok. */
  requiresAuth?: boolean
}

/**
 * Navigasi utama jamaah. Dipakai oleh navbar desktop
 * dan bottom navigation mobile agar konsisten.
 */
export const mainNav: NavItem[] = [
  { label: 'Beranda', to: '/', icon: 'home' },
  { label: 'Jelajahi Masjid', shortLabel: 'Jelajahi', to: '/jelajahi', icon: 'compass' },
  { label: 'Tiket', to: '/tiket', icon: 'ticket', requiresAuth: true },
  { label: 'Donasi', to: '/donasi', icon: 'wallet', requiresAuth: true },
  { label: 'Profil', to: '/profil', icon: 'user', requiresAuth: true },
]

/**
 * Menentukan menu aktif, termasuk saat berada di halaman detail
 * yang masih satu alur dengan menu induknya.
 */
export function isNavItemActive(item: NavItem, path: string): boolean {
  if (item.to === '/') return path === '/'
  if (path === item.to || path.startsWith(`${item.to}/`)) return true

  if (item.to === '/jelajahi') return path.startsWith('/masjid/')

  // Detail kajian dan Jumat Berkah masih satu alur dengan menu Tiket.
  if (item.to === '/tiket') {
    return path.startsWith('/kajian/') || path.startsWith('/jumat-berkah/')
  }

  return false
}
