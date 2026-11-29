<script setup lang="ts">
import { RouterLink } from 'vue-router'

import AppIcon from '@/components/ui/AppIcon.vue'

const footerLinks = [
  { to: '/about', label: 'Tentang' },
  { to: '/jelajahi', label: 'Jelajahi' },
  { to: '/tiket', label: 'Tiket' },
  { to: '/donasi', label: 'Donasi' },
  { to: '/masuk', label: 'Masuk' },
]
</script>

<template>
  <footer class="border-t border-border bg-surface">
    <div
      class="mx-auto flex w-full max-w-[1200px] flex-col gap-4 px-4 py-6 pb-24 sm:px-6 lg:flex-row lg:items-center lg:justify-between lg:px-8 lg:pb-6"
    >
      <RouterLink to="/" class="flex items-center gap-2 text-sm font-bold text-text">
        <span
          class="flex h-7 w-7 items-center justify-center rounded-md bg-primary-soft text-primary"
        >
          <AppIcon name="mosque" :size="16" />
        </span>
        MasjidGo
      </RouterLink>

      <nav
        class="flex flex-wrap gap-x-5 gap-y-2 text-xs text-text-muted"
        aria-label="Navigasi footer"
      >
        <RouterLink
          v-for="link in footerLinks"
          :key="link.to"
          :to="link.to"
          class="transition hover:text-primary"
        >
          {{ link.label }}
        </RouterLink>
      </nav>

      <p class="text-xs text-text-muted">© 2026 MasjidGo</p>
    </div>
  </footer>
</template>
