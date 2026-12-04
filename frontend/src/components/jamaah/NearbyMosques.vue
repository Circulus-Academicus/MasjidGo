<script setup lang="ts">
import { computed, ref } from 'vue'

import AsyncBoundary from '@/components/ui/AsyncBoundary.vue'
import EmptyState from '@/components/ui/EmptyState.vue'
import SectionHeader from '@/components/ui/SectionHeader.vue'
import SkeletonGrid from '@/components/ui/SkeletonGrid.vue'
import MosqueCard from './MosqueCard.vue'
import { useMosqueStore } from '@/stores/mosques'

const store = useMosqueStore()
store.ensureLoaded()

const radiusOptions = [1, 3, 5, 10]
const selectedRadius = ref(5)

const nearbyMosques = computed(() =>
  store.list
    .filter((mosque) => mosque.distance <= selectedRadius.value)
    .sort((a, b) => a.distance - b.distance)
    .slice(0, 3),
)
</script>

<template>
  <section class="space-y-4">
    <SectionHeader
      title="Masjid terdekat"
      link-to="/jelajahi"
      link-label="Jelajahi semua"
    />

    <!-- [SCROLL SAMPING FILTER] overflow-x-auto untuk geser horizontal + menyembunyikan scrollbar -->
    <div
      class="flex items-center gap-2 overflow-x-auto [scrollbar-width:none] [&::-webkit-scrollbar]:hidden"
    >
      <button
        v-for="radius in radiusOptions"
        :key="radius"
        type="button"
        class="chip shrink-0 whitespace-nowrap"
        :class="selectedRadius === radius && 'chip-active'"
        :aria-pressed="selectedRadius === radius"
        @click="selectedRadius = radius"
      >
        {{ radius }} km
      </button>
    </div>

    <AsyncBoundary :status="store.status" :error="store.error" @retry="store.load()">
      <template #loading>
        <SkeletonGrid />
      </template>

      <!-- [SCROLL SAMPING KARTU MOBILE]
           - Di mobile (< sm): `flex overflow-x-auto snap-x snap-mandatory` bikin kartu digeser ke samping,
             dan `[scrollbar-width:none] [&::-webkit-scrollbar]:hidden` menghilangkan garis bar di bawahnya.
           - Di layar sm ke atas: otomatis kembali menjadi `sm:grid sm:grid-cols-2 lg:grid-cols-3`. -->
      <div
        v-if="nearbyMosques.length"
        class="-mx-4 flex snap-x snap-mandatory gap-3.5 overflow-x-auto px-4 [scrollbar-width:none] [&::-webkit-scrollbar]:hidden sm:mx-0 sm:grid sm:grid-cols-2 sm:gap-4 sm:overflow-visible sm:px-0 lg:grid-cols-3"
      >
        <!-- [LEBAR KARTU SAAT SCROLL] `w-[272px] shrink-0 snap-start` mencegah kartu menyempit & mengunci posisi geser di mobile -->
        <div
          v-for="mosque in nearbyMosques"
          :key="mosque.id"
          class="w-[272px] shrink-0 snap-start sm:w-auto"
        >
          <MosqueCard :mosque="mosque" class="h-full" />
        </div>
      </div>

      <EmptyState
        v-else
        icon="mosque"
        title="Belum ada masjid di radius ini"
        description="Coba perluas radius pencarian untuk melihat masjid lain di sekitarmu."
        action-label="Perluas ke 10 km"
        @action="selectedRadius = 10"
      />
    </AsyncBoundary>
  </section>
</template>