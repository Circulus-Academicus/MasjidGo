<script setup lang="ts">
import { computed } from 'vue'

import { iconPaths, type IconName } from './icons'

const props = withDefaults(
  defineProps<{
    name: IconName
    /** Ukuran dalam pixel (default 20). */
    size?: number
    strokeWidth?: number
    /** Isi bila ikon berdiri sendiri dan perlu dibacakan screen reader. */
    label?: string
  }>(),
  {
    size: 20,
    strokeWidth: 1.75,
  },
)

const paths = computed(() => iconPaths[props.name] ?? [])
</script>

<template>
  <svg
    :width="size"
    :height="size"
    viewBox="0 0 24 24"
    fill="none"
    stroke="currentColor"
    :stroke-width="strokeWidth"
    stroke-linecap="round"
    stroke-linejoin="round"
    :role="label ? 'img' : undefined"
    :aria-hidden="label ? undefined : 'true'"
    :aria-label="label"
    focusable="false"
    class="shrink-0"
  >
    <path v-for="(path, index) in paths" :key="index" :d="path" />
  </svg>
</template>
