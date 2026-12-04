<script setup lang="ts">
import { RouterLink } from 'vue-router'

import AppIcon from '@/components/ui/AppIcon.vue'
import AppImage from '@/components/ui/AppImage.vue'
import type { Kajian } from '@/types/jamaah'
import { formatDistance } from '@/utils/format'

defineProps<{
  kajian: Kajian
}>()
</script>

<template>
  <RouterLink
    :to="`/kajian/${kajian.id}`"
    class="card card-hover group flex flex-col overflow-hidden"
  >
    <!-- Foto & Badge Jarak / Online -->
    <div class="relative overflow-hidden">
      <AppImage
        :src="kajian.image"
        :alt="`Ilustrasi kajian ${kajian.title}`"
        wrapper-class="h-40 w-full sm:h-44"
        image-class="transition duration-500 group-hover:scale-[1.02]"
      />

      <div
        v-if="typeof kajian.distance === 'number' || kajian.isOnline"
        class="absolute inset-x-3 top-3 flex items-start justify-end gap-1.5"
      >
        <span
          v-if="typeof kajian.distance === 'number'"
          class="badge bg-text/75 text-white shadow-sm backdrop-blur"
        >
          <AppIcon name="mapPin" :size="12" />
          {{ formatDistance(kajian.distance) }}
        </span>

        <span v-if="kajian.isOnline" class="badge badge-info bg-surface/95 shadow-sm backdrop-blur">
          <AppIcon name="grid" :size="12" />
          Online
        </span>
      </div>
    </div>

    <!-- Konten Utama -->
    <div class="flex flex-1 flex-col p-4 sm:p-5">
      <!-- Judul 1 Baris (Truncate) -->
      <h3
        class="truncate text-base font-bold leading-snug text-text transition group-hover:text-primary"
      >
        {{ kajian.title }}
      </h3>

      <!-- Pemateri, Masjid, & Waktu 1 Baris -->
      <div class="mt-2 space-y-1.5">
        <p class="flex items-center gap-1.5 text-sm text-text-secondary">
          <AppIcon name="user" :size="15" class="shrink-0 text-text-muted" />
          <span class="min-w-0 truncate">{{ kajian.speaker }}</span>
        </p>

        <p class="flex items-center gap-1.5 text-xs text-text-muted">
          <AppIcon name="mosque" :size="14" class="shrink-0" />
          <span class="min-w-0 truncate">{{ kajian.mosque }}</span>
        </p>

        <p class="flex items-center gap-1.5 text-xs font-medium text-text-secondary">
          <AppIcon name="calendar" :size="14" class="shrink-0 text-primary" />
          <span class="min-w-0 truncate">{{ kajian.date }} • {{ kajian.time }}</span>
        </p>
      </div>

      <!-- Status Kuota Ringkas -->
      <div class="mt-auto pt-3.5">
        <span
          class="badge"
          :class="kajian.status === 'Kuota Penuh' ? 'badge-danger' : 'badge-secondary'"
        >
          {{
            kajian.status === 'Kuota Penuh'
              ? 'Kuota penuh'
              : `Sisa ${Math.max(kajian.quota - kajian.registered, 0)} kuota`
          }}
        </span>
      </div>
    </div>
  </RouterLink>
</template>