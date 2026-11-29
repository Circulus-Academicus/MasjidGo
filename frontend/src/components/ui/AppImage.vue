<script setup lang="ts">
import { ref, watch } from 'vue'

import AppIcon from './AppIcon.vue'

const props = withDefaults(
  defineProps<{
    src: string
    alt: string
    /** Kelas tambahan untuk elemen <img>. */
    imageClass?: string
    /** Kelas tambahan untuk pembungkus. */
    wrapperClass?: string
    /** `eager` dipakai untuk gambar utama di atas layar. */
    loading?: 'lazy' | 'eager'
  }>(),
  {
    imageClass: '',
    wrapperClass: '',
    loading: 'lazy',
  },
)

const isLoaded = ref(false)
const hasError = ref(false)

watch(
  () => props.src,
  () => {
    isLoaded.value = false
    hasError.value = false
  },
)
</script>

<template>
  <div :class="['relative overflow-hidden bg-surface-muted', wrapperClass]">
    <div
      v-if="!isLoaded && !hasError"
      aria-hidden="true"
      class="absolute inset-0 animate-pulse bg-gradient-to-br from-surface-muted via-border/60 to-surface-muted"
    />

    <div
      v-if="hasError"
      class="flex h-full min-h-24 w-full items-center justify-center bg-primary-soft text-primary/50"
      role="img"
      :aria-label="alt"
    >
      <AppIcon name="mosque" :size="32" />
    </div>

    <img
      v-else
      :src="src"
      :alt="alt"
      :loading="loading"
      decoding="async"
      :class="[
        'h-full w-full object-cover transition-opacity duration-500',
        isLoaded ? 'opacity-100' : 'opacity-0',
        imageClass,
      ]"
      @load="isLoaded = true"
      @error="hasError = true"
    />
  </div>
</template>
