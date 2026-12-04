<script setup lang="ts">
import { computed } from 'vue'
import { RouterLink } from 'vue-router'

import AppIcon from '@/components/ui/AppIcon.vue'
import type { IconName } from '@/components/ui/icons'
import type { ApiDonation } from '@/services/apiTypes'
import { formatRupiah } from '@/utils/format'
import { formatSubmittedDate } from '@/utils/date'

const props = defineProps<{
  donation: ApiDonation
}>()

type StatusMeta = {
  label: string
  badgeClass: string
  icon: IconName
}

const status = computed<StatusMeta>(() => {
  switch (props.donation.status) {
    case 'paid':
      return { label: 'Berhasil', badgeClass: 'badge-primary', icon: 'checkCircle' }
    case 'pending':
      return { label: 'Menunggu pembayaran', badgeClass: 'badge-secondary', icon: 'clock' }
    case 'failed':
      return { label: 'Gagal', badgeClass: 'badge-danger', icon: 'close' }
    case 'expired':
      return { label: 'Kedaluwarsa', badgeClass: 'badge-neutral', icon: 'clock' }
    default:
      return { label: 'Diproses', badgeClass: 'badge-neutral', icon: 'wallet' }
  }
})

const title = computed(() => props.donation.campaign?.title || 'Program donasi masjid')
const mosqueName = computed(() => props.donation.campaign?.mosque?.name ?? '')
const createdAt = computed(() => {
  if (!props.donation.created_at) return 'Tanggal tidak tercatat'

  const date = new Date(props.donation.created_at)
  return Number.isNaN(date.getTime())
    ? 'Tanggal tidak tercatat'
    : formatSubmittedDate(props.donation.created_at)
})

const detailLink = computed(() =>
  props.donation.campaign_id ? `/donasi/${props.donation.campaign_id}` : '/donasi',
)

const canPayAgain = computed(() => props.donation.status === 'pending')
</script>

<template>
  <article class="card overflow-hidden">
    <div class="flex flex-col gap-4 p-5 sm:flex-row sm:items-center sm:gap-5">
      <span
        class="flex h-11 w-11 shrink-0 items-center justify-center rounded-xl"
        :class="
          donation.status === 'paid'
            ? 'bg-primary-soft text-primary-dark'
            : donation.status === 'pending'
              ? 'bg-secondary-soft text-secondary'
              : 'bg-surface-muted text-text-muted'
        "
      >
        <AppIcon :name="status.icon" :size="20" />
      </span>

      <div class="min-w-0 flex-1">
        <div class="flex flex-wrap items-start justify-between gap-2">
          <div class="min-w-0">
            <RouterLink
              :to="detailLink"
              class="text-base font-bold leading-snug text-text transition hover:text-primary-dark"
            >
              {{ title }}
            </RouterLink>

            <p class="mt-1 text-xs text-text-muted">
              {{ createdAt }}
              <template v-if="mosqueName"> · {{ mosqueName }}</template>
            </p>
          </div>

          <span class="badge shrink-0" :class="status.badgeClass">
            {{ status.label }}
          </span>
        </div>

        <div class="mt-3 flex flex-wrap items-end justify-between gap-2 border-t border-border pt-3">
          <div>
            <p class="text-[11px] text-text-muted">Nominal donasi</p>
            <p
              class="text-lg font-extrabold"
              :class="donation.status === 'paid' ? 'text-primary' : 'text-text'"
            >
              {{ formatRupiah(donation.amount) }}
            </p>
          </div>

          <RouterLink
            :to="detailLink"
            class="inline-flex items-center gap-1.5 text-xs font-semibold text-primary-dark transition hover:text-primary"
          >
            {{ canPayAgain ? 'Lanjutkan pembayaran' : 'Lihat program' }}
            <AppIcon name="chevronRight" :size="14" />
          </RouterLink>
        </div>
      </div>
    </div>
  </article>
</template>
