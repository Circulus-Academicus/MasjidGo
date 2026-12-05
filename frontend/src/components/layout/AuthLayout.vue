<script setup lang="ts">
import { RouterLink } from 'vue-router'

import AppIcon from '@/components/ui/AppIcon.vue'

defineProps<{
  badge?: string
  title: string
  subtitle: string
}>()
</script>

<template>
  <div
    class="relative flex min-h-screen w-full items-center justify-center overflow-hidden bg-primary-dark px-4 py-8 sm:px-6"
  >
    <main
      class="relative z-10 w-full max-w-110 rounded-2xl border border-white/15 bg-surface p-6 shadow-pop sm:p-8"
    >
      <!-- Header rata tengah -->
      <div class="flex flex-col items-center text-center">
        <RouterLink to="/" class="inline-flex items-center gap-2.5">
          <span
            class="flex h-10 w-10 items-center justify-center rounded-xl bg-primary-dark text-white shadow-xs"
          >
            <AppIcon name="mosque" :size="20" :stroke-width="1.9" />
          </span>
          <span class="text-lg font-extrabold tracking-tight text-text">MasjidGo</span>
        </RouterLink>

        <span
          v-if="badge"
          class="mt-4 inline-flex items-center gap-1.5 rounded-full border border-primary-muted bg-primary-soft px-2.5 py-1 text-[11px] font-bold tracking-wider text-primary-dark uppercase"
        >
          <span class="h-1.5 w-1.5 rounded-full bg-primary-dark" />
          {{ badge }}
        </span>

        <h1 class="mt-4 text-2xl font-extrabold tracking-tight text-text sm:text-[26px]">
          {{ title }}
        </h1>
        <p class="mt-1.5 text-sm leading-relaxed text-text-secondary">
          {{ subtitle }}
        </p>
      </div>

      <slot />
    </main>
  </div>
</template>