<script setup lang="ts">
import { RouterLink } from 'vue-router'

import AppIcon from '@/components/ui/AppIcon.vue'
import AppImage from '@/components/ui/AppImage.vue'
import type { Kajian } from '@/types/jamaah'
import { clampPercent, formatDistance } from '@/utils/format'

defineProps<{
  kajian: Kajian
}>()
</script>

<template>
  <RouterLink
    :to="`/kajian/${kajian.id}`"
    class="card card-hover group flex flex-col overflow-hidden"
  >
    <div class="relative">
      <AppImage
        :src="kajian.image"
        :alt="`Ilustrasi kajian ${kajian.title}`"
        wrapper-class="h-40 w-full sm:h-44"
        image-class="group-hover:scale-[1.02]"
      />

      <div class="absolute inset-x-3 top-3 flex items-start justify-between gap-2">
        <span class="badge bg-surface/95 text-primary shadow-sm backdrop-blur">
          {{ kajian.category }}
        </span>

        <div class="ml-auto flex items-center gap-1.5">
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
    </div>

    <div class="flex flex-1 flex-col p-4 sm:p-5">
      <h3
        class="line-clamp-2 text-base font-bold leading-snug text-text transition group-hover:text-primary"
      >
        {{ kajian.title }}
      </h3>

      <p class="mt-2 flex items-center gap-1.5 text-sm text-text-secondary">
        <AppIcon name="user" :size="15" class="shrink-0 text-text-muted" />
        <span class="truncate">{{ kajian.speaker }}</span>
      </p>

      <p class="mt-1 flex items-center gap-1.5 text-xs text-text-muted">
        <AppIcon name="mosque" :size="14" class="shrink-0" />
        <span class="truncate">{{ kajian.mosque }}</span>
      </p>

      <div class="mt-3 space-y-1.5 rounded-xl bg-background p-3">
        <div class="flex items-center gap-1.5">
          <AppIcon name="calendar" :size="14" class="shrink-0 text-primary" />
          <p class="text-xs font-semibold text-text">
            {{ kajian.date }}
          </p>
        </div>

        <div class="flex items-center gap-1.5">
          <AppIcon name="clock" :size="14" class="shrink-0 text-primary" />
          <p class="text-xs text-text-secondary">
            {{ kajian.time }}
          </p>
        </div>
      </div>

      <div class="mt-3 space-y-1.5">
        <div class="flex items-center justify-between text-[11px]">
          <span class="text-text-muted">Kuota peserta</span>
          <span class="font-semibold text-text-secondary">
            {{ kajian.registered }}/{{ kajian.quota }}
          </span>
        </div>

        <div class="h-1.5 overflow-hidden rounded-full bg-surface-muted">
          <div
            class="h-full rounded-full bg-primary transition-all"
            :style="{ width: `${clampPercent((kajian.registered / kajian.quota) * 100)}%` }"
          />
        </div>
      </div>

      <div class="mt-auto flex items-center justify-between gap-2 pt-4">
        <span
          class="badge"
          :class="kajian.status === 'Kuota Penuh' ? 'badge-danger' : 'badge-secondary'"
        >
          {{
            kajian.status === 'Kuota Penuh'
              ? 'Kuota penuh'
              : `Sisa ${Math.max(kajian.quota - kajian.registered, 0)} kursi`
          }}
        </span>

        <span
          class="inline-flex items-center gap-1 rounded-md bg-primary-soft px-3 py-1.5 text-xs font-semibold text-primary transition group-hover:bg-primary group-hover:text-white"
        >
          Detail
          <AppIcon name="chevronRight" :size="14" class="transition group-hover:translate-x-0.5" />
        </span>
      </div>
    </div>
  </RouterLink>
</template>
