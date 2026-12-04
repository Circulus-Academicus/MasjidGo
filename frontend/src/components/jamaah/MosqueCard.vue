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
  <article class="card card-hover group overflow-hidden">
    <RouterLink
      :to="`/masjid/${mosque.id}`"
      class="flex h-full flex-col focus:outline-none focus-visible:ring-2 focus-visible:ring-primary"
      :aria-label="`Lihat detail ${mosque.name}`"
    >
      <!-- Foto & Badge Status / Jarak -->
      <div class="relative overflow-hidden">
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
      </div>

      <!-- Konten Utama: Nama & Alamat Singkat -->
      <div class="flex flex-1 flex-col justify-center p-4 sm:p-5">
        <h3
          class="line-clamp-1 text-base font-bold leading-snug text-text transition group-hover:text-primary sm:text-lg"
        >
          {{ mosque.name }}
        </h3>

        <p class="mt-1.5 flex items-center gap-1.5 text-sm text-text-secondary">
          <AppIcon name="mapPin" :size="15" class="shrink-0 text-text-muted" />
          <span class="min-w-0 truncate">{{ mosque.address }}</span>
        </p>
      </div>
    </RouterLink>
  </article>
</template>