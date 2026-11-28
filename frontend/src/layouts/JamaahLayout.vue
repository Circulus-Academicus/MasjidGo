<script setup lang="ts">
import { ref, onMounted } from 'vue'
import { RouterLink, useRoute, useRouter } from 'vue-router'
import {
  Home,
  Building2,
  Ticket,
  User as UserIcon,
  MapPin,
  Bell,
  Navigation,
  X,
  Check,
} from 'lucide-vue-next'
import { useLocationStore, POPULAR_CITIES, type CityOption } from '@/stores/location'
import { useNotificationStore } from '@/stores/notifications'
import { useAuthStore } from '@/stores/auth'

const route = useRoute()
const router = useRouter()
const locationStore = useLocationStore()
const notificationStore = useNotificationStore()
const authStore = useAuthStore()

const isLocationModalOpen = ref(false)
const radiusOptions = [1, 3, 5, 10, 20]

onMounted(() => {
  if (authStore.isAuthenticated) {
    notificationStore.fetchNotifications()
  }
})

function selectCity(city: CityOption) {
  locationStore.setCity(city)
  isLocationModalOpen.value = false
}

function selectRadius(r: number) {
  locationStore.setRadius(r)
}

async function useDeviceLocation() {
  try {
    await locationStore.detectDeviceLocation()
    isLocationModalOpen.value = false
  } catch (err: unknown) {
    const error = err as { message?: string }
    alert(error.message || 'Gagal mendeteksi lokasi GPS.')
  }
}

function handleNotificationClick() {
  router.push('/profil')
}
</script>

<template>
  <div class="min-h-screen bg-page flex justify-center">
    <!-- Mobile App Container (390px to 440px viewport constraint) -->
    <div class="w-full max-w-md min-h-screen bg-surface border-x border-line flex flex-col relative shadow-sm">
      <!-- Top Hyperlocal Header -->
      <header class="sticky top-0 z-30 bg-surface/95 backdrop-blur border-b border-line px-4 py-3 flex items-center justify-between">
        <!-- Location Picker Button -->
        <button
          type="button"
          @click="isLocationModalOpen = true"
          class="flex items-center gap-1.5 px-2.5 py-1.5 rounded-lg bg-slate-50 border border-line hover:bg-slate-100 transition text-left"
          aria-label="Pilih Lokasi & Radius"
        >
          <MapPin class="w-3.5 h-3.5 text-primary-700 shrink-0" />
          <div class="flex flex-col">
            <span class="text-[10px] text-content-secondary leading-none">Lokasi Hyperlocal</span>
            <span class="text-xs font-bold text-content-primary leading-tight flex items-center gap-1">
              {{ locationStore.cityName }}
              <span class="text-[10px] font-semibold text-primary-700 tabular-nums">
                ({{ locationStore.radiusKm }} km)
              </span>
            </span>
          </div>
        </button>

        <!-- Notification Bell -->
        <button
          type="button"
          @click="handleNotificationClick"
          class="relative p-2 rounded-lg text-content-secondary hover:text-content-primary hover:bg-slate-50 transition"
          aria-label="Notifikasi In-App"
        >
          <Bell class="w-5 h-5" />
          <span
            v-if="notificationStore.unreadCount > 0"
            class="absolute top-1.5 right-1.5 w-4 h-4 bg-semantic-danger text-white text-[9px] font-bold rounded-full flex items-center justify-center tabular-nums"
          >
            {{ notificationStore.unreadCount > 9 ? '9+' : notificationStore.unreadCount }}
          </span>
        </button>
      </header>

      <!-- Main Page Content -->
      <main class="flex-1 pb-20">
        <slot />
      </main>

      <!-- Bottom Navigation Bar (4 Fixed Tabs) -->
      <nav
        class="fixed bottom-0 left-1/2 -translate-x-1/2 w-full max-w-md z-40 bg-surface/95 backdrop-blur border-t border-line px-2 py-1.5 flex items-center justify-around"
        role="navigation"
        aria-label="Navigasi Utama Jamaah"
      >
        <!-- Tab 1: Beranda -->
        <RouterLink
          to="/"
          :class="[
            'flex flex-col items-center py-1 px-3 rounded-lg text-xs font-semibold transition',
            route.path === '/' ? 'text-primary-700' : 'text-content-secondary hover:text-content-primary',
          ]"
        >
          <Home class="w-5 h-5 mb-0.5" />
          <span>Beranda</span>
        </RouterLink>

        <!-- Tab 2: Masjid -->
        <RouterLink
          to="/masjid"
          :class="[
            'flex flex-col items-center py-1 px-3 rounded-lg text-xs font-semibold transition',
            route.path.startsWith('/masjid') ? 'text-primary-700' : 'text-content-secondary hover:text-content-primary',
          ]"
        >
          <Building2 class="w-5 h-5 mb-0.5" />
          <span>Masjid</span>
        </RouterLink>

        <!-- Tab 3: Tiket Saya -->
        <RouterLink
          to="/tiket"
          :class="[
            'flex flex-col items-center py-1 px-3 rounded-lg text-xs font-semibold transition',
            route.path.startsWith('/tiket') ? 'text-primary-700' : 'text-content-secondary hover:text-content-primary',
          ]"
        >
          <Ticket class="w-5 h-5 mb-0.5" />
          <span>Tiket Saya</span>
        </RouterLink>

        <!-- Tab 4: Profil -->
        <RouterLink
          to="/profil"
          :class="[
            'flex flex-col items-center py-1 px-3 rounded-lg text-xs font-semibold transition',
            route.path.startsWith('/profil') ? 'text-primary-700' : 'text-content-secondary hover:text-content-primary',
          ]"
        >
          <UserIcon class="w-5 h-5 mb-0.5" />
          <span>Profil</span>
        </RouterLink>
      </nav>
    </div>

    <!-- Location & Radius Modal -->
    <div
      v-if="isLocationModalOpen"
      class="fixed inset-0 z-50 flex items-center justify-center p-4 bg-slate-950/60"
      role="dialog"
      aria-modal="true"
    >
      <div class="bg-surface rounded-2xl border border-line max-w-sm w-full p-5 shadow-2xl">
        <div class="flex items-center justify-between pb-3 border-b border-line mb-4">
          <h3 class="text-sm font-bold text-content-primary">Pengaturan Jangkauan Masjid</h3>
          <button
            type="button"
            @click="isLocationModalOpen = false"
            class="p-1 rounded text-content-secondary hover:text-content-primary"
            aria-label="Tutup"
          >
            <X class="w-5 h-5" />
          </button>
        </div>

        <!-- Radius Selector -->
        <div class="mb-4">
          <label class="block text-xs font-semibold text-content-secondary mb-2">
            Radius Pencarian Terdekat:
          </label>
          <div class="grid grid-cols-5 gap-1.5">
            <button
              v-for="r in radiusOptions"
              :key="r"
              type="button"
              @click="selectRadius(r)"
              :class="[
                'py-1.5 text-xs font-bold rounded-lg border transition tabular-nums',
                locationStore.radiusKm === r
                  ? 'bg-primary-700 text-white border-primary-700'
                  : 'bg-slate-50 text-content-primary border-line hover:bg-slate-100',
              ]"
            >
              {{ r }} km
            </button>
          </div>
        </div>

        <!-- GPS Button -->
        <button
          type="button"
          @click="useDeviceLocation"
          :disabled="locationStore.isDetecting"
          class="w-full py-2 px-3 mb-4 rounded-lg bg-emerald-50 border border-emerald-200 text-primary-800 text-xs font-bold flex items-center justify-center gap-1.5 hover:bg-emerald-100 transition"
        >
          <Navigation class="w-4 h-4" :class="{ 'animate-spin': locationStore.isDetecting }" />
          <span>{{ locationStore.isDetecting ? 'Mendeteksi GPS...' : 'Gunakan Koordinat GPS Saya' }}</span>
        </button>

        <!-- City List -->
        <div>
          <label class="block text-xs font-semibold text-content-secondary mb-2">
            Pilih Kota Populer:
          </label>
          <div class="space-y-1 max-h-48 overflow-y-auto">
            <button
              v-for="c in POPULAR_CITIES"
              :key="c.name"
              type="button"
              @click="selectCity(c)"
              class="w-full px-3 py-2 text-xs rounded-lg flex items-center justify-between hover:bg-slate-50 transition border border-transparent hover:border-line"
            >
              <span class="font-medium text-content-primary">{{ c.name }}</span>
              <Check
                v-if="locationStore.cityName === c.name"
                class="w-4 h-4 text-primary-700"
              />
            </button>
          </div>
        </div>
      </div>
    </div>
  </div>
</template>
