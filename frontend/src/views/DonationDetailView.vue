<script setup lang="ts">
import { computed, ref } from 'vue'
import { useRoute } from 'vue-router'

import DonationSheet from '@/components/donations/DonationSheet.vue'
import AppLayout from '@/components/layout/AppLayout.vue'
import AppIcon from '@/components/ui/AppIcon.vue'
import AppImage from '@/components/ui/AppImage.vue'
import DetailToolbar from '@/components/ui/DetailToolbar.vue'
import AsyncBoundary from '@/components/ui/AsyncBoundary.vue'
import EmptyState from '@/components/ui/EmptyState.vue'
import SkeletonDetail from '@/components/ui/SkeletonDetail.vue'
import { useDonationStore } from '@/stores/donations'
import { formatNumber, formatRupiah, progressPercent } from '@/utils/format'

const route = useRoute()
const store = useDonationStore()
const showModal = ref(false)

store.ensureLoaded()

const donation = computed(() => store.getById(String(route.params.id)))

const percent = computed(() =>
  donation.value ? Math.round(progressPercent(donation.value.collected, donation.value.target)) : 0,
)

const stats = computed(() =>
  donation.value
    ? [
        { label: 'Target dana', value: formatRupiah(donation.value.target) },
        { label: 'Jumlah donatur', value: formatNumber(donation.value.donors) },
        { label: 'Sisa waktu', value: `${donation.value.daysLeft} hari` },
      ]
    : [],
)
</script>

<template>
  <AppLayout>
    <AsyncBoundary :status="store.status" :error="store.error" @retry="store.load()">
      <template #loading>
        <SkeletonDetail />
      </template>

      <div v-if="donation" class="space-y-5">
        <DetailToolbar eyebrow="Donasi" title="Detail program" back-to="/donasi" />

        <div class="grid gap-5 lg:grid-cols-3 lg:items-start">
          <div class="space-y-5 lg:col-span-2">
            <section class="card overflow-hidden">
              <AppImage
                :src="donation.image"
                :alt="`Ilustrasi program ${donation.title}`"
                wrapper-class="h-56 w-full sm:h-72"
                loading="eager"
              />

              <div class="p-5 sm:p-6">
                <h1 class="text-xl font-extrabold leading-tight text-text sm:text-2xl">
                  {{ donation.title }}
                </h1>
                <p class="mt-1.5 flex items-center gap-1.5 text-sm text-text-muted">
                  <AppIcon name="shieldCheck" :size="15" class="shrink-0 text-primary" />
                  {{ donation.organizer }}
                </p>
                <p class="mt-4 text-sm leading-7 text-text-secondary">
                  {{ donation.description }}
                </p>
              </div>
            </section>

            <section class="card card-pad">
              <h2 class="text-base font-bold text-text">Info program</h2>
              <dl class="mt-4 grid grid-cols-2 gap-4 sm:grid-cols-3">
                <div v-for="item in stats" :key="item.label">
                  <dt class="text-[11px] text-text-muted">{{ item.label }}</dt>
                  <dd class="mt-1 text-sm font-bold text-text">{{ item.value }}</dd>
                </div>
              </dl>
            </section>
          </div>

          <aside class="space-y-4 lg:sticky lg:top-20">
            <section class="card card-pad">
              <p class="text-xs font-medium text-text-muted">Terkumpul</p>
              <p class="mt-1 text-2xl font-extrabold text-primary">
                {{ formatRupiah(donation.collected) }}
              </p>
              <p class="text-xs text-text-muted">dari {{ formatRupiah(donation.target) }}</p>

              <div class="mt-3 h-2 overflow-hidden rounded-full bg-surface-muted">
                <div
                  class="h-full rounded-full bg-primary transition-all"
                  :style="{ width: `${percent}%` }"
                />
              </div>

              <div class="mt-2 flex items-center justify-between text-[11px]">
                <span class="font-semibold text-primary">{{ percent }}% tercapai</span>
                <span class="text-text-muted">{{ formatNumber(donation.donors) }} donatur</span>
              </div>

              <button
                type="button"
                class="btn btn-primary btn-lg mt-5 w-full"
                @click="showModal = true"
              >
                <AppIcon name="wallet" :size="17" />
                Salurkan donasi
              </button>
            </section>

            <div
              class="flex items-start gap-2.5 rounded-lg border border-primary-muted bg-primary-soft p-4"
            >
              <AppIcon name="shieldCheck" :size="16" class="mt-0.5 shrink-0 text-primary" />
              <p class="text-xs leading-relaxed text-primary-dark">
                Program dikelola langsung oleh takmir masjid terverifikasi.
              </p>
            </div>
          </aside>
        </div>

        <DonationSheet
          :open="showModal"
          :donation-id="donation.id"
          :program-title="donation.title"
          :organizer-name="donation.organizer"
          @close="showModal = false"
        />
      </div>

      <EmptyState
        v-else
        icon="wallet"
        title="Program nggak ketemu"
        description="Program donasinya sudah nggak ada atau link-nya berubah."
        action-label="Lihat semua program"
        action-to="/donasi"
      />
    </AsyncBoundary>
  </AppLayout>
</template>
