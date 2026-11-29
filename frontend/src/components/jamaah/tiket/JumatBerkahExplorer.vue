<script setup lang="ts">
import { computed, ref } from 'vue'

import JumatBerkahListCard from '@/components/jamaah/jumat/JumatBerkahListCard.vue'
import KajianFilters from '@/components/jamaah/kajian/KajianFilters.vue'
import KajianInfoBanner from '@/components/jamaah/kajian/KajianInfoBanner.vue'
import KajianSearch from '@/components/jamaah/kajian/KajianSearch.vue'
import EmptyState from '@/components/ui/EmptyState.vue'
import { useEventStore } from '@/stores/events'
import { fridayISO } from '@/utils/date'

const filterOptions = [
  { label: 'Semua', value: 'semua' },
  { label: 'Jumat ini', value: 'jumat-ini' },
  { label: 'Jumat berikutnya', value: 'berikutnya' },
  { label: 'Kupon tersedia', value: 'tersedia' },
]

const events = useEventStore()

const searchQuery = ref('')
const activeFilter = ref('semua')

const filteredItems = computed(() => {
  const keyword = searchQuery.value.trim().toLowerCase()
  const thisFriday = fridayISO(0)

  return events.upcomingJumatBerkah.filter((item) => {
    const matchesKeyword =
      !keyword ||
      item.title.toLowerCase().includes(keyword) ||
      item.mosque.toLowerCase().includes(keyword) ||
      item.menu.toLowerCase().includes(keyword)

    const matchesFilter =
      activeFilter.value === 'semua' ||
      (activeFilter.value === 'jumat-ini' && item.dateISO === thisFriday) ||
      (activeFilter.value === 'berikutnya' && item.dateISO > thisFriday) ||
      (activeFilter.value === 'tersedia' && item.status === 'Kupon Tersedia')

    return matchesKeyword && matchesFilter
  })
})

const hasActiveFilter = computed(
  () => searchQuery.value.trim() !== '' || activeFilter.value !== 'semua',
)

function resetFilters() {
  searchQuery.value = ''
  activeFilter.value = 'semua'
}
</script>

<template>
  <div class="space-y-6">
    <div class="space-y-3">
      <KajianSearch
        v-model="searchQuery"
        :result-count="filteredItems.length"
        placeholder="Cari kegiatan, masjid, atau menu..."
        noun="kegiatan"
      />

      <div class="flex flex-wrap items-center justify-between gap-3">
        <KajianFilters
          v-model="activeFilter"
          :options="filterOptions"
          aria-label="Filter Jumat Berkah"
        />

        <button
          v-if="hasActiveFilter"
          type="button"
          class="text-xs font-semibold text-primary hover:underline"
          @click="resetFilters"
        >
          Reset filter
        </button>
      </div>
    </div>

    <section class="space-y-4">
      <div v-if="filteredItems.length" class="grid gap-4 sm:grid-cols-2 lg:grid-cols-3">
        <JumatBerkahListCard v-for="item in filteredItems" :key="item.id" :item="item" />
      </div>

      <EmptyState
        v-else
        icon="heart"
        title="Jumat Berkah tidak ditemukan"
        description="Belum ada kegiatan Jumat Berkah yang sesuai dengan pencarian atau filter yang kamu pilih."
        action-label="Reset filter"
        @action="resetFilters"
      />
    </section>

    <KajianInfoBanner
      title="Kupon Jumat Berkah gratis"
      description="Ambil kupon lewat aplikasi, lalu tunjukkan kode QR di Profil › Tiket saya saat pengambilan."
    />
  </div>
</template>
