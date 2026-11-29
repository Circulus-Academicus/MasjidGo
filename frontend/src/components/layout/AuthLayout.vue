<script setup lang="ts">
import { RouterLink } from 'vue-router'

import AppIcon from '@/components/ui/AppIcon.vue'
import { authMosqueImage } from '@/mocks/mosques'

withDefaults(
  defineProps<{
    badge?: string
    title: string
    subtitle: string
  }>(),
  {
    badge: 'Akun jamaah',
  },
)
</script>

<template>
  <div
    class="relative flex min-h-screen w-full items-center justify-center overflow-hidden bg-primary-dark bg-cover bg-center px-4 py-8 sm:px-6"
    :style="{ backgroundImage: `url('${authMosqueImage}')` }"
  >
    <div
      aria-hidden="true"
      class="pointer-events-none absolute inset-0 bg-linear-to-br from-primary-dark/75 via-slate-950/60 to-primary-dark/80"
    />

    <main
      class="relative z-10 w-full max-w-110 rounded-2xl border border-white/40 bg-surface/40 p-5 shadow-pop backdrop-blur-md sm:p-7"
    >
      <div class="flex items-center justify-between gap-2">
        <RouterLink to="/" class="inline-flex items-center gap-2.5">
          <span class="flex h-9 w-9 items-center justify-center rounded-lg bg-primary-dark text-white shadow-xs">
            <AppIcon name="mosque" :size="19" :stroke-width="1.9" />
          </span>
          <span class="text-base font-extrabold tracking-tight text-text">MasjidGo</span>
        </RouterLink>

        <span
          class="inline-flex items-center gap-1.5 rounded-full border border-primary-muted bg-primary-soft/90 px-2.5 py-1 text-[11px] font-bold tracking-wider text-primary-dark uppercase"
        >
          <span class="h-1.5 w-1.5 rounded-full bg-primary-dark" />
          {{ badge }}
        </span>
      </div>

      <div class="mt-5">
        <h1 class="text-2xl font-extrabold tracking-tight text-text sm:text-[26px]">
          {{ title }}
        </h1>
        <p class="mt-1 text-sm leading-relaxed font-medium text-text/80">
          {{ subtitle }}
        </p>
      </div>

      <slot />
    </main>
  </div>
</template>