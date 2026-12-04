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

      <!-- [SCROLL SAMPING KARTU MOBILE]
           - Di mobile (< sm): `flex overflow-x-auto snap-x snap-mandatory` bikin kartu digeser ke samping,
             dan `[scrollbar-width:none] [&::-webkit-scrollbar]:hidden` menghilangkan garis bar di bawahnya.
           - Di layar sm ke atas: otomatis kembali menjadi `sm:grid sm:grid-cols-3`. -->
      <div
        v-if="store.list.length"
        class="-mx-4 flex snap-x snap-mandatory gap-3.5 overflow-x-auto px-4 [scrollbar-width:none] [&::-webkit-scrollbar]:hidden sm:mx-0 sm:grid sm:grid-cols-3 sm:gap-4 sm:overflow-visible sm:px-0"
      >
        <!-- [LEBAR KARTU SAAT SCROLL] `w-[272px] shrink-0 snap-start` mencegah kartu menyempit & mengunci posisi geser di mobile -->
        <div
          v-for="donation in store.list"
          :key="donation.id"
          class="w-[272px] shrink-0 snap-start sm:w-auto"
        >
          <DonationCard :donation="donation" class="h-full" />
        </div>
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