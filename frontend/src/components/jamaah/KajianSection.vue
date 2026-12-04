<script setup lang="ts">
import { computed, ref } from 'vue'

import AsyncBoundary from '@/components/ui/AsyncBoundary.vue'
import EmptyState from '@/components/ui/EmptyState.vue'
import SectionHeader from '@/components/ui/SectionHeader.vue'
import SkeletonGrid from '@/components/ui/SkeletonGrid.vue'

import KajianListCard from './kajian/KajianListCard.vue'
import { useEventStore } from '@/stores/events'

const events = useEventStore()
events.ensureLoaded()

const radiusOptions: Array<number | null> = [null, 1, 3, 5, 10, 20]
const selectedRadius = ref<number | null>(null)

const featuredKajian = computed(() =>
  events.upcomingKajian
    .filter(
      (kajian) =>
        selectedRadius.value === null ||
        (typeof kajian.distance === 'number' && kajian.distance <= selectedRadius.value),
    )
    .slice(0, 3),
)
</script>

<template>
  <section class="space-y-4">
    <SectionHeader
      title="Kajian terverifikasi"
      description="Ikuti kajian pilihan dari masjid terdekat di sekitarmu."
      link-to="/tiket?jenis=kajian"
      link-label="Lihat semua kajian"
    />

    <div class="flex flex-wrap items-center gap-2" role="group" aria-label="Filter radius kajian">
      <button
        v-for="radius in radiusOptions"
        :key="radius ?? 'semua'"
        type="button"
        class="chip"
        :class="selectedRadius === radius && 'chip-active'"
        :aria-pressed="selectedRadius === radius"
        @click="selectedRadius = radius"
      >
        {{ radius === null ? 'Semua' : `${radius} km` }}
      </button>
    </div>

    <AsyncBoundary :status="events.status" :error="events.error" @retry="events.load()">
      <template #loading>
        <SkeletonGrid grid-class="sm:grid-cols-3" />
      </template>

      <div v-if="featuredKajian.length" class="grid gap-4 sm:grid-cols-3 xl:grid-cols-3">
        <KajianListCard v-for="kajian in featuredKajian" :key="kajian.id" :kajian="kajian" />
      </div>

      <EmptyState
        v-else
        icon="bookOpen"
        :title="selectedRadius === null ? 'Belum ada kajian terdekat' : `Belum ada kajian dalam ${selectedRadius} km`"
        :description="
          selectedRadius === null
            ? 'Jadwal kajian baru akan muncul di sini begitu dipublikasikan masjid.'
            : 'Coba perluas radius pencarian untuk melihat kajian dari masjid lainnya.'
        "
        :action-label="selectedRadius === null ? undefined : 'Tampilkan semua'"
        @action="selectedRadius = null"
      />
    </AsyncBoundary>
  </section>
</template>
