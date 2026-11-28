import { createRouter, createWebHistory, type RouteRecordRaw } from 'vue-router'
import { useAuthStore } from '@/stores/auth'

const routes: RouteRecordRaw[] = [
  // Auth
  { path: '/auth', name: 'auth', component: () => import('@/views/auth/AuthView.vue') },
  { path: '/verify-email/pending', name: 'verify-email-pending', component: () => import('@/views/auth/VerifyEmailPendingView.vue') },
  { path: '/verify-email', name: 'verify-email-callback', component: () => import('@/views/auth/VerifyEmailCallbackView.vue') },

  // Jamaah Portal
  { path: '/', name: 'home', component: () => import('@/views/jamaah/HomeView.vue') },
  { path: '/ibadah', name: 'ibadah', component: () => import('@/views/jamaah/IbadahSuiteView.vue') },
  { path: '/masjid', name: 'masjid-list', component: () => import('@/views/jamaah/MosqueListJamaahView.vue') },
  { path: '/masjid/:id', name: 'masjid-detail', component: () => import('@/views/jamaah/MosqueDetailView.vue') },
  { path: '/tiket', name: 'my-tickets', component: () => import('@/views/jamaah/MyTicketsView.vue') },
  { path: '/donasi', name: 'donate', component: () => import('@/views/jamaah/DonateView.vue') },
  { path: '/profil', name: 'profile', component: () => import('@/views/jamaah/ProfileView.vue') },

  // Takmir Portal
  { path: '/takmir', name: 'takmir-dashboard', component: () => import('@/views/takmir/TakmirDashboardView.vue'), meta: { requiresAuth: true } },
  { path: '/takmir/onboarding', alias: '/takmir/onboard', name: 'takmir-onboarding', component: () => import('@/views/takmir/MosqueOnboardingView.vue'), meta: { requiresAuth: true } },
  { path: '/takmir/events', name: 'takmir-events', component: () => import('@/views/takmir/TakmirEventsView.vue'), meta: { requiresAuth: true } },
  { path: '/takmir/vouchers', name: 'takmir-vouchers', component: () => import('@/views/takmir/TakmirVouchersView.vue'), meta: { requiresAuth: true } },
  { path: '/takmir/donations', name: 'takmir-donations', component: () => import('@/views/takmir/TakmirDonationsView.vue'), meta: { requiresAuth: true } },
  { path: '/takmir/scanner', name: 'takmir-scanner', component: () => import('@/views/takmir/ScannerView.vue'), meta: { requiresAuth: true } },
  { path: '/takmir/ledger', name: 'takmir-ledger', component: () => import('@/views/takmir/LedgerView.vue'), meta: { requiresAuth: true } },
  { path: '/takmir/roster', name: 'takmir-roster', component: () => import('@/views/takmir/RosterView.vue'), meta: { requiresAuth: true } },

  // Admin Pusat Portal
  {
    path: '/admin',
    name: 'admin-dashboard',
    component: () => import('@/views/admin/AdminDashboardView.vue'),
    meta: { requiresAdmin: true, desktopOnly: true },
  },
  {
    path: '/admin/kyc',
    name: 'admin-kyc',
    component: () => import('@/views/admin/KycReviewView.vue'),
    meta: { requiresAdmin: true, desktopOnly: true },
  },
  {
    path: '/admin/moderation',
    alias: ['/admin/moderasi'],
    name: 'admin-moderation',
    component: () => import('@/views/admin/ModerationView.vue'),
    meta: { requiresAdmin: true, desktopOnly: true },
  },
  {
    path: '/admin/mosques',
    alias: ['/admin/masjid'],
    name: 'admin-mosques',
    component: () => import('@/views/admin/MosqueListView.vue'),
    meta: { requiresAdmin: true, desktopOnly: true },
  },
  {
    path: '/admin/webhooks',
    alias: ['/admin/webhook'],
    name: 'admin-webhooks',
    component: () => import('@/views/admin/WebhookMonitorView.vue'),
    meta: { requiresAdmin: true, desktopOnly: true },
  },

  // Fallback
  { path: '/:pathMatch(.*)*', redirect: '/' },
]

const router = createRouter({
  history: createWebHistory(import.meta.env.BASE_URL),
  routes,
  scrollBehavior() {
    return { top: 0 }
  },
})

router.beforeEach(async (to) => {
  const authStore = useAuthStore()

  // Initialize auth if token exists but user not loaded yet
  if (authStore.token && !authStore.user) {
    await authStore.initAuth()
  }

  // Check Admin guard
  if (to.meta.requiresAdmin) {
    if (!authStore.isAuthenticated || !authStore.isAdmin) {
      return { path: '/auth', query: { redirect: to.fullPath } }
    }
  }

  // Check Auth guard
  if (to.meta.requiresAuth) {
    if (!authStore.isAuthenticated) {
      return { path: '/auth', query: { redirect: to.fullPath } }
    }
  }
})

export default router
