<script setup lang="ts">
import { computed, ref } from 'vue'

import AppLayout from '@/components/layout/AppLayout.vue'
import AppIcon from '@/components/ui/AppIcon.vue'
import AsyncBoundary from '@/components/ui/AsyncBoundary.vue'
import EmptyState from '@/components/ui/EmptyState.vue'
import PageBanner from '@/components/ui/PageBanner.vue'
import MosqueCard from '@/components/jamaah/MosqueCard.vue'
import { useMosqueStore } from '@/stores/mosques'

const store = useMosqueStore()
store.ensureLoaded()

const searchQuery = ref('')
const selectedRadius = ref(5)

const radiusOptions = [1, 3, 5, 10, 20]

const isFiltered = computed(() => Boolean(searchQuery.value.trim()) || selectedRadius.value !== 5)

const filteredMosques = computed(() => {
  const keyword = searchQuery.value.trim().toLowerCase()

  return store.list
    .filter((mosque) => {
      const matchesKeyword =
        !keyword ||
        mosque.name.toLowerCase().includes(keyword) ||
        mosque.address.toLowerCase().includes(keyword)

      return matchesKeyword && mosque.distance <= selectedRadius.value
    })
    .sort((a, b) => a.distance - b.distance)
})

function resetFilters() {
  searchQuery.value = ''
  selectedRadius.value = 5
}
</script>

<template>
  <AppLayout>
    <div class="space-y-6">
      <PageBanner
        title="Cari masjid di sekitarmu"
        description="Cek info lokasi, kajian, dan fasilitas masjid terdekat sebelum berangkat."
      >
        <div class="flex flex-col gap-3 sm:flex-row sm:items-center sm:justify-between">
          <div
            class="input-icon w-full bg-surface focus-within:border-white focus-within:ring-white/30 sm:max-w-md"
          >
            <AppIcon name="search" :size="18" class="text-text-muted" />

            <input
              id="cari-masjid"
              v-model="searchQuery"
              type="search"
              placeholder="Ketik nama masjid atau jalan..."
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

          <div class="flex flex-wrap items-center gap-1.5">
            <span class="mr-1 text-xs font-medium text-white/80">Radius:</span>
            <button
              v-for="radius in radiusOptions"
              :key="radius"
              type="button"
              class="chip"
              :class="
                selectedRadius === radius
                  ? 'border-white bg-white text-primary-dark hover:text-primary-dark'
                  : 'border-white/30 bg-white/10 text-white hover:border-white/60 hover:bg-white/20 hover:text-white'
              "
              :aria-pressed="selectedRadius === radius"
              @click="selectedRadius = radius"
            >
              {{ radius }} km
            </button>
          </div>
        </div>
      </PageBanner>

      <!-- Daftar masjid -->
      <section>
        <AsyncBoundary :status="store.status" :error="store.error" @retry="store.load()">
          <div class="space-y-4">
            <div class="flex items-center justify-between gap-2">
              <p class="text-sm font-medium text-text-muted">
                Ketemu <span class="font-bold text-text">{{ filteredMosques.length }}</span> masjid
                dalam radius <span class="font-semibold text-text">{{ selectedRadius }} km</span>
              </p>

              <button
                v-if="isFiltered"
                type="button"
                class="text-xs font-semibold text-primary hover:underline"
                @click="resetFilters"
              >
                Reset filter
              </button>
            </div>

            <div v-if="filteredMosques.length" class="grid gap-4 sm:grid-cols-2 lg:grid-cols-3">
              <MosqueCard v-for="mosque in filteredMosques" :key="mosque.id" :mosque="mosque" />
            </div>

            <EmptyState
              v-else
              icon="mosque"
              title="Belum ada yang cocok"
              description="Coba ganti kata kuncinya atau geser radius jaraknya ke yang lebih jauh."
              action-label="Balik ke awal"
              @action="resetFilters"
            />
          </div>
        </AsyncBoundary>
      </section>
    </div>
  </AppLayout>
</template>
