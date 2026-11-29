<script setup lang="ts">
import { RouterLink } from 'vue-router'

import AppIcon from '@/components/ui/AppIcon.vue'
import AppImage from '@/components/ui/AppImage.vue'
import type { Mosque } from '@/types/jamaah'
import { formatDistance } from '@/utils/format'

defineProps<{
  mosque: Mosque
}>()
</script>

<template>
  <article class="card card-hover group flex flex-col overflow-hidden">
    <RouterLink
      :to="`/masjid/${mosque.id}`"
      class="relative block overflow-hidden"
      :aria-label="`Lihat detail ${mosque.name}`"
    >
      <AppImage
        :src="mosque.image"
        :alt="`Foto ${mosque.name}`"
        wrapper-class="h-44 w-full"
        image-class="transition duration-500 group-hover:scale-[1.03]"
      />

      <div class="absolute inset-x-3 top-3 flex items-start justify-between gap-2">
        <span
          v-if="mosque.verified"
          class="badge bg-surface/95 text-primary shadow-sm backdrop-blur"
        >
          <AppIcon name="shieldCheck" :size="13" />
          Terverifikasi
        </span>

        <span class="badge ml-auto bg-text/70 text-white backdrop-blur">
          <AppIcon name="mapPin" :size="13" />
          {{ formatDistance(mosque.distance) }}
        </span>
      </div>
    </RouterLink>

    <div class="flex flex-1 flex-col p-4 sm:p-5">
      <h3
        class="text-base font-bold leading-snug text-text transition group-hover:text-primary sm:text-lg"
      >
        <RouterLink :to="`/masjid/${mosque.id}`">{{ mosque.name }}</RouterLink>
      </h3>

      <p class="mt-1.5 flex items-start gap-1.5 text-sm text-text-secondary">
        <AppIcon name="mapPin" :size="15" class="mt-0.5 shrink-0 text-text-muted" />
        <span class="line-clamp-2">{{ mosque.address }}</span>
      </p>

      <p class="mt-3 flex items-center gap-1.5 text-xs font-medium text-primary">
        <AppIcon name="checkCircle" :size="14" />
        {{ mosque.facility }}
      </p>

      <div class="mt-auto flex items-center justify-between gap-3 pt-4">
        <span class="min-w-0 truncate text-xs text-text-muted">{{ mosque.city }}</span>

        <RouterLink :to="`/masjid/${mosque.id}`" class="btn btn-primary btn-sm shrink-0">
          Lihat detail
          <AppIcon name="arrowRight" :size="14" />
        </RouterLink>
      </div>
    </div>
  </article>
</template>
