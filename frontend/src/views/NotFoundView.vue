<script setup lang="ts">
import { RouterLink } from 'vue-router'

import AppLayout from '@/components/layout/AppLayout.vue'
import AppIcon from '@/components/ui/AppIcon.vue'

const suggestions = [
  { to: '/', label: 'Kembali ke beranda' },
  { to: '/jelajahi', label: 'Jelajahi masjid' },
  { to: '/tiket', label: 'Lihat tiket kegiatan' },
]
</script>

<template>
  <AppLayout>
    <div class="mx-auto max-w-lg py-8 text-center sm:py-14">
      <p class="text-6xl font-extrabold tracking-tight text-primary-muted">404</p>

      <h1 class="mt-3 text-2xl font-bold text-text">Halaman tidak ditemukan</h1>

      <p class="mt-2 text-sm leading-relaxed text-text-secondary">
        Tautan yang kamu buka mungkin sudah berubah atau tidak tersedia lagi.
      </p>

      <div class="mt-6 flex flex-col justify-center gap-2 sm:flex-row">
        <RouterLink
          v-for="suggestion in suggestions"
          :key="suggestion.to"
          :to="suggestion.to"
          class="btn btn-outline btn-md"
        >
          {{ suggestion.label }}
          <AppIcon name="chevronRight" :size="15" />
        </RouterLink>
      </div>
    </div>
  </AppLayout>
</template>
