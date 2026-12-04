<script setup lang="ts">
import { RouterLink } from 'vue-router'

import AppIcon from '@/components/ui/AppIcon.vue'
import AppImage from '@/components/ui/AppImage.vue'
import type { Donation } from '@/types/jamaah'
import { formatRupiah, progressPercent } from '@/utils/format'

defineProps<{
  donation: Donation
}>()
</script>

<template>
  <article class="card card-hover group overflow-hidden">
    <RouterLink
      :to="`/donasi/${donation.id}`"
      class="flex h-full flex-col focus:outline-none focus-visible:ring-2 focus-visible:ring-primary"
      :aria-label="`Lihat detail program ${donation.title}`"
    >
      <!-- Foto & Badge Sisa Hari -->
      <div class="relative overflow-hidden">
        <AppImage
          :src="donation.image"
          :alt="`Ilustrasi program ${donation.title}`"
          wrapper-class="h-40 w-full sm:h-44"
          image-class="transition duration-500 group-hover:scale-[1.03]"
        />

        <span class="badge absolute top-3 right-3 bg-text/75 text-white shadow-sm backdrop-blur">
          <AppIcon name="clock" :size="12" />
          {{ donation.daysLeft }} hari lagi
        </span>
      </div>

      <!-- Konten Utama -->
      <div class="flex flex-1 flex-col p-4 sm:p-5">
        <h3
          class="line-clamp-2 text-base font-bold leading-snug text-text transition group-hover:text-primary"
        >
          {{ donation.title }}
        </h3>

        <p class="mt-1.5 flex items-center gap-1.5 text-xs text-text-muted">
          <AppIcon name="shieldCheck" :size="14" class="shrink-0 text-primary" />
          <span class="min-w-0 truncate">{{ donation.organizer }}</span>
        </p>

        <!-- Nominal & Progress Bar -->
        <div class="mt-auto pt-4">
          <div class="flex items-end justify-between gap-2">
            <div>
              <p class="text-[11px] text-text-muted">Terkumpul</p>
              <p class="text-sm font-bold text-primary">{{ formatRupiah(donation.collected) }}</p>
            </div>

            <p class="text-[11px] text-text-muted">
              dari
              <span class="font-semibold text-text-secondary">{{
                formatRupiah(donation.target)
              }}</span>
            </p>
          </div>

          <div class="mt-2 h-1.5 overflow-hidden rounded-full bg-surface-muted">
            <div
              class="h-full rounded-full bg-primary transition-all"
              :style="{ width: `${progressPercent(donation.collected, donation.target)}%` }"
            />
          </div>
        </div>
      </div>
    </RouterLink>
  </article>
</template>