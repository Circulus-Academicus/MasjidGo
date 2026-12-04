<script setup lang="ts">
import { RouterLink } from 'vue-router'

import AppIcon from '@/components/ui/AppIcon.vue'
</script>

<template>
  <footer class="bg-primary-dark text-white">
    <div
      class="mx-auto flex w-full max-w-[1200px] flex-col gap-5 px-4 py-8 pb-28 sm:px-6 lg:flex-row lg:items-center lg:justify-between lg:px-8 lg:py-8 lg:pb-8"
    >
      <!-- Identitas Utama MasjidGo -->
      <div class="max-w-md space-y-2.5">
        <RouterLink to="/" class="inline-flex items-center gap-2.5 text-lg font-bold text-white">
          <span
            class="flex h-9 w-9 items-center justify-center rounded-xl bg-white/15 text-white shadow-xs"
          >
            <AppIcon name="mosque" :size="20" />
          </span>
          <span>MasjidGo</span>
        </RouterLink>

        <p class="text-xs leading-relaxed text-white/80 sm:text-sm">
          Platform digital untuk terhubung dengan jadwal kajian, kegiatan sosial, dan program infaq
          masjid di sekitarmu.
        </p>
      </div>

      <!-- Highlight Tombol Tentang & Copyright -->
      <div
        class="flex flex-col items-start gap-4 border-t border-white/15 pt-4 sm:flex-row sm:items-center sm:justify-between lg:flex-col lg:items-end lg:border-none lg:pt-0"
      >
        <RouterLink
          to="/about"
          class="inline-flex items-center gap-2 rounded-full bg-white px-4 py-2 text-xs font-bold text-primary-dark shadow-sm transition hover:bg-white/90"
        >
          Tentang MasjidGo
          <AppIcon name="arrowRight" :size="14" />
        </RouterLink>

        <p class="text-xs text-white/65">© 2026 MasjidGo. Semua hak dilindungi.</p>
      </div>
    </div>
  </footer>
</template>