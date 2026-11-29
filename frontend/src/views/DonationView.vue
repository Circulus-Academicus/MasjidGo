<script setup lang="ts">
import { computed, ref } from 'vue'

import AppLayout from '@/components/layout/AppLayout.vue'
import AppIcon from '@/components/ui/AppIcon.vue'
import AsyncBoundary from '@/components/ui/AsyncBoundary.vue'
import EmptyState from '@/components/ui/EmptyState.vue'
import PageBanner from '@/components/ui/PageBanner.vue'
import DonationCard from '@/components/jamaah/DonationCard.vue'
import { useDonationStore } from '@/stores/donations'

const store = useDonationStore()
store.ensureLoaded()

const searchQuery = ref('')

const filteredDonations = computed(() => {
  const keyword = searchQuery.value.trim().toLowerCase()
  if (!keyword) return store.list

  return store.list.filter(
    (item) =>
      item.title.toLowerCase().includes(keyword) ||
      item.organizer.toLowerCase().includes(keyword),
  )
})
</script>

<template>
  <AppLayout>
    <div class="space-y-6">
      <PageBanner
        title="Donasi program masjid"
        description="Ikut bantu program dan kegiatan masjid di sekitarmu."
      >
        <div class="flex flex-col gap-3 sm:flex-row sm:items-center sm:justify-between">
          <div
            class="input-icon w-full bg-surface focus-within:border-white focus-within:ring-white/30 sm:max-w-md"
          >
            <AppIcon name="search" :size="18" class="text-text-muted" />

            <input
              v-model="searchQuery"
              type="search"
              placeholder="Cari program donasi atau penyelenggara..."
              class="w-full bg-transparent py-2.5 text-sm text-text outline-none placeholder:text-text-muted"
            />

            <button
              v-if="searchQuery"
              type="button"
              class="rounded-full p-1 text-text-muted transition hover:bg-surface-muted hover:text-text"
              aria-label="Hapus pencarian"
              @click="searchQuery = ''"
            >
              <AppIcon name="close" :size="15" />
            </button>
          </div>

          <p v-if="store.status === 'success'" class="text-sm font-medium text-white/80">
            <span class="font-bold text-white">{{ filteredDonations.length }}</span> program aktif
          </p>
        </div>
      </PageBanner>

      <!-- Daftar program donasi -->
      <section class="space-y-4">
        <AsyncBoundary :status="store.status" :error="store.error" @retry="store.load()">
          <div v-if="filteredDonations.length" class="grid gap-4 sm:grid-cols-2 lg:grid-cols-3">
            <DonationCard
              v-for="donation in filteredDonations"
              :key="donation.id"
              :donation="donation"
            />
          </div>

          <EmptyState
            v-else
            icon="wallet"
            title="Program donasi nggak ketemu"
            description="Coba ganti kata kunci pencariannya ya."
            action-label="Tampilkan semua"
            @action="searchQuery = ''"
          />
        </AsyncBoundary>
      </section>

      <!-- Catatan verifikasi yang lebih rapi -->
      <div
        class="flex items-center gap-3 rounded-xl border border-border bg-surface-muted/50 px-4 py-3 text-xs text-text-secondary sm:text-sm"
      >
        <AppIcon name="shieldCheck" :size="18" class="shrink-0 text-primary" />
        <p>Semua program donasi dikelola langsung oleh takmir atau pengurus masjid terverifikasi.</p>
      </div>
    </div>
  </AppLayout>
</template>
