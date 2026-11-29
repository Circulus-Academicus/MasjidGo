<script setup lang="ts">
import { RouterLink } from 'vue-router'

import AppIcon from './AppIcon.vue'
import type { IconName } from './icons'

withDefaults(
  defineProps<{
    title: string
    description: string
    icon?: IconName
    actionLabel?: string
    actionTo?: string
  }>(),
  {
    icon: 'search',
  },
)

defineEmits<{
  action: []
}>()
</script>

<template>
  <div
    class="flex flex-col items-center rounded-2xl border border-dashed border-border-strong bg-surface px-5 py-12 text-center"
  >
    <div
      class="flex h-14 w-14 items-center justify-center rounded-2xl bg-primary-soft text-primary"
    >
      <AppIcon :name="icon" :size="26" />
    </div>

    <h3 class="mt-4 text-base font-bold text-text">
      {{ title }}
    </h3>

    <p class="mt-2 max-w-sm text-sm leading-relaxed text-text-secondary">
      {{ description }}
    </p>

    <RouterLink v-if="actionTo && actionLabel" :to="actionTo" class="btn btn-primary btn-md mt-5">
      {{ actionLabel }}
      <AppIcon name="arrowRight" :size="16" />
    </RouterLink>

    <button
      v-else-if="actionLabel"
      type="button"
      class="btn btn-primary btn-md mt-5"
      @click="$emit('action')"
    >
      {{ actionLabel }}
    </button>
  </div>
</template>
