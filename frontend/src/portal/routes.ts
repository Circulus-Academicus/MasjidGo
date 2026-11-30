import type { RouteRecordRaw, Router } from 'vue-router'
import { ui } from './store'

declare module 'vue-router' {
  interface RouteMeta {
    /** Portal yang boleh membuka rute ini. Diperiksa oleh installPortalGuards. */
    portalRole?: 'admin' | 'takmir'
  }
}

export const portalRoutes: RouteRecordRaw[] = [
  {
    path: '/portal/masuk',
    name: 'portal-masuk',
    component: () => import('./views/LoginView.vue'),
    meta: { title: 'Masuk Portal' },
  },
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

const homeOf = (role: 'admin' | 'takmir') =>
  role === 'admin' ? '/admin/dashboard' : '/takmir/ringkasan'

/**
 * Penjaga rute portal. Hanya untuk kenyamanan UI: hak akses sebenarnya wajib dicek di server
 * (system_role di JWT untuk admin, mosque_members / GET /me/mosques untuk takmir).
 * TODO: ganti sesi demo (store.ts) dengan useAuthStore milik aplikasi Jamaah.
 */
export function installPortalGuards(router: Router) {
  router.beforeEach((to) => {
    if (to.name === 'portal-masuk') return ui.loggedIn ? homeOf(ui.role) : true
    const need = to.matched.find((r) => r.meta.portalRole)?.meta.portalRole
    if (!need) return true
    if (!ui.loggedIn) return { name: 'portal-masuk' }
    if (need !== ui.role) return homeOf(ui.role)
    return true
  })
  router.afterEach(() => {
    ui.viewState = 'data'
    ui.drawer = null
    ui.dialog = null
  })
}
