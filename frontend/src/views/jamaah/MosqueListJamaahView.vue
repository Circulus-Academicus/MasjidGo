<script setup lang="ts">
import { ref, onMounted, watch } from 'vue'
import { RouterLink } from 'vue-router'
import { Search, Building2, MapPin, ChevronRight } from 'lucide-vue-next'
import JamaahLayout from '@/layouts/JamaahLayout.vue'
import { mosqueService } from '@/services/mosqueService'
import { useLocationStore } from '@/stores/location'
import { formatDistance } from '@/utils/format'
import type { Mosque } from '@/types'

const locationStore = useLocationStore()
const mosques = ref<Mosque[]>([])
const isLoading = ref(true)
const searchQuery = ref('')

async function fetchMosques() {
  try {
    isLoading.value = true
    const list = await mosqueService.listMosques({
      lat: locationStore.lat,
      lng: locationStore.lng,
      radius_km: locationStore.radiusKm,
      q: searchQuery.value.trim() || undefined,
    })
    mosques.value = Array.isArray(list) ? list : []
  } catch (err) {
    console.warn('Gagal mengambil daftar masjid:', err)
  } finally {
    isLoading.value = false
  }
}

onMounted(() => {
  fetchMosques()
})

watch(
  () => [locationStore.lat, locationStore.lng, locationStore.radiusKm],
  () => {
    fetchMosques()
  }
)
</script>

<template>
  <JamaahLayout>
    <div class="p-4 space-y-4">
      <div>
        <h2 class="text-base font-bold text-content-primary">Daftar Masjid Terverifikasi</h2>
        <p class="text-xs text-content-secondary mt-0.5">
          Menampilkan masjid resmi dalam radius {{ locationStore.radiusKm }} km dari lokasi Anda.
        </p>
      </div>

      <!-- Search Input -->
      <form @submit.prevent="fetchMosques" class="relative">
        <Search class="w-4 h-4 text-content-muted absolute left-3 top-3" />
        <input
          v-model="searchQuery"
          type="text"
          placeholder="Cari nama atau alamat masjid..."
          class="w-full pl-9 pr-4 py-2 text-xs border border-line rounded-xl focus:border-primary-600 focus:outline-none bg-surface"
        />
      </form>

      <!-- Mosque List -->
      <div v-if="isLoading" class="space-y-3">
        <div v-for="i in 3" :key="i" class="h-20 bg-slate-100 rounded-xl animate-pulse"></div>
      </div>

      <div v-else-if="mosques.length === 0" class="p-8 bg-surface border border-line rounded-2xl text-center">
        <Building2 class="w-10 h-10 text-content-muted mx-auto mb-2" />
        <h3 class="text-xs font-bold text-content-primary">Tidak Ada Masjid Ditemukan</h3>
        <p class="text-xs text-content-secondary mt-1">Coba sesuaikan kata kunci pencarian atau perluas radius.</p>
        <button
          type="button"
          @click="locationStore.setRadius(20)"
          class="mt-3 px-4 py-1.5 bg-primary-700 text-white rounded-lg text-xs font-semibold"
        >
          Perluas Radius ke 20 km
        </button>
      </div>

      <div v-else class="space-y-3">
        <RouterLink
          v-for="m in mosques"
          :key="m.id"
          :to="`/masjid/${m.id}`"
          class="bg-surface border border-line rounded-xl p-4 flex items-center justify-between hover:border-primary-600 transition shadow-card block"
        >
          <div class="flex-1 pr-3">
            <div class="flex items-center gap-2">
              <span class="text-sm font-bold text-content-primary line-clamp-1">{{ m.name }}</span>
              <span
                v-if="m.status === 'verified'"
                class="text-[10px] font-semibold text-primary-800 bg-primary-50 px-2 py-0.5 rounded border border-primary-200 shrink-0"
              >
                Terverifikasi DMI
              </span>
            </div>
            <p class="text-xs text-content-secondary line-clamp-1 mt-1">{{ m.address }}</p>
          </div>

          <div class="text-right shrink-0 flex items-center gap-2">
            <div>
              <span class="text-xs font-bold text-primary-700 tabular-nums">
                {{ formatDistance(m.distance_meters) }}
              </span>
              <span class="block text-[10px] text-content-muted">Jarak</span>
            </div>
            <ChevronRight class="w-4 h-4 text-content-muted" />
          </div>
        </RouterLink>
      </div>
    </div>
  </JamaahLayout>
</template>
