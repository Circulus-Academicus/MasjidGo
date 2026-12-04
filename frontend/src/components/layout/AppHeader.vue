<script setup lang="ts">
import { onMounted } from 'vue'
import { RouterLink } from 'vue-router'

import AppIcon from '@/components/ui/AppIcon.vue'
import CityPickerModal from '@/components/layout/CityPickerModal.vue'
import DesktopNav from '@/components/layout/DesktopNav.vue'
import HeaderAccountActions from '@/components/layout/HeaderAccountActions.vue'
import { useLocationStore } from '@/stores/location'

const location = useLocationStore()

onMounted(() => {
  void location.init()
})
</script>

<template>
  <header class="sticky top-0 z-50 border-b border-border bg-surface/95 backdrop-blur-md">
    <div class="mx-auto flex h-16 w-full max-w-[1200px] items-center gap-3 px-4 sm:px-6 lg:px-8">
      <!-- Brand logo dengan aksen hijau tua -->
      <RouterLink to="/" class="flex shrink-0 items-center gap-2.5" aria-label="MasjidGo — Beranda">
        <span class="flex h-9 w-9 items-center justify-center rounded-lg bg-primary-dark text-white">
          <AppIcon name="mosque" :size="20" :stroke-width="1.9" />
        </span>

        <span class="leading-tight">
          <span class="block text-base font-extrabold tracking-tight text-text">MasjidGo</span>
          <span class="hidden text-[11px] font-semibold text-primary-dark sm:block">
            Portal Jamaah
          </span>
        </span>
      </RouterLink>

      <DesktopNav />

      <!-- Lokasi kota (tampil di mobile, tablet, dan desktop) -->
      <button
        type="button"
        class="ml-1 inline-flex min-w-0 max-w-[132px] items-center gap-1 rounded-full border border-border bg-surface-muted/70 px-2.5 py-1.5 text-xs font-medium text-text-secondary transition hover:bg-surface-muted hover:text-text sm:ml-2 sm:max-w-[200px] lg:max-w-none lg:rounded-lg lg:border-0 lg:border-l lg:bg-transparent lg:py-1.5 lg:pr-2.5 lg:pl-4"
        aria-label="Pilih lokasi kota"
        @click="location.openPicker()"
      >
        <AppIcon name="mapPin" :size="14" class="shrink-0 text-primary-dark" />
        <span class="truncate">{{ location.isLocating ? 'Mendeteksi...' : location.cityName }}</span>
        <AppIcon name="chevronDown" :size="13" class="shrink-0 text-text-muted" />
      </button>

      <HeaderAccountActions />
    </div>

    <CityPickerModal />
  </header>
</template>
