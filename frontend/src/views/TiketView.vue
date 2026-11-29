<script setup lang="ts">
import { computed } from 'vue'
import { useRoute, useRouter } from 'vue-router'

import AppLayout from '@/components/layout/AppLayout.vue'
import JumatBerkahExplorer from '@/components/jamaah/tiket/JumatBerkahExplorer.vue'
import KajianExplorer from '@/components/jamaah/tiket/KajianExplorer.vue'
import AsyncBoundary from '@/components/ui/AsyncBoundary.vue'
import PageBanner from '@/components/ui/PageBanner.vue'
import SegmentedTabs from '@/components/ui/SegmentedTabs.vue'
import type { IconName } from '@/components/ui/icons'
import { useEventStore } from '@/stores/events'

type EventTab = 'kajian' | 'jumat'

const route = useRoute()
const router = useRouter()
const events = useEventStore()

events.ensureLoaded()

// Tab disimpan di URL (?jenis=...) supaya bisa dibagikan dan dipakai tautan akses cepat.
const activeTab = computed<EventTab>(() =>
  route.query.jenis === 'jumat-berkah' ? 'jumat' : 'kajian',
)

// Jumlah baru ditampilkan setelah data selesai dimuat.
const tabs = computed<{ value: string; label: string; icon: IconName; count?: number }[]>(() => {
  const isReady = events.status === 'success'

  return [
    {
      value: 'kajian',
      label: 'Kajian',
      icon: 'bookOpen',
      count: isReady ? events.upcomingKajian.length : undefined,
    },
    {
      value: 'jumat',
      label: 'Jumat Berkah',
      icon: 'heart',
      count: isReady ? events.upcomingJumatBerkah.length : undefined,
    },
  ]
})

function selectTab(value: string) {
  const jenis = value === 'jumat' ? 'jumat-berkah' : 'kajian'

  router.replace({ query: { ...route.query, jenis } })
}
</script>

<template>
  <AppLayout>
    <div class="space-y-6">
      <PageBanner
        title="Tiket kegiatan masjid"
        description="Pilih kajian atau Jumat Berkah, lalu ambil tiket gratisnya. Tiketmu tersimpan di Profil."
      >
        <SegmentedTabs
          tone="onDark"
          :model-value="activeTab"
          :options="tabs"
          aria-label="Jenis kegiatan"
          @update:model-value="selectTab"
        />
      </PageBanner>

      <AsyncBoundary :status="events.status" :error="events.error" @retry="events.load()">
        <KajianExplorer v-if="activeTab === 'kajian'" />
        <JumatBerkahExplorer v-else />
      </AsyncBoundary>
    </div>
  </AppLayout>
</template>
