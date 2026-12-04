<script setup lang="ts">
import { computed, ref } from 'vue'

import KajianEmptyState from '@/components/jamaah/kajian/KajianEmptyState.vue'
import KajianFilters from '@/components/jamaah/kajian/KajianFilters.vue'
import KajianInfoBanner from '@/components/jamaah/kajian/KajianInfoBanner.vue'
import KajianListCard from '@/components/jamaah/kajian/KajianListCard.vue'
import KajianSearch from '@/components/jamaah/kajian/KajianSearch.vue'
import { useEventStore } from '@/stores/events'

const events = useEventStore()

const radiusOptions: Array<number | null> = [null, 1, 3, 5, 10, 20]
const searchQuery = ref('')
const activeFilter = ref('semua')
const selectedRadius = ref<number | null>(null)

const filteredKajian = computed(() => {
  const keyword = searchQuery.value.trim().toLowerCase()

  return events.upcomingKajian.filter((kajian) => {
    const matchesKeyword =
      !keyword ||
      kajian.title.toLowerCase().includes(keyword) ||
      kajian.speaker.toLowerCase().includes(keyword) ||
      kajian.mosque.toLowerCase().includes(keyword)

    const matchesFilter =
      activeFilter.value === 'semua' ||
      (activeFilter.value === 'hari-ini' && kajian.dayGroup === 'hari-ini') ||
      (activeFilter.value === 'minggu-ini' &&
        (kajian.dayGroup === 'hari-ini' || kajian.dayGroup === 'minggu-ini')) ||
      (activeFilter.value === 'terdekat' && kajian.dayGroup === 'terdekat') ||
      (activeFilter.value === 'online' && kajian.isOnline)

    const matchesRadius =
      selectedRadius.value === null ||
      (typeof kajian.distance === 'number' && kajian.distance <= selectedRadius.value)

    return matchesKeyword && matchesFilter && matchesRadius
  })
})

const hasActiveFilter = computed(
  () =>
    searchQuery.value.trim() !== '' ||
    activeFilter.value !== 'semua' ||
    selectedRadius.value !== null,
)

function resetFilters() {
  searchQuery.value = ''
  activeFilter.value = 'semua'
  selectedRadius.value = null
}
</script>

<template>
  <div class="space-y-6">
    <div class="space-y-3">
      <KajianSearch v-model="searchQuery" :result-count="filteredKajian.length" />

      <div class="flex flex-wrap items-center justify-between gap-3">
        <KajianFilters v-model="activeFilter" />

        <button
          v-if="hasActiveFilter"
          type="button"
          class="text-xs font-semibold text-primary hover:underline"
          @click="resetFilters"
        >
          Reset filter
        </button>
      </div>

      <div class="flex flex-wrap items-center gap-2" role="group" aria-label="Filter radius jarak kajian">
        <span class="text-xs font-medium text-text-muted">Radius:</span>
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
    </div>

    <section class="space-y-4">
      <div v-if="filteredKajian.length" class="grid gap-4 sm:grid-cols-2 lg:grid-cols-3">
        <KajianListCard v-for="kajian in filteredKajian" :key="kajian.id" :kajian="kajian" />
      </div>

      <KajianEmptyState v-else @reset="resetFilters" />
    </section>

    <KajianInfoBanner />
  </div>
</template>
