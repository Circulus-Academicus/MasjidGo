import { createRouter, createWebHistory } from 'vue-router'

import { portalRoutes, installPortalGuards } from '@/portal/routes'
import { useToast } from '@/composables/useToast'
import { useAuthStore } from '@/stores/auth'
import { decideAccess } from '@/utils/access'

import HomeView from '../views/HomeView.vue'

const router = createRouter({
  history: createWebHistory(import.meta.env.BASE_URL),
  scrollBehavior(to, _from, savedPosition) {
    if (savedPosition) return savedPosition

    if (to.hash) {
      return { el: to.hash, top: 96, behavior: 'smooth' }
    }

    return { top: 0 }
  },
  routes: [
    {
      path: '/',
      name: 'home',
      component: HomeView,
      meta: { title: 'Beranda' },
    },
    {
      path: '/jelajahi',
      name: 'jelajahi',
      component: () => import('../views/ExploreMosqueView.vue'),
      meta: { title: 'Jelajahi Masjid' },
    },
    {
      path: '/about',
      name: 'about',
      component: () => import('../views/AboutView.vue'),
      meta: { title: 'Tentang' },
    },
    {
      path: '/masjid/:id',
      name: 'mosque-detail',
      component: () => import('../views/MosqueDetailView.vue'),
      meta: { title: 'Detail Masjid' },
    },
    {
      path: '/tiket',
      name: 'tiket',
      component: () => import('../views/TiketView.vue'),
      meta: { title: 'Tiket Kegiatan', requiresAuth: true },
    },
    {
      path: '/kajian/:id',
      name: 'kajian-detail',
      component: () => import('../views/KajianDetailView.vue'),
      meta: { title: 'Detail Kajian', requiresAuth: true },
    },
    {
      path: '/jumat-berkah/:id',
      name: 'jumat-berkah-detail',
      component: () => import('../views/JumatBerkahDetailView.vue'),
      meta: { title: 'Detail Jumat Berkah', requiresAuth: true },
    },
    // Tautan lama menuju halaman Tiket.
    { path: '/kajian', redirect: { path: '/tiket', query: { jenis: 'kajian' } } },
    { path: '/jumat-berkah', redirect: { path: '/tiket', query: { jenis: 'jumat-berkah' } } },
    {
      path: '/donasi',
      name: 'donasi',
      component: () => import('../views/DonationView.vue'),
      meta: { title: 'Donasi', requiresAuth: true },
    },
    {
      path: '/donasi/:id',
      name: 'donasi-detail',
      component: () => import('../views/DonationDetailView.vue'),
      meta: { title: 'Detail Donasi', requiresAuth: true },
    },
    {
      path: '/kiblat',
      name: 'qibla',
      component: () => import('../views/QiblaView.vue'),
      meta: { title: 'Kompas Kiblat' },
    },
    {
      path: '/dzikir',
      name: 'dzikir',
      component: () => import('../views/DzikirView.vue'),
      meta: { title: 'Dzikir & Tasbih' },
    },

    // Tiket Saya dipindah ke bawah Profil (tidak lagi ada di navigasi utama).
    {
      path: '/profil',
      name: 'profil',
      component: () => import('../views/ProfileView.vue'),
      meta: { title: 'Profil Saya', requiresAuth: true },
    },
    {
      path: '/profil/donasi',
      name: 'riwayat-donasi',
      component: () => import('../views/DonationHistoryView.vue'),
      meta: { title: 'Riwayat Donasi', requiresAuth: true },
    },
    {
      path: '/profil/tiket',
      name: 'tiket-saya',
      component: () => import('../views/TiketSayaView.vue'),
      meta: { title: 'Tiket Saya', requiresAuth: true },
    },
    {
      path: '/profil/tiket/:id',
      name: 'detail-tiket',
      component: () => import('../views/TicketDetailView.vue'),
      meta: { title: 'Detail Tiket', requiresAuth: true },
    },
    {
      path: '/profil/daftarkan-masjid',
      name: 'daftarkan-masjid',
      component: () => import('../views/MosqueApplicationView.vue'),
      meta: { title: 'Daftarkan Masjid', requiresAuth: true },
    },
    // Alamat lama detail tiket (sebelum dipindah ke bawah Profil).
    { path: '/tiket/:id', redirect: (to) => `/profil/tiket/${to.params.id}` },

    {
      path: '/masuk',
      alias: '/login',
      name: 'masuk',
      component: () => import('../views/LoginView.vue'),
      meta: { title: 'Masuk', guestOnly: true },
    },
    {
      path: '/daftar',
      alias: '/register',
      name: 'daftar',
      component: () => import('../views/RegisterView.vue'),
      meta: { title: 'Daftar', guestOnly: true },
    },
    {
      path: '/verifikasi-email',
      alias: ['/verify-email', '/auth/verify-email'],
      name: 'verifikasi-email',
      component: () => import('../views/VerifyEmailView.vue'),
      meta: { title: 'Verifikasi Email' },
    },
    {
      path: '/lupa-password',
      alias: ['/forgot-password', '/auth/forgot-password'],
      name: 'lupa-password',
      component: () => import('../views/ForgotPasswordView.vue'),
      meta: { title: 'Lupa Kata Sandi', guestOnly: true },
    },
    {
      path: '/reset-password',
      alias: ['/auth/reset-password'],
      name: 'reset-password',
      component: () => import('../views/ResetPasswordView.vue'),
      meta: { title: 'Atur Ulang Kata Sandi' },
    },
    ...portalRoutes,
    {
      path: '/:pathMatch(.*)*',
      name: 'not-found',
      component: () => import('../views/NotFoundView.vue'),
      meta: { title: 'Halaman Tidak Ditemukan' },
    },
  ],
})

// Pastikan state auth terbaru (termasuk systemRole & mosques) sudah tersinkronisasi
// sebelum penjaga rute portal dan rute jamaah dijalankan.
router.beforeEach(async () => {
  const auth = useAuthStore()
  await auth.ensureHydrated()
})

installPortalGuards(router)

// Tamu hanya boleh membuka fitur umum (beranda, jelajahi masjid, kiblat, dzikir).
// Donasi, tiket kajian, Jumat Berkah, dan profil bertanda `requiresAuth`.
router.beforeEach((to) => {
  const auth = useAuthStore()

  const decision = decideAccess(
    { requiresAuth: to.meta.requiresAuth === true, guestOnly: to.meta.guestOnly === true },
    auth.isLoggedIn,
    { fullPath: to.fullPath, redirectParam: to.query.redirect },
  )

  if (decision.allow) return true

  if (decision.reason === 'login-required') {
    useToast().show('Masuk dulu untuk membuka fitur ini.', 'info')
  }

  return decision.redirect
})

router.afterEach((to) => {
  const title = typeof to.meta.title === 'string' ? to.meta.title : undefined

  document.title = title ? `${title} · MasjidGo` : 'MasjidGo — Portal Jamaah'
})

export default router