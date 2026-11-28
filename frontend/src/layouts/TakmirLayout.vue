<script setup lang="ts">
import { ref, onMounted } from 'vue'
import { RouterLink, useRoute, useRouter } from 'vue-router'
import {
  LayoutDashboard,
  CalendarDays,
  QrCode,
  BookOpen,
  Users2,
  ChevronDown,
  ArrowLeft,
  CheckCircle2,
  ShieldAlert,
  Building,
  Gift,
  HeartHandshake,
} from 'lucide-vue-next'
import { useAuthStore } from '@/stores/auth'

const route = useRoute()
const router = useRouter()
const authStore = useAuthStore()

const isSwitcherOpen = ref(false)

onMounted(async () => {
  if (!authStore.isAuthenticated) {
    router.push('/auth?redirect=' + encodeURIComponent(route.fullPath))
    return
  }
  await authStore.fetchMyMosques()
})

function switchMosque(mosqueId: string) {
  authStore.setActiveMosque(mosqueId)
  isSwitcherOpen.value = false
}

const navTabs = [
  { name: 'Dasbor', path: '/takmir', icon: LayoutDashboard },
  { name: 'Kajian', path: '/takmir/events', icon: CalendarDays },
  { name: 'Jumat Berkah', path: '/takmir/vouchers', icon: Gift },
  { name: 'Program Donasi', path: '/takmir/donations', icon: HeartHandshake },
  { name: 'Scanner Lapangan', path: '/takmir/scanner', icon: QrCode },
  { name: 'Buku Kas Internal', path: '/takmir/ledger', icon: BookOpen },
  { name: 'Roster & Panitia', path: '/takmir/roster', icon: Users2 },
]
</script>

<template>
  <div class="min-h-screen bg-page flex flex-col text-content-primary">
    <!-- Top Header -->
    <header class="sticky top-0 z-40 bg-surface border-b border-line shadow-card">
      <div class="max-w-7xl mx-auto px-4 sm:px-6 lg:px-8">
        <div class="flex items-center justify-between h-16">
          <!-- Left: Brand & Multi-Mosque Switcher -->
          <div class="flex items-center gap-4">
            <RouterLink to="/" class="flex items-center gap-2">
              <div class="w-8 h-8 rounded-lg bg-primary-700 text-white flex items-center justify-center font-bold text-sm">
                M
              </div>
              <span class="font-bold text-base tracking-tight text-content-primary hidden sm:inline">
                MasjidGo <span class="text-xs text-primary-700 font-semibold px-1.5 py-0.5 rounded bg-primary-50 border border-primary-200">Takmir</span>
              </span>
            </RouterLink>

            <!-- Mosque Switcher Dropdown -->
            <div class="relative" v-if="authStore.myMosques && authStore.myMosques.length > 0">
              <button
                type="button"
                @click="isSwitcherOpen = !isSwitcherOpen"
                class="flex items-center gap-2 px-3 py-1.5 rounded-lg border border-line bg-page hover:bg-slate-100 transition text-left"
                aria-haspopup="true"
                :aria-expanded="isSwitcherOpen"
              >
                <Building class="w-4 h-4 text-primary-700 shrink-0" />
                <div class="flex flex-col">
                  <span class="text-xs font-bold text-content-primary max-w-[140px] sm:max-w-[200px] truncate">
                    {{ authStore.currentMosque?.name || 'Pilih Masjid' }}
                  </span>
                  <div class="flex items-center gap-1">
                    <span
                      class="text-[10px] font-semibold uppercase px-1 rounded bg-slate-200 text-content-secondary"
                    >
                      {{ authStore.currentMosqueRole || 'Panitia' }}
                    </span>
                  </div>
                </div>
                <ChevronDown class="w-3.5 h-3.5 text-content-secondary ml-1" />
              </button>

              <!-- Dropdown Menu -->
              <div
                v-if="isSwitcherOpen"
                class="absolute left-0 mt-1.5 w-64 bg-surface rounded-xl border border-line shadow-xl py-1 z-50 animate-in fade-in zoom-in-95"
              >
                <div class="px-3 py-1.5 text-[11px] font-semibold text-content-muted uppercase tracking-wider border-b border-line">
                  Daftar Masjid Anda
                </div>
                <button
                  v-for="item in authStore.myMosques"
                  :key="item.mosque_id"
                  type="button"
                  @click="switchMosque(item.mosque_id)"
                  class="w-full px-3 py-2 text-left hover:bg-slate-50 flex items-center justify-between transition"
                >
                  <div>
                    <p class="text-xs font-bold text-content-primary">{{ item.mosque?.name }}</p>
                    <p class="text-[10px] text-content-secondary uppercase">Peran: {{ item.member_role }}</p>
                  </div>
                  <span
                    v-if="item.mosque_id === authStore.activeMosqueId"
                    class="w-2 h-2 rounded-full bg-primary-700"
                  ></span>
                </button>

                <div class="border-t border-line mt-1 pt-1">
                  <RouterLink
                    to="/takmir/onboarding"
                    @click="isSwitcherOpen = false"
                    class="block px-3 py-2 text-xs font-semibold text-primary-700 hover:bg-primary-50 transition"
                  >
                    + Daftarkan Masjid Baru
                  </RouterLink>
                </div>
              </div>
            </div>
            <div v-else class="flex items-center">
              <RouterLink
                to="/takmir/onboarding"
                class="text-xs font-semibold px-2.5 py-1 rounded-lg bg-primary-50 text-primary-700 border border-primary-200 hover:bg-primary-100 transition"
              >
                + Daftarkan Masjid
              </RouterLink>
            </div>
          </div>

          <!-- Right: Mode Jamaah Pill Button -->
          <div class="flex items-center gap-3">
            <RouterLink
              to="/"
              class="flex items-center gap-1.5 px-3 py-1.5 rounded-full border border-line bg-surface text-content-secondary hover:text-content-primary hover:bg-slate-50 text-xs font-bold transition shadow-sm"
            >
              <ArrowLeft class="w-3.5 h-3.5" />
              <span>Mode Jamaah</span>
            </RouterLink>
          </div>
        </div>
      </div>

      <!-- Free & Status Indicator Banner -->
      <div class="bg-primary-700 text-white text-[11px] font-semibold py-1 px-4 text-center flex items-center justify-center gap-2">
        <CheckCircle2 class="w-3.5 h-3.5 text-emerald-200" />
        <span>Status Masjid: Terverifikasi • Semua Fitur Aktif Gratis</span>
      </div>

      <!-- Navigation Tabs -->
      <nav class="max-w-7xl mx-auto px-4 sm:px-6 lg:px-8 border-t border-line overflow-x-auto">
        <div class="flex space-x-1 sm:space-x-4 py-2">
          <RouterLink
            v-for="tab in navTabs"
            :key="tab.path"
            :to="tab.path"
            :class="[
              'flex items-center gap-2 px-3 py-1.5 rounded-lg text-xs font-bold whitespace-nowrap transition',
              route.path === tab.path
                ? 'bg-primary-50 text-primary-800 border border-primary-200'
                : 'text-content-secondary hover:text-content-primary hover:bg-slate-50',
            ]"
          >
            <component :is="tab.icon" class="w-4 h-4" />
            <span>{{ tab.name }}</span>
          </RouterLink>
        </div>
      </nav>
    </header>

    <!-- Main Content Area -->
    <main class="flex-1 max-w-7xl w-full mx-auto p-4 sm:p-6 lg:p-8">
      <slot />
    </main>
  </div>
</template>
