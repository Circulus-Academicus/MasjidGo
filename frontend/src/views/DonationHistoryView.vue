<script setup lang="ts">
import { computed, onMounted, ref } from 'vue'
import { RouterLink } from 'vue-router'

import AppLayout from '@/components/layout/AppLayout.vue'
import AppIcon from '@/components/ui/AppIcon.vue'
import AsyncBoundary from '@/components/ui/AsyncBoundary.vue'
import EmptyState from '@/components/ui/EmptyState.vue'
import PageBanner from '@/components/ui/PageBanner.vue'
import SegmentedTabs from '@/components/ui/SegmentedTabs.vue'
import type { IconName } from '@/components/ui/icons'
import DonationHistoryCard from '@/components/jamaah/DonationHistoryCard.vue'
import { useLoadState } from '@/composables/useLoadState'
import { fetchUserDonations } from '@/services/donationService'
import type { ApiDonation } from '@/services/apiTypes'
import { formatRupiah } from '@/utils/format'

type HistoryFilter = 'all' | 'paid' | 'pending' | 'failed'

const { status, error, run } = useLoadState()
const items = ref<ApiDonation[]>([])
const activeFilter = ref<HistoryFilter>('all')

function apply(data: ApiDonation[]) {
  items.value = [...data].sort(
    (a, b) => new Date(b.created_at).getTime() - new Date(a.created_at).getTime(),
  )
}

function load() {
  void run(fetchUserDonations, apply)
}

onMounted(load)

const paidItems = computed(() => items.value.filter((item) => item.status === 'paid'))
const pendingItems = computed(() => items.value.filter((item) => item.status === 'pending'))
const failedItems = computed(() =>
  items.value.filter((item) => item.status === 'failed' || item.status === 'expired'),
)

const totalPaid = computed(() =>
  paidItems.value.reduce((total, item) => total + item.amount, 0),
)

const tabs = computed<{ value: string; label: string; icon: IconName; count?: number }[]>(() => {
  const ready = status.value === 'success'

  return [
    {
      value: 'all',
      label: 'Semua',
      icon: 'wallet',
      count: ready ? items.value.length : undefined,
    },
    {
      value: 'paid',
      label: 'Berhasil',
      icon: 'checkCircle',
      count: ready ? paidItems.value.length : undefined,
    },
    {
      value: 'pending',
      label: 'Menunggu',
      icon: 'clock',
      count: ready ? pendingItems.value.length : undefined,
    },
    {
      value: 'failed',
      label: 'Gagal',
      icon: 'close',
      count: ready ? failedItems.value.length : undefined,
    },
  ]
})

const filteredItems = computed(() => {
  switch (activeFilter.value) {
    case 'paid':
      return paidItems.value
    case 'pending':
      return pendingItems.value
    case 'failed':
      return failedItems.value
    default:
      return items.value
  }
})

const emptyDescription = computed(() => {
  switch (activeFilter.value) {
    case 'paid':
      return 'Belum ada donasi yang berhasil. Donasi yang sudah dibayar akan muncul di sini.'
    case 'pending':
      return 'Tidak ada donasi yang menunggu pembayaran saat ini.'
    case 'failed':
      return 'Tidak ada donasi yang gagal atau kedaluwarsa.'
    default:
      return 'Kamu belum pernah menyalurkan donasi. Yuk dukung program masjid terdekat.'
  }
})

function selectFilter(value: string) {
  if (value === 'paid' || value === 'pending' || value === 'failed') {
    activeFilter.value = value
    return
  }

  activeFilter.value = 'all'
}
</script>

<template>
  <AppLayout>
    <div class="space-y-6">
      <RouterLink
        to="/profil"
        class="inline-flex items-center gap-1.5 text-xs font-semibold text-text-muted transition hover:text-primary"
      >
        <AppIcon name="arrowLeft" :size="14" />
        Kembali ke profil
      </RouterLink>

      <PageBanner
        badge="Riwayat Donasi"
        title="Donasi yang pernah kamu salurkan"
        description="Pantau status pembayaran dan program masjid yang kamu dukung."
      >
        <template #actions>
          <div
            class="flex w-fit items-center gap-3 rounded-xl border border-primary-muted bg-surface px-4 py-2.5 shadow-xs"
          >
            <span
              class="flex h-9 w-9 items-center justify-center rounded-lg bg-gradient-to-br from-primary to-emerald-500 text-white"
            >
              <AppIcon name="wallet" :size="17" />
            </span>

            <div>
              <p class="text-[11px] font-medium text-text-muted">Total donasi berhasil</p>
              <p class="text-lg font-extrabold leading-none text-primary-dark">
                {{ status === 'success' ? formatRupiah(totalPaid) : '–' }}
              </p>
            </div>
          </div>
        </template>

        <div class="-mx-1 max-w-full overflow-x-auto px-1 pb-1">
          <SegmentedTabs
            class="w-max min-w-full sm:w-auto"
            :model-value="activeFilter"
            tone="onDark"
            :options="tabs"
            aria-label="Filter riwayat donasi"
            @update:model-value="selectFilter"
          />
        </div>
      </PageBanner>

      <section class="space-y-4">
        <div class="flex items-center gap-2.5">
          <span class="h-5 w-1 rounded-full bg-primary" />
          <h2 class="text-lg font-bold text-text sm:text-xl">Riwayat transaksi</h2>
        </div>

        <AsyncBoundary :status="status" :error="error" @retry="load">
          <div v-if="filteredItems.length" class="space-y-3">
            <DonationHistoryCard
              v-for="donation in filteredItems"
              :key="donation.id"
              :donation="donation"
            />
          </div>

          <EmptyState
            v-else
            icon="wallet"
            :title="
              activeFilter === 'all'
                ? 'Belum ada riwayat donasi'
                : 'Tidak ada donasi di kategori ini'
            "
            :description="emptyDescription"
            action-label="Lihat program donasi"
            action-to="/donasi"
          />
        </AsyncBoundary>
      </section>

      <div
        class="flex items-start gap-3 rounded-xl border border-border bg-surface-muted/50 px-4 py-3.5 text-xs leading-relaxed text-text sm:text-sm"
      >
        <AppIcon name="info" :size="18" class="mt-0.5 shrink-0 text-primary" />
        <p class="text-text-secondary">
          Status pembayaran diperbarui otomatis oleh sistem. Bila pembayaranmu belum tercatat,
          buka kembali program terkait atau hubungi pengurus masjid.
        </p>
      </div>
    </div>
  </AppLayout>
</template>
