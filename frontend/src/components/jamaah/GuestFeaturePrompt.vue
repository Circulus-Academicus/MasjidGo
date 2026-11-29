<script setup lang="ts">
import { RouterLink } from 'vue-router'

import AppIcon from '@/components/ui/AppIcon.vue'

withDefaults(
  defineProps<{
    title?: string
    description?: string
    /** Halaman tujuan setelah masuk; kosong berarti beranda. */
    redirectTo?: string
  }>(),
  {
    title: 'Masuk untuk fitur lengkap',
    description:
      'Ikuti kajian, ambil kupon Jumat Berkah, dan salurkan donasi setelah masuk ke akunmu.',
    redirectTo: undefined,
  },
)
</script>

<template>
  <section
    class="card card-pad flex flex-col gap-4 border-primary-muted bg-primary-soft/40 sm:flex-row sm:items-center sm:justify-between"
  >
    <div class="flex items-start gap-3">
      <span
        class="flex h-10 w-10 shrink-0 items-center justify-center rounded-lg bg-primary-dark text-white"
      >
        <AppIcon name="lock" :size="18" />
      </span>

      <div>
        <h2 class="text-base font-bold text-text">{{ title }}</h2>
        <p class="mt-1 text-sm leading-relaxed text-text-secondary">{{ description }}</p>
      </div>
    </div>

    <div class="flex shrink-0 flex-wrap gap-2">
      <RouterLink
        :to="{ path: '/masuk', query: redirectTo ? { redirect: redirectTo } : {} }"
        class="btn btn-primary btn-md bg-primary-dark hover:bg-primary-hover"
      >
        Masuk
      </RouterLink>
      <RouterLink
        :to="{ path: '/daftar', query: redirectTo ? { redirect: redirectTo } : {} }"
        class="btn btn-outline btn-md"
      >
        Daftar
      </RouterLink>
    </div>
  </section>
</template>
