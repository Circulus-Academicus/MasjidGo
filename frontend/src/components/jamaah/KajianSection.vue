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
      description="Ikuti kajian pilihan dari masjid terverifikasi di sekitarmu."
      link-to="/tiket?jenis=kajian"
      link-label="Lihat semua kajian"
    />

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
        title="Belum ada kajian terdekat"
        description="Jadwal kajian baru akan muncul di sini begitu dipublikasikan masjid."
      />
    </AsyncBoundary>
  </section>
</template>
