<script setup lang="ts">
import { RouterLink } from 'vue-router'

import AppIcon from '@/components/ui/AppIcon.vue'
import AppImage from '@/components/ui/AppImage.vue'
import type { JumatBerkah } from '@/types/jamaah'
import { clampPercent, formatDistance } from '@/utils/format'

defineProps<{
  item: JumatBerkah
}>()
</script>

<template>
  <RouterLink
    :to="`/jumat-berkah/${item.id}`"
    class="card card-hover group flex flex-col overflow-hidden"
  >
    <div class="relative">
      <AppImage
        :src="item.image"
        :alt="`Ilustrasi ${item.title}`"
        wrapper-class="h-40 w-full sm:h-44"
        image-class="group-hover:scale-[1.02]"
      />

      <div class="absolute inset-x-3 top-3 flex items-start justify-between gap-2">
        <span class="badge bg-surface/95 text-secondary shadow-sm backdrop-blur">
          <AppIcon name="heart" :size="12" />
          Jumat Berkah
        </span>

        <span
          v-if="typeof item.distance === 'number'"
          class="badge ml-auto bg-text/75 text-white shadow-sm backdrop-blur"
        >
          <AppIcon name="mapPin" :size="12" />
          {{ formatDistance(item.distance) }}
        </span>
      </div>
    </div>

    <div class="flex flex-1 flex-col p-4 sm:p-5">
      <h3
        class="line-clamp-2 text-base font-bold leading-snug text-text transition group-hover:text-primary"
      >
        {{ item.title }}
      </h3>

      <p class="mt-2 flex items-center gap-1.5 text-sm text-text-secondary">
        <AppIcon name="mosque" :size="15" class="shrink-0 text-text-muted" />
        <span class="truncate">{{ item.mosque }}</span>
      </p>

      <p class="mt-1 line-clamp-1 text-xs text-text-muted">Menu: {{ item.menu }}</p>

      <div class="mt-3 space-y-1.5 rounded-xl bg-background p-3">
        <div class="flex items-center gap-1.5">
          <AppIcon name="calendar" :size="14" class="shrink-0 text-primary" />
          <p class="text-xs font-semibold text-text">{{ item.date }}</p>
        </div>

        <div class="flex items-center gap-1.5">
          <AppIcon name="clock" :size="14" class="shrink-0 text-primary" />
          <p class="text-xs text-text-secondary">{{ item.time }}</p>
        </div>
      </div>

      <div class="mt-3 space-y-1.5">
        <div class="flex items-center justify-between text-[11px]">
          <span class="text-text-muted">Kupon diambil</span>
          <span class="font-semibold text-text-secondary">{{ item.claimed }}/{{ item.quota }}</span>
        </div>

        <div class="h-1.5 overflow-hidden rounded-full bg-surface-muted">
          <div
            class="h-full rounded-full bg-secondary transition-all"
            :style="{ width: `${clampPercent((item.claimed / item.quota) * 100)}%` }"
          />
        </div>
      </div>

      <div class="mt-auto flex items-center justify-between gap-2 pt-4">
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
