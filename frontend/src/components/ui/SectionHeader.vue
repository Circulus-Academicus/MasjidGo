<script setup lang="ts">
import { RouterLink } from 'vue-router'

import AppIcon from './AppIcon.vue'

defineProps<{
  title: string
  description?: string
  linkTo?: string
  linkLabel?: string
}>()
</script>

<template>
  <div class="flex flex-wrap items-end justify-between gap-3">
    <div class="min-w-0">
      <h2 class="text-lg font-bold text-text sm:text-xl">
        {{ title }}
      </h2>

      <p v-if="description" class="mt-1 text-sm text-text-secondary">
        {{ description }}
      </p>
    </div>

    <slot name="action">
      <RouterLink v-if="linkTo" :to="linkTo" class="link-more group">
        {{ linkLabel ?? 'Lihat semua' }}
        <AppIcon name="arrowRight" :size="16" class="transition group-hover:translate-x-0.5" />
      </RouterLink>
    </slot>
  </div>
</template>
