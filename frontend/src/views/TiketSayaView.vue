<script setup lang="ts">
import { computed, ref } from 'vue'
import { RouterLink } from 'vue-router'

import AppLayout from '@/components/layout/AppLayout.vue'
import AppIcon from '@/components/ui/AppIcon.vue'
import AsyncBoundary from '@/components/ui/AsyncBoundary.vue'
import PageBanner from '@/components/ui/PageBanner.vue'
import SegmentedTabs from '@/components/ui/SegmentedTabs.vue'
import type { IconName } from '@/components/ui/icons'
import TicketEmptyState from '@/components/jamaah/tiket/TicketEmptyState.vue'
import TicketListCard from '@/components/jamaah/tiket/TicketListCard.vue'
import { useTicketStore } from '@/stores/tickets'

const ticketStore = useTicketStore()

ticketStore.ensureLoaded()

const activeCategory = ref<'kajian' | 'jumat'>('kajian')

const isReady = computed(() => ticketStore.status === 'success')

const kajianTickets = computed(() =>
  ticketStore.tickets.filter((ticket) => ticket.category === 'Kajian'),
)

const jumatTickets = computed(() =>
  ticketStore.tickets.filter((ticket) => ticket.category === 'Jumat Berkah'),
)

const currentTickets = computed(() =>
  activeCategory.value === 'kajian' ? kajianTickets.value : jumatTickets.value,
)

const tabs = computed<{ value: string; label: string; icon: IconName; count?: number }[]>(() => [
  {
    value: 'kajian',
    label: 'Tiket Kajian',
    icon: 'bookOpen',
    count: isReady.value ? kajianTickets.value.length : undefined,
  },
  {
    value: 'jumat',
    label: 'Jumat Berkah',
    icon: 'heart',
    count: isReady.value ? jumatTickets.value.length : undefined,
  },
])

function selectCategory(value: string) {
  activeCategory.value = value === 'jumat' ? 'jumat' : 'kajian'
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

      <!-- Header, ringkasan tiket aktif, & tab kategori -->
      <PageBanner
        badge="E-Tiket Jamaah"
        title="Tiket saya"
        description="Daftar e-tiket kajian dan kupon kegiatan yang sudah kamu ambil."
      >
        <template #actions>
          <div
            class="flex w-fit items-center gap-3 rounded-xl border border-primary-muted bg-surface px-4 py-2.5 shadow-xs"
          >
            <span
              class="flex h-9 w-9 items-center justify-center rounded-lg bg-gradient-to-br from-primary to-emerald-500 text-white"
            >
              <AppIcon name="ticket" :size="17" />
            </span>

            <div>
              <p class="text-[11px] font-medium text-text-muted">Akan datang</p>
              <p class="text-lg font-extrabold leading-none text-primary-dark">
                {{ isReady ? ticketStore.activeCount : '–' }}
              </p>
            </div>
          </div>
        </template>

        <SegmentedTabs
          tone="onDark"
          :model-value="activeCategory"
          :options="tabs"
          aria-label="Kategori tiket"
          @update:model-value="selectCategory"
        />
      </PageBanner>

      <!-- Daftar tiket -->
      <section class="space-y-4">
        <div class="flex items-center gap-2.5">
          <span
            class="h-5 w-1 rounded-full"
            :class="activeCategory === 'kajian' ? 'bg-primary' : 'bg-secondary'"
          />
          <h2 class="text-lg font-bold text-text sm:text-xl">
            {{ activeCategory === 'kajian' ? 'Tiket kajian' : 'Kupon Jumat Berkah' }}
          </h2>
        </div>

        <AsyncBoundary :status="ticketStore.status" :error="ticketStore.error" @retry="ticketStore.load()">
          <div v-if="currentTickets.length" class="grid gap-4 sm:grid-cols-2 lg:grid-cols-3">
            <TicketListCard v-for="ticket in currentTickets" :key="ticket.id" :ticket="ticket" />
          </div>

          <TicketEmptyState
            v-else
            :category="activeCategory === 'kajian' ? 'tiket kajian' : 'kupon Jumat Berkah'"
            :kind="activeCategory"
          />
        </AsyncBoundary>
      </section>

      <div
        class="flex items-start gap-3 rounded-xl border border-secondary/25 bg-secondary-soft/60 px-4 py-3.5 text-xs leading-relaxed text-text sm:text-sm"
      >
        <AppIcon name="info" :size="18" class="mt-0.5 shrink-0 text-secondary" />
        <p class="text-text-secondary">
          Buka detail tiket untuk menampilkan kode QR saat hadir di lokasi kajian atau pembagian
          <span class="font-semibold text-secondary">Jumat Berkah</span>.
        </p>
      </div>
    </div>
  </AppLayout>
</template>
