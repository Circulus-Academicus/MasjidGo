import type { RouteRecordRaw, Router } from 'vue-router'
import { useToast } from '@/composables/useToast'
import { useAuthStore } from '@/stores/auth'

import { portalAccessOf } from './access'
import { ui } from './store'

declare module 'vue-router' {
  interface RouteMeta {
    /** Portal yang boleh membuka rute ini. Diperiksa oleh installPortalGuards. */
    portalRole?: 'admin' | 'takmir'
  }
}

export const portalRoutes: RouteRecordRaw[] = [
  { path: '/portal/masuk', redirect: '/masuk' },
  {
    path: '/admin',
    component: () => import('./components/AdminLayout.vue'),
    meta: { portalRole: 'admin', title: 'Portal Admin' },
    redirect: '/admin/dashboard',
    children: [
      {
        path: 'dashboard',
        component: () => import('./views/DashboardView.vue'),
        meta: { title: 'Dashboard Admin' },
      },
      {
        path: 'kyc',
        component: () => import('./views/KycListView.vue'),
        meta: { title: 'Verifikasi KYC' },
      },
      {
        path: 'kyc/:id',
        component: () => import('./views/KycDetailView.vue'),
        meta: { title: 'Tinjau KYC' },
      },
      {
        path: 'moderasi',
        component: () => import('./views/ModerationView.vue'),
        meta: { title: 'Moderasi Kajian' },
      },
      {
        path: 'masjid',
        component: () => import('./views/MosquesView.vue'),
        meta: { title: 'Masjid' },
      },
      {
        path: 'webhook',
        component: () => import('./views/WebhookView.vue'),
        meta: { title: 'Webhook' },
      },
    ],
  },
  {
    path: '/takmir',
    component: () => import('./tk/TakmirLayout.vue'),
    meta: { portalRole: 'takmir', title: 'Portal Takmir' },
    redirect: '/takmir/ringkasan',
    children: [
      {
        path: 'ringkasan',
        component: () => import('./tk/TkSummary.vue'),
        meta: { title: 'Ringkasan' },
      },
      {
        path: 'kyc',
        component: () => import('./tk/TkKyc.vue'),
        meta: { title: 'Daftar Masjid & KYC' },
      },
      { path: 'kajian', component: () => import('./tk/TkKajian.vue'), meta: { title: 'Kajian' } },
      {
        path: 'jumat-berkah',
        component: () => import('./tk/TkJumat.vue'),
        meta: { title: 'Jumat Berkah' },
      },
      { path: 'scan', component: () => import('./tk/TkScan.vue'), meta: { title: 'Scan' } },
      { path: 'kas', component: () => import('./tk/TkCash.vue'), meta: { title: 'Kas & Laporan' } },
      {
        path: 'petugas',
        component: () => import('./tk/TkStaff.vue'),
        meta: { title: 'Petugas Sholat' },
      },
      {
        path: 'panitia',
        component: () => import('./tk/TkCommittee.vue'),
        meta: { title: 'Panitia' },
      },
      {
        path: 'donasi',
        component: () => import('./tk/TkDonation.vue'),
        meta: { title: 'Kampanye Donasi' },
      },
      {
        path: 'pengaturan',
        component: () => import('./tk/TkSettings.vue'),
        meta: { title: 'Akun & Pengaturan' },
      },
      { path: 'lainnya', component: () => import('./tk/TkMore.vue'), meta: { title: 'Lainnya' } },
    ],
  },
]

/**
 * Penjaga rute portal. Hanya untuk kenyamanan UI: hak akses sebenarnya WAJIB dicek di server
 * (`system_role` di JWT untuk admin; `mosque_members` per masjid untuk takmir).
 * Peran di sini berasal dari sesi di perangkat sehingga bisa dimanipulasi pengguna.
 */
export function installPortalGuards(router: Router) {
  router.beforeEach((to) => {
    const need = to.matched.find((r) => r.meta.portalRole)?.meta.portalRole
    if (!need) return true

    const auth = useAuthStore()

    if (!auth.isLoggedIn) {
      useToast().show('Masuk dulu untuk membuka portal.', 'info')
      return { path: '/masuk', query: { redirect: to.fullPath } }
    }

    if (!portalAccessOf(auth.user)[need]) {
      useToast().show('Akunmu belum punya akses ke portal ini.', 'info')
      return '/'
    }

    return true
  })

  router.afterEach(() => {
    ui.viewState = 'data'
    ui.drawer = null
    ui.dialog = null
  })
}
