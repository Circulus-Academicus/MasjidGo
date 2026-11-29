<script setup lang="ts">
import { RouterLink } from 'vue-router'

import AppIcon from '@/components/ui/AppIcon.vue'
import AppImage from '@/components/ui/AppImage.vue'
import type { Donation } from '@/types/jamaah'
import { formatNumber, formatRupiah, progressPercent } from '@/utils/format'

defineProps<{
  donation: Donation
}>()
</script>

<template>
  <article class="card card-hover flex flex-col overflow-hidden">
    <div class="relative">
      <AppImage
        :src="donation.image"
        :alt="`Ilustrasi program ${donation.title}`"
        wrapper-class="h-40 w-full sm:h-44"
      />

      <span class="badge absolute top-3 right-3 bg-text/70 text-white backdrop-blur">
        <AppIcon name="clock" :size="12" />
        {{ donation.daysLeft }} hari lagi
      </span>
    </div>

    <div class="flex flex-1 flex-col p-5">
      <h3 class="text-base font-bold leading-snug text-text">
        {{ donation.title }}
      </h3>

      <p class="mt-1 flex items-center gap-1.5 text-xs text-text-muted">
        <AppIcon name="shieldCheck" :size="14" class="shrink-0 text-primary" />
        <span class="truncate">{{ donation.organizer }}</span>
      </p>

      <p class="mt-2 line-clamp-2 text-sm leading-relaxed text-text-secondary">
        {{ donation.description }}
      </p>

      <div class="mt-4">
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

        <div class="mt-2 flex items-center justify-between text-[11px]">
          <span class="font-semibold text-primary">
            {{ Math.round(progressPercent(donation.collected, donation.target)) }}% tercapai
          </span>
          <span class="text-text-muted">{{ formatNumber(donation.donors) }} donatur</span>
        </div>
      </div>

      <RouterLink :to="`/donasi/${donation.id}`" class="btn btn-primary btn-md mt-4 w-full">
        <AppIcon name="wallet" :size="16" />
        Salurkan donasi
      </RouterLink>
    </div>
  </article>
</template>
