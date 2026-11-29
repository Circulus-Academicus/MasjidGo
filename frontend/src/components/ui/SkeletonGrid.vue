<script setup lang="ts">
import SkeletonCard from '@/components/ui/SkeletonCard.vue'

withDefaults(
  defineProps<{
    count?: number
    gridClass?: string
  }>(),
  {
    count: 3,
    gridClass: 'sm:grid-cols-2 lg:grid-cols-3',
  },
)
</script>

<template>
  <div role="status" aria-live="polite">
    <span class="sr-only">Memuat data…</span>

    <div class="grid gap-4" :class="gridClass">
      <SkeletonCard v-for="index in count" :key="index" />
    </div>
  </div>
</template>
