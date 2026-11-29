<script setup lang="ts">
import AppIcon from '@/components/ui/AppIcon.vue'
import AppImage from '@/components/ui/AppImage.vue'
import type { Mosque } from '@/types/jamaah'
import { formatDistance } from '@/utils/format'

defineProps<{
  mosque: Mosque
}>()

const emit = defineEmits<{
  openMaps: []
}>()
</script>

<template>
  <section class="card overflow-hidden">
    <div class="relative">
      <AppImage
        :src="mosque.image"
        :alt="`Foto ${mosque.name}`"
        wrapper-class="h-56 w-full sm:h-72"
        loading="eager"
      />

      <div class="absolute inset-0 bg-gradient-to-t from-text/80 via-text/20 to-transparent" />

      <span
        v-if="mosque.verified"
        class="absolute top-4 left-4 badge bg-surface/95 text-primary shadow-sm backdrop-blur"
      >
        <AppIcon name="shieldCheck" :size="14" />
        Terverifikasi
      </span>

      <div class="absolute inset-x-4 bottom-4 text-white sm:inset-x-6">
        <h2 class="text-xl font-extrabold leading-tight sm:text-2xl">
          {{ mosque.name }}
        </h2>

        <p class="mt-1.5 flex items-start gap-1.5 text-sm text-white/85">
          <AppIcon name="mapPin" :size="15" class="mt-0.5 shrink-0" />
          <span>{{ mosque.address }}</span>
        </p>
      </div>
    </div>

    <div class="flex flex-col gap-3 p-5 sm:flex-row sm:items-center sm:justify-between sm:p-6">
      <div class="flex flex-wrap items-center gap-x-4 gap-y-2 text-sm text-text-secondary">
        <span class="flex items-center gap-1.5">
          <AppIcon name="navigation" :size="15" class="text-primary" />
          {{ formatDistance(mosque.distance) }} dari lokasimu
        </span>

        <span class="flex items-center gap-1.5">
          <AppIcon name="mosque" :size="15" class="text-primary" />
          {{ mosque.city }}
        </span>
      </div>

      <button type="button" class="btn btn-primary btn-md shrink-0" @click="emit('openMaps')">
        <AppIcon name="navigation" :size="16" />
        Buka peta
      </button>
    </div>
  </section>
</template>
