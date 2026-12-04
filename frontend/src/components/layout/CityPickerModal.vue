<script setup lang="ts">
import { computed, ref, watch } from 'vue'

import AppIcon from '@/components/ui/AppIcon.vue'
import AppModal from '@/components/ui/AppModal.vue'
import ModalHeader from '@/components/ui/ModalHeader.vue'
import { useToast } from '@/composables/useToast'
import { useLocationStore } from '@/stores/location'
import { INDONESIAN_CITIES, type IndonesiaCity } from '@/utils/location'

const location = useLocationStore()
const { show } = useToast()

const query = ref('')

const filteredCities = computed(() => {
  const keyword = query.value.trim().toLowerCase()
  if (!keyword) return INDONESIAN_CITIES

  return INDONESIAN_CITIES.filter((city) => {
    const inName = city.name.toLowerCase().includes(keyword)
    const inProvince = city.province.toLowerCase().includes(keyword)
    const inKeywords = city.keywords?.some((kw) => kw.toLowerCase().includes(keyword))
    return inName || inProvince || Boolean(inKeywords)
  })
})

watch(
  () => location.isPickerOpen,
  (isOpen) => {
    if (isOpen) {
      query.value = ''
    }
  },
)

async function handleUseCurrentLocation() {
  const result = await location.detectCurrentLocation()
  show(result.message, result.ok ? 'success' : 'info')
}

function handleSelectCity(city: IndonesiaCity) {
  location.selectCity(city)
  show(`Lokasi diatur ke ${city.name}.`, 'success')
}
</script>

<template>
  <AppModal :open="location.isPickerOpen" title="Pilih lokasi kota" size="md" @close="location.closePicker()">
    <div class="flex max-h-[85vh] w-full flex-col gap-3.5 overflow-x-hidden p-4 pb-[max(1.25rem,env(safe-area-inset-bottom))] sm:p-6">
      <ModalHeader title="Pilih lokasi kota" @close="location.closePicker()" />

      <div class="flex items-center justify-between gap-2 rounded-xl bg-surface-muted/70 px-3.5 py-2 text-xs text-text-secondary">
        <span class="flex min-w-0 items-center gap-1.5">
          <AppIcon name="mapPin" :size="14" class="shrink-0 text-primary-dark" />
          <span class="truncate">Lokasi aktif: <strong class="text-text">{{ location.cityName }}</strong></span>
        </span>
        <span class="shrink-0 rounded-full bg-surface px-2 py-0.5 text-[11px] font-semibold text-primary-dark">
          {{ location.source === 'gps' ? 'GPS' : location.source === 'manual' ? 'Manual' : 'Default' }}
        </span>
      </div>

      <button
        type="button"
        class="btn btn-outline min-h-[44px] w-full justify-center border-primary/30 bg-primary-soft/50 text-primary-dark hover:bg-primary-soft"
        :disabled="location.isLocating"
        @click="handleUseCurrentLocation"
      >
        <AppIcon name="navigation" :size="16" class="shrink-0" />
        <span>{{ location.isLocating ? 'Mendeteksi lokasi saat ini...' : 'Gunakan GPS Saat Ini' }}</span>
      </button>

      <div class="input-icon min-h-[44px] w-full min-w-0">
        <AppIcon name="search" :size="16" class="shrink-0 text-text-muted" />
        <input
          v-model="query"
          type="search"
          placeholder="Cari kota atau kabupaten (mis. Solo, Yogyakarta)..."
          class="min-w-0 flex-1 bg-transparent py-2 text-sm text-text outline-none placeholder:text-text-muted"
        />
        <button
          v-if="query"
          type="button"
          class="shrink-0 rounded-full p-1.5 text-text-muted transition hover:bg-surface-muted hover:text-text"
          aria-label="Hapus pencarian"
          @click="query = ''"
        >
          <AppIcon name="close" :size="14" />
        </button>
      </div>

      <div class="min-h-0 flex-1 space-y-1.5 overflow-y-auto pr-0.5 sm:max-h-72">
        <button
          v-for="city in filteredCities"
          :key="city.id"
          type="button"
          class="flex min-h-[48px] w-full items-center justify-between gap-3 rounded-xl border px-3.5 py-2.5 text-left transition active:scale-[0.99]"
          :class="
            location.selectedCityId === city.id
              ? 'border-primary bg-primary-soft/60 text-primary-dark'
              : 'border-border bg-surface hover:border-primary/40 hover:bg-surface-muted'
          "
          @click="handleSelectCity(city)"
        >
          <div class="min-w-0 flex-1">
            <p class="truncate text-sm font-semibold text-text">{{ city.name }}</p>
            <p class="truncate text-xs text-text-muted">{{ city.province }}</p>
          </div>

          <AppIcon
            v-if="location.selectedCityId === city.id"
            name="checkCircle"
            :size="18"
            class="shrink-0 text-primary-dark"
          />
        </button>

        <p v-if="!filteredCities.length" class="py-6 text-center text-sm text-text-muted">
          Kota tidak ditemukan. Coba kata kunci lain.
        </p>
      </div>
    </div>
  </AppModal>
</template>
