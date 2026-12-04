<script setup lang="ts">
import { computed } from 'vue'

import AsyncBoundary from '@/components/ui/AsyncBoundary.vue'
import EmptyState from '@/components/ui/EmptyState.vue'
import SectionHeader from '@/components/ui/SectionHeader.vue'
import SkeletonGrid from '@/components/ui/SkeletonGrid.vue'

import KajianListCard from './kajian/KajianListCard.vue'
import { useEventStore } from '@/stores/events'

const events = useEventStore()
events.ensureLoaded()

const featuredKajian = computed(() => events.upcomingKajian.slice(0, 3))
</script>

<template>
  <section class="space-y-4">
    <SectionHeader
      title="Kajian terverifikasi"
      description="Ikuti kajian pilihan dari masjid terdekat di sekitarmu."
      link-to="/tiket?jenis=kajian"
      link-label="Lihat semua kajian"
    />

    <AsyncBoundary :status="events.status" :error="events.error" @retry="events.load()">
      <template #loading>
        <SkeletonGrid grid-class="sm:grid-cols-3" />
      </template>

      <!-- [SCROLL SAMPING KARTU MOBILE]
           - Di mobile (< sm): `flex overflow-x-auto snap-x snap-mandatory` bikin kartu digeser ke samping,
             dan `[scrollbar-width:none] [&::-webkit-scrollbar]:hidden` menghilangkan garis bar di bawahnya.
           - Di layar sm ke atas: otomatis kembali menjadi `sm:grid sm:grid-cols-3`. -->
      <div
        v-if="featuredKajian.length"
        class="-mx-4 flex snap-x snap-mandatory gap-3.5 overflow-x-auto px-4 [scrollbar-width:none] [&::-webkit-scrollbar]:hidden sm:mx-0 sm:grid sm:grid-cols-3 sm:gap-4 sm:overflow-visible sm:px-0"
      >
        <!-- [LEBAR KARTU SAAT SCROLL] `w-[272px] shrink-0 snap-start` mencegah kartu menyempit & mengunci posisi geser di mobile -->
        <div
          v-for="kajian in featuredKajian"
          :key="kajian.id"
          class="w-[272px] shrink-0 snap-start sm:w-auto"
        >
          <KajianListCard :kajian="kajian" class="h-full" />
        </div>
      </div>

      <EmptyState
        v-else
        icon="bookOpen"
        title="Belum ada kajian terdekat"
        description="Jadwal kajian baru akan muncul di sini begitu dipublikasikan masjid."
      />
    </AsyncBoundary>
  </section>
</template>