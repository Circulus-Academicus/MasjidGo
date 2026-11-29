<script setup lang="ts">
import AsyncBoundary from '@/components/ui/AsyncBoundary.vue'
import EmptyState from '@/components/ui/EmptyState.vue'
import SectionHeader from '@/components/ui/SectionHeader.vue'
import SkeletonGrid from '@/components/ui/SkeletonGrid.vue'
import DonationCard from './DonationCard.vue'
import { useDonationStore } from '@/stores/donations'

const store = useDonationStore()
store.ensureLoaded()
</script>

<template>
  <section id="donasi" class="scroll-mt-24 space-y-4">
    <SectionHeader
      title="Donasi pilihan"
      description="Salurkan donasi untuk kegiatan dan kebutuhan masjid terverifikasi."
      link-to="/donasi"
      link-label="Lihat semua program"
    />

    <AsyncBoundary :status="store.status" :error="store.error" @retry="store.load()">
      <template #loading>
        <SkeletonGrid grid-class="sm:grid-cols-3" />
      </template>

      <div v-if="store.list.length" class="grid gap-4 sm:grid-cols-3 xl:grid-cols-3">
        <DonationCard v-for="donation in store.list" :key="donation.id" :donation="donation" />
      </div>

      <EmptyState
        v-else
        icon="wallet"
        title="Belum ada program donasi"
        description="Program donasi baru akan muncul di sini begitu dipublikasikan."
      />
    </AsyncBoundary>
  </section>
</template>
