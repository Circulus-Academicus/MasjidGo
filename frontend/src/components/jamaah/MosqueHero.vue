<script setup lang="ts">
import AppIcon from '@/components/ui/AppIcon.vue'
import AppImage from '@/components/ui/AppImage.vue'
import type { Mosque } from '@/types/jamaah'
import { formatDistance } from '@/utils/format'

defineProps<{
  mosque: Mosque
}>()
</script>

<template>
  <section class="card overflow-hidden">
    <div class="relative">
      <AppImage
        :src="mosque.image"
        :alt="`Foto ${mosque.name}`"
        wrapper-class="h-52 w-full sm:h-68"
        loading="eager"
      />

      <div class="absolute inset-0 bg-gradient-to-t from-text/75 via-text/15 to-transparent" />

      <span
        v-if="mosque.verified"
        class="badge bg-surface/95 text-primary shadow-sm backdrop-blur absolute top-3.5 left-3.5 sm:top-4 sm:left-4"
      >
        <AppIcon name="shieldCheck" :size="14" />
        Terverifikasi
      </span>

      <div class="absolute inset-x-4 bottom-3.5 text-white sm:inset-x-6 sm:bottom-5">
        <h2 class="text-xl font-extrabold leading-tight sm:text-2xl">
          {{ mosque.name }}
        </h2>
      </div>
    </div>

    <div
      class="flex flex-wrap items-center gap-x-4 gap-y-1.5 px-4 py-3.5 text-xs text-text-secondary sm:px-6 sm:py-4 sm:text-sm"
    >
      <span class="inline-flex items-center gap-1.5">
        <AppIcon name="navigation" :size="14" class="shrink-0 text-primary" />
        {{ formatDistance(mosque.distance) }} dari lokasimu
      </span>

      <span class="inline-flex items-center gap-1.5">
        <AppIcon name="mosque" :size="14" class="shrink-0 text-primary" />
        {{ mosque.city }}
      </span>
    </div>
  </section>
</template>