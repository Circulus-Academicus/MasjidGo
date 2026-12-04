<script setup lang="ts">
import { RouterLink } from 'vue-router'

import AppIcon from '@/components/ui/AppIcon.vue'
import AppImage from '@/components/ui/AppImage.vue'
import type { JumatBerkah } from '@/types/jamaah'
import { formatDistance } from '@/utils/format'

defineProps<{
  item: JumatBerkah
}>()
</script>

<template>
  <RouterLink
    :to="`/jumat-berkah/${item.id}`"
    class="card card-hover group flex flex-col overflow-hidden"
  >
    <!-- Foto & Badge Jarak -->
    <div class="relative overflow-hidden">
      <AppImage
        :src="item.image"
        :alt="`Ilustrasi ${item.title}`"
        wrapper-class="h-40 w-full sm:h-44"
        image-class="transition duration-500 group-hover:scale-[1.02]"
      />

      <div
        v-if="typeof item.distance === 'number'"
        class="absolute inset-x-3 top-3 flex items-start justify-end gap-1.5"
      >
        <span class="badge bg-text/75 text-white shadow-sm backdrop-blur">
          <AppIcon name="mapPin" :size="12" />
          {{ formatDistance(item.distance) }}
        </span>
      </div>
    </div>

    <!-- Konten Utama -->
    <div class="flex flex-1 flex-col p-4 sm:p-5">
      <!-- Judul 1 Baris (Truncate) -->
      <h3
        class="truncate text-base font-bold leading-snug text-text transition group-hover:text-primary"
      >
        {{ item.title }}
      </h3>

      <!-- Masjid, Menu, & Waktu (Konsisten dengan KajianCard) -->
      <div class="mt-2.5 space-y-1.5 text-xs text-text-secondary">
        <p class="flex items-center gap-2">
          <AppIcon name="mosque" :size="14" class="shrink-0 text-text-muted" />
          <span class="min-w-0 truncate">{{ item.mosque }}</span>
        </p>

        <p class="flex items-center gap-2">
          <AppIcon name="heart" :size="14" class="shrink-0 text-text-muted" />
          <span class="min-w-0 truncate">{{ item.menu }}</span>
        </p>

        <p class="flex items-center gap-2">
          <AppIcon name="calendar" :size="14" class="shrink-0 text-text-muted" />
          <span class="min-w-0 truncate">{{ item.date }} • {{ item.time }}</span>
        </p>
      </div>

      <!-- Status Kupon Ringkas -->
      <div class="mt-auto pt-3.5">
        <span
          class="badge"
          :class="item.status === 'Kupon Habis' ? 'badge-danger' : 'badge-secondary'"
        >
          {{
            item.status === 'Kupon Habis'
              ? 'Kupon habis'
              : `Sisa ${Math.max(item.quota - item.claimed, 0)} kupon`
          }}
        </span>
      </div>
    </div>
  </RouterLink>
</template>