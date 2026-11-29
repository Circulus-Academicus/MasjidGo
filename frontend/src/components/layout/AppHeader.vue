<script setup lang="ts">
import { computed } from 'vue'
import { RouterLink } from 'vue-router'

import AppIcon from '@/components/ui/AppIcon.vue'
import DesktopNav from '@/components/layout/DesktopNav.vue'
import HeaderAccountActions from '@/components/layout/HeaderAccountActions.vue'
import { prayerCity } from '@/mocks/profile'
import { useAuthStore } from '@/stores/auth'

const auth = useAuthStore()

const cityLabel = computed(() => auth.profile.city || prayerCity)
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

      <!-- Lokasi kota -->
      <span
        class="ml-3 hidden items-center gap-1.5 border-l border-border pl-4 text-xs font-medium text-text-secondary xl:inline-flex"
      >
        <AppIcon name="mapPin" :size="14" class="text-primary-dark" />
        {{ cityLabel }}
      </span>

      <HeaderAccountActions />
    </div>
  </header>
</template>
