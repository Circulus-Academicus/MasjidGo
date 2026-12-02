
<script setup lang="ts">
import { RouterLink } from 'vue-router'

import AppIcon from '@/components/ui/AppIcon.vue'
import type { EntityId } from '@/types/jamaah'

defineProps<{
  title: string
  summary: string
  speaker: string
  speakerRole: string
  mosque: string
  mosqueId: EntityId
  verified: boolean
  date: string
  time: string
  location: string
  city: string
  isOnline: boolean
}>()

defineEmits<{
  openMaps: []
}>()
</script>

<template>
  <section class="card card-pad">
    <h2 class="text-xl font-extrabold leading-tight text-text sm:text-2xl">
      {{ title }}
    </h2>

    <p class="mt-2 text-sm leading-relaxed text-text-secondary">
      {{ summary }}
    </p>

    <div class="my-5 space-y-3 border-y border-border py-4">
      <div class="flex items-start gap-2.5">
        <AppIcon name="user" :size="16" class="mt-0.5 shrink-0 text-primary" />

        <div class="min-w-0">
          <p class="text-[11px] font-medium tracking-wide text-text-muted uppercase">
            Pemateri
          </p>
          <p class="truncate text-sm font-semibold text-text">{{ speaker }}</p>
          <p class="text-xs text-text-muted">{{ speakerRole }}</p>
        </div>
      </div>

      <div class="flex items-start gap-2.5">
        <AppIcon name="mosque" :size="16" class="mt-0.5 shrink-0 text-primary" />

        <div class="min-w-0 flex-1">
          <p class="text-[11px] font-medium tracking-wide text-text-muted uppercase">
            Penyelenggara
          </p>

          <RouterLink
            :to="`/masjid/${mosqueId}`"
            class="inline-flex items-center gap-1.5 text-sm font-semibold text-text hover:text-primary"
          >
            <span class="truncate">{{ mosque }}</span>
            <AppIcon name="chevronRight" :size="14" class="text-text-muted" />
          </RouterLink>
        </div>

        <span v-if="verified" class="badge badge-primary shrink-0">
          <AppIcon name="shieldCheck" :size="13" />
          Terverifikasi
        </span>
      </div>
    </div>

    <div class="grid gap-4 sm:grid-cols-2">
      <div class="flex items-start gap-2.5">
        <AppIcon name="calendar" :size="16" class="mt-0.5 shrink-0 text-primary" />

        <div class="min-w-0">
          <p class="text-[11px] font-medium tracking-wide text-text-muted uppercase">
            Tanggal &amp; waktu
          </p>
          <p class="mt-0.5 text-sm font-semibold text-text">{{ date }}</p>
          <p class="text-xs text-text-secondary">{{ time }}</p>
          <span v-if="isOnline" class="badge badge-info mt-1.5">
            Tersedia online
          </span>
        </div>
      </div>

      <div class="flex items-start gap-2.5">
        <AppIcon name="mapPin" :size="16" class="mt-0.5 shrink-0 text-primary" />

        <div class="min-w-0 flex-1">
          <p class="text-[11px] font-medium tracking-wide text-text-muted uppercase">
            Lokasi
          </p>
          <p class="mt-0.5 text-sm font-semibold text-text">{{ location }}</p>
          <p class="text-xs text-text-secondary">{{ city }}</p>

          <button
            type="button"
            class="mt-1.5 inline-flex items-center gap-1 text-xs font-semibold text-primary transition hover:text-primary-hover"
            @click="$emit('openMaps')"
          >
            Lihat peta
            <AppIcon name="external" :size="12" />
          </button>
        </div>
      </div>
    </div>
  </section>
</template>
