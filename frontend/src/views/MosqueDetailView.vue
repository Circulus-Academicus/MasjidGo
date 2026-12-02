<script setup lang="ts">
import { computed, ref } from 'vue'
import { useRoute } from 'vue-router'

import AppLayout from '@/components/layout/AppLayout.vue'
import AsyncBoundary from '@/components/ui/AsyncBoundary.vue'
import EmptyState from '@/components/ui/EmptyState.vue'
import SkeletonDetail from '@/components/ui/SkeletonDetail.vue'
import SkeletonGrid from '@/components/ui/SkeletonGrid.vue'
import GuestFeaturePrompt from '@/components/jamaah/GuestFeaturePrompt.vue'
import MosqueAbout from '@/components/jamaah/MosqueAbout.vue'
import MosqueDetailHeader from '@/components/jamaah/MosqueDetailHeader.vue'
import MosqueHero from '@/components/jamaah/MosqueHero.vue'
import MosqueLocation from '@/components/jamaah/MosqueLocation.vue'
import MosquePrograms from '@/components/jamaah/MosquePrograms.vue'
import { useToast } from '@/composables/useToast'
import { useAuthStore } from '@/stores/auth'
import { useDonationStore } from '@/stores/donations'
import { useEventStore } from '@/stores/events'
import { useMosqueStore } from '@/stores/mosques'
import { combineStatus } from '@/utils/loadStatus'

const route = useRoute()
const { show } = useToast()
const events = useEventStore()
const auth = useAuthStore()
const mosqueStore = useMosqueStore()
const donationStore = useDonationStore()

mosqueStore.ensureLoaded()

// Kajian, Jumat Berkah, dan donasi hanya dimuat (dan ditampilkan) untuk yang sudah masuk.
if (auth.isLoggedIn) {
  events.ensureLoaded()
  donationStore.ensureLoaded()
}

const programsStatus = computed(() => combineStatus(events.status, donationStore.status))
const programsError = computed(() => events.error || donationStore.error)

function reloadPrograms() {
  events.load()
  donationStore.load()
}

const activeTab = ref<'kajian' | 'jumat' | 'donasi'>('kajian')
const isBookmarked = ref(false)
const isExpanded = ref(false)

const mosque = computed(() => mosqueStore.getById(String(route.params.id)))

const mosqueKajian = computed(() =>
  mosque.value
    ? events.upcomingKajian.filter(
        (kajian) => String(kajian.mosqueId) === String(mosque.value?.id),
      )
    : [],
)

const mosqueJumatBerkah = computed(() =>
  mosque.value
    ? events.upcomingJumatBerkah.filter(
        (item) => String(item.mosqueId) === String(mosque.value?.id),
      )
    : [],
)

const mosqueDonations = computed(() => {
  if (!mosque.value) return []

  return donationStore.list.filter(
    (donation) => String(donation.mosqueId) === String(mosque.value?.id),
  )
})

async function shareMosque() {
  if (!mosque.value) return

  const shareData = {
    title: `${mosque.value.name} — MasjidGo`,
    text: `Cek info & jadwal kegiatan ${mosque.value.name} di MasjidGo.`,
    url: window.location.href,
  }

  try {
    if (navigator.share) {
      await navigator.share(shareData)
      return
    }

    await navigator.clipboard.writeText(shareData.url)
    show('Link masjid sudah disalin.', 'success')
  } catch {
    show('Gagal menyalin link, coba lagi ya.', 'warning')
  }
}

function openMaps() {
  if (!mosque.value) return

  const query = encodeURIComponent(`${mosque.value.name}, ${mosque.value.city}`)

  window.open(
    `https://www.google.com/maps/search/?api=1&query=${query}`,
    '_blank',
    'noopener,noreferrer',
  )
}

function toggleBookmark() {
  isBookmarked.value = !isBookmarked.value
  show(
    isBookmarked.value ? 'Disimpan ke daftar favorit.' : 'Dihapus dari favorit.',
    'info',
  )
}
</script>

<template>
  <AppLayout>
    <AsyncBoundary :status="mosqueStore.status" :error="mosqueStore.error" @retry="mosqueStore.load()">
      <template #loading>
        <SkeletonDetail />
      </template>

      <div v-if="mosque" class="space-y-6">
        <MosqueDetailHeader
          :is-bookmarked="isBookmarked"
          @toggle-bookmark="toggleBookmark"
          @share="shareMosque"
        />

        <!-- Gambar hero & info lokasi sebelahan di desktop, lalu di bawahnya lanjut about & programs -->
        <div class="grid items-start gap-6 lg:grid-cols-3">
          <div class="space-y-6 lg:col-span-2">
            <MosqueHero :mosque="mosque" @open-maps="openMaps" />

            <MosqueAbout
              :description="mosque.description"
              :full-description="mosque.fullDescription"
              :facilities="mosque.facilities"
              :is-expanded="isExpanded"
              @toggle="isExpanded = !isExpanded"
            />

            <AsyncBoundary
              v-if="auth.isLoggedIn"
              :status="programsStatus"
              :error="programsError"
              @retry="reloadPrograms"
            >
              <template #loading>
                <SkeletonGrid :count="2" grid-class="sm:grid-cols-2" />
              </template>

              <MosquePrograms
                v-model:active-tab="activeTab"
                :kajian-list="mosqueKajian"
                :jumat-list="mosqueJumatBerkah"
                :donation-list="mosqueDonations"
              />
            </AsyncBoundary>

            <GuestFeaturePrompt
              v-else
              title="Masuk untuk melihat program masjid"
              description="Kajian, Jumat Berkah, dan donasi masjid ini bisa diikuti setelah kamu masuk ke akun."
              :redirect-to="route.fullPath"
            />
          </div>

          <aside class="lg:sticky lg:top-24">
            <MosqueLocation
              :name="mosque.name"
              :address="mosque.address"
              :city="mosque.city"
              @open-maps="openMaps"
            />
          </aside>
        </div>
      </div>

      <EmptyState
        v-else
        icon="mosque"
        title="Masjidnya nggak ketemu"
        description="Halaman masjid ini mungkin sudah dihapus atau link-nya keliru."
        action-label="Lihat masjid lain"
        action-to="/jelajahi"
      />
    </AsyncBoundary>
  </AppLayout>
</template>
