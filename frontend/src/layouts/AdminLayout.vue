<script setup lang="ts">
import { ref, onMounted } from 'vue'
import { RouterLink, useRoute, useRouter } from 'vue-router'
import {
  LayoutDashboard,
  ShieldCheck,
  ShieldAlert,
  Building2,
  Webhook,
  Search,
  LogOut,
  Monitor,
} from 'lucide-vue-next'
import { useAuthStore } from '@/stores/auth'
import { adminService } from '@/services/adminService'

const route = useRoute()
const router = useRouter()
const authStore = useAuthStore()

const searchQuery = ref('')
const kycQueueCount = ref(0)

onMounted(async () => {
  if (!authStore.isAuthenticated || !authStore.isAdmin) {
    // If not admin, redirect
    router.push('/auth?redirect=/admin')
    return
  }
  try {
    const list = await adminService.listKycQueue('submitted')
    kycQueueCount.value = Array.isArray(list) ? list.length : 0
  } catch {
    kycQueueCount.value = 0
  }
})

const sidebarMenus = [
  { name: 'Dashboard', path: '/admin', icon: LayoutDashboard },
  { name: 'Verifikasi KYC', path: '/admin/kyc', icon: ShieldCheck, badgeKey: 'kyc' },
  { name: 'Moderasi Kajian', path: '/admin/moderation', icon: ShieldAlert },
  { name: 'Direktori Masjid', path: '/admin/mosques', icon: Building2 },
  { name: 'Webhook Gateway', path: '/admin/webhooks', icon: Webhook },
]

function handleSearch() {
  if (!searchQuery.value.trim()) return
  router.push(`/admin/mosques?q=${encodeURIComponent(searchQuery.value.trim())}`)
}

async function handleLogout() {
  await authStore.logout()
  router.push('/auth')
}
</script>

<template>
  <div class="min-h-screen bg-page flex flex-col text-content-primary">
    <!-- Desktop-Only Warning for mobile screen sizes (Desktop 1440x900 target) -->
    <div class="lg:hidden bg-amber-500 text-white px-4 py-2 text-xs font-bold flex items-center justify-between">
      <div class="flex items-center gap-2">
        <Monitor class="w-4 h-4 shrink-0" />
        <span>Portal Admin dioptimalkan untuk layar Desktop (resolusi 1440x900 atau lebih lebar).</span>
      </div>
    </div>

    <div class="flex-1 flex">
      <!-- Left Sidebar (Strictly 5 Menus) -->
      <aside
        class="w-64 bg-surface border-r border-line flex flex-col shrink-0"
        role="navigation"
        aria-label="Menu Admin Pusat"
      >
        <!-- Sidebar Brand -->
        <div class="h-16 px-6 border-b border-line flex items-center gap-2.5">
          <div class="w-8 h-8 rounded-lg bg-slate-900 text-white flex items-center justify-center font-black text-sm">
            M
          </div>
          <div>
            <h1 class="text-sm font-bold text-content-primary leading-tight">MasjidGo Pusat</h1>
            <p class="text-[10px] text-content-secondary">Tata Kelola Nasional</p>
          </div>
        </div>

        <!-- Sidebar Navigation -->
        <nav class="flex-1 p-3 space-y-1">
          <RouterLink
            v-for="item in sidebarMenus"
            :key="item.path"
            :to="item.path"
            :class="[
              'flex items-center justify-between px-3 py-2.5 rounded-lg text-xs font-semibold transition',
              route.path === item.path
                ? 'bg-primary-50 text-primary-800 border border-primary-200'
                : 'text-content-secondary hover:text-content-primary hover:bg-slate-50',
            ]"
          >
            <div class="flex items-center gap-2.5">
              <component :is="item.icon" class="w-4 h-4" />
              <span>{{ item.name }}</span>
            </div>

            <span
              v-if="item.badgeKey === 'kyc' && kycQueueCount > 0"
              class="px-1.5 py-0.5 rounded-full bg-semantic-danger text-white text-[10px] font-bold tabular-nums"
            >
              {{ kycQueueCount }}
            </span>
          </RouterLink>
        </nav>

        <!-- Sidebar Footer -->
        <div class="p-3 border-t border-line">
          <div class="px-3 py-2 bg-slate-50 border border-line rounded-lg mb-2">
            <p class="text-[11px] font-bold text-content-primary truncate">{{ authStore.user?.name || 'Administrator' }}</p>
            <p class="text-[10px] text-content-secondary uppercase font-semibold">Peran: Admin Pusat</p>
          </div>

          <button
            type="button"
            @click="handleLogout"
            class="w-full flex items-center gap-2 px-3 py-2 text-xs font-semibold text-content-secondary hover:text-semantic-danger rounded-lg hover:bg-slate-50 transition"
          >
            <LogOut class="w-4 h-4" />
            <span>Keluar Sesi</span>
          </button>
        </div>
      </aside>

      <!-- Main Admin Panel -->
      <div class="flex-1 flex flex-col min-w-0">
        <!-- Top Header with Global Search -->
        <header class="h-16 bg-surface border-b border-line px-6 flex items-center justify-between">
          <form @submit.prevent="handleSearch" class="relative w-full max-w-md">
            <Search class="w-4 h-4 text-content-muted absolute left-3 top-3" />
            <input
              v-model="searchQuery"
              type="text"
              placeholder="Cari nama masjid atau nomor DMI..."
              class="w-full pl-9 pr-4 py-2 text-xs bg-page border border-line rounded-lg focus:border-primary-600 focus:outline-none placeholder:text-content-muted text-content-primary"
            />
          </form>

          <div class="flex items-center gap-3">
            <RouterLink
              to="/"
              class="px-3 py-1.5 rounded-lg border border-line text-xs font-bold text-content-secondary hover:text-content-primary hover:bg-slate-50 transition"
            >
              Kembali ke Beranda
            </RouterLink>
          </div>
        </header>

        <!-- Admin Content Outlet -->
        <main class="flex-1 p-6 overflow-y-auto">
          <slot />
        </main>
      </div>
    </div>
  </div>
</template>
