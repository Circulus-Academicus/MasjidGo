<script setup lang="ts">
import { computed, ref } from 'vue'
import { useRoute, useRouter } from 'vue-router'

import AppLayout from '@/components/layout/AppLayout.vue'
import AppIcon from '@/components/ui/AppIcon.vue'
import AsyncBoundary from '@/components/ui/AsyncBoundary.vue'
import EmptyState from '@/components/ui/EmptyState.vue'
import SkeletonDetail from '@/components/ui/SkeletonDetail.vue'
import type { IconName } from '@/components/ui/icons'
import JumatBerkahDetailInfo from '@/components/jamaah/jumat/JumatBerkahDetailInfo.vue'
import KajianDetailDescription from '@/components/jamaah/kajian/detail/KajianDetailDescription.vue'
import KajianDetailHeader from '@/components/jamaah/kajian/detail/KajianDetailHeader.vue'
import KajianDetailHero from '@/components/jamaah/kajian/detail/KajianDetailHero.vue'
import KajianDetailQuota from '@/components/jamaah/kajian/detail/KajianDetailQuota.vue'
import EventRegistrationModal from '@/components/jamaah/tiket/EventRegistrationModal.vue'
import { useEventActions } from '@/composables/useEventActions'
import { useToast } from '@/composables/useToast'
import { useEventStore } from '@/stores/events'
import { useTicketStore } from '@/stores/tickets'
import type { Ticket } from '@/types/jamaah'
import { combineStatus } from '@/utils/loadStatus'

type CtaState = 'open' | 'claimed' | 'empty' | 'ended'

const route = useRoute()
const router = useRouter()
const { show } = useToast()
const { shareLink, openMaps } = useEventActions()
const events = useEventStore()
const ticketStore = useTicketStore()

// Kegiatan dan tiket milikmu dimuat bersama agar tombol daftar/ambil kupon sudah benar.
events.ensureLoaded()
ticketStore.ensureLoaded()

const pageStatus = computed(() => combineStatus(events.status, ticketStore.status))
const pageError = computed(() => events.error || ticketStore.error)

function reload() {
  events.load()
  ticketStore.load()
}

const showClaimModal = ref(false)
const createdTicket = ref<Ticket | null>(null)

const item = computed(() => events.getJumatBerkahById(String(route.params.id)))

const existingTicket = computed(() =>
  item.value ? ticketStore.findFor('Jumat Berkah', item.value.id) : undefined,
)

const remainingCoupons = computed(() =>
  item.value ? Math.max(item.value.quota - item.value.claimed, 0) : 0,
)

const ctaState = computed<CtaState>(() => {
  if (!item.value) return 'ended'
  if (existingTicket.value) return 'claimed'
  if (item.value.status === 'Selesai') return 'ended'
  if (item.value.status === 'Kupon Habis') return 'empty'

  return 'open'
})

const cta: Record<CtaState, { label: string; icon: IconName }> = {
  open: { label: 'Ambil kupon', icon: 'ticket' },
  claimed: { label: 'Lihat tiket saya', icon: 'ticket' },
  empty: { label: 'Kupon habis', icon: 'close' },
  ended: { label: 'Kegiatan telah selesai', icon: 'close' },
}

function handleCta() {
  if (ctaState.value === 'claimed' && existingTicket.value) {
    router.push(`/profil/tiket/${existingTicket.value.id}`)
    return
  }

  if (ctaState.value !== 'open') return

  createdTicket.value = null
  showClaimModal.value = true
}

async function submitClaim(attendee: { name: string; email: string }) {
  if (!item.value) return

  const ticket = await ticketStore.claimJumatBerkah(item.value.id, attendee)

  if (!ticket) {
    show('Kupon belum bisa diambil. Muat ulang halaman lalu coba lagi.', 'warning')
    return
  }

  createdTicket.value = ticket
}

function viewTicket(ticketId: number | string) {
  showClaimModal.value = false
  router.push(`/profil/tiket/${ticketId}`)
}

function handleShare() {
  if (!item.value) return

  shareLink({
    title: `${item.value.title} — MasjidGo`,
    text: `Ambil kupon Jumat Berkah ${item.value.title} di ${item.value.mosque}.`,
  })
}

function handleOpenMaps() {
  if (!item.value) return

  openMaps(`${item.value.mosque}, ${item.value.location}`)
}
</script>

<template>
  <AppLayout>
    <AsyncBoundary :status="pageStatus" :error="pageError" @retry="reload">
      <template #loading>
        <SkeletonDetail />
      </template>

      <template v-if="item">
        <div class="space-y-5">
          <KajianDetailHeader
            eyebrow="Tiket Jumat Berkah"
            title="Detail Jumat Berkah"
            back-to="/tiket?jenis=jumat-berkah"
            share-label="Bagikan Jumat Berkah"
            @share="handleShare"
          />

          <div class="grid gap-5 lg:grid-cols-3 lg:items-start">
            <div class="space-y-5 lg:col-span-2">
              <KajianDetailHero
                :image="item.image"
                category="Jumat Berkah"
                :status="item.status"
                :is-full="item.status !== 'Kupon Tersedia'"
                icon="heart"
              />

              <JumatBerkahDetailInfo
                :title="item.title"
                :summary="item.summary"
                :mosque="item.mosque"
                :mosque-id="item.mosqueId"
                :verified="item.verified"
                :menu="item.menu"
                :date="item.date"
                :time="item.time"
                :location="item.location"
                :city="item.city"
                @open-maps="handleOpenMaps"
              />

              <KajianDetailDescription :description="item.description" heading="Tentang kegiatan" />
            </div>

            <aside class="space-y-4 lg:sticky lg:top-20">
              <KajianDetailQuota
                :registered="item.claimed"
                :quota="item.quota"
                title="Kuota kupon"
                used-label="kupon"
                left-label="kupon"
              />

              <section class="card card-pad">
                <div class="flex items-center justify-between gap-2">
                  <p class="text-sm font-bold text-text">Pengambilan kupon</p>
                  <span class="badge badge-primary">Gratis</span>
                </div>

                <p class="mt-2 text-xs leading-relaxed text-text-secondary">
                  Kupon digital tersimpan di Profil › Tiket saya. Tunjukkan kode QR kepada panitia saat
                  pengambilan.
                </p>

                <button
                  type="button"
                  class="btn btn-primary btn-lg mt-4 w-full"
                  :disabled="ctaState === 'empty' || ctaState === 'ended'"
                  @click="handleCta"
                >
                  <AppIcon :name="cta[ctaState].icon" :size="17" />
                  {{ cta[ctaState].label }}
                </button>

                <p class="mt-2 text-center text-[11px] text-text-muted">
                  Satu kupon untuk satu paket
                </p>
              </section>
            </aside>
          </div>
        </div>

        <EventRegistrationModal
          :open="showClaimModal"
          kind="Jumat Berkah"
          :title="item.title"
          :date="item.date"
          :time="item.time"
          :location="`${item.location}, ${item.city}`"
          :remaining="remainingCoupons"
          :ticket-id="createdTicket?.id"
          @close="showClaimModal = false"
          @submit="submitClaim"
          @view-ticket="viewTicket"
        />
      </template>

      <EmptyState
        v-else
        icon="heart"
        title="Jumat Berkah tidak ditemukan"
        description="Kegiatan yang kamu cari sudah tidak tersedia atau tautannya berubah."
        action-label="Lihat Jumat Berkah"
        action-to="/tiket?jenis=jumat-berkah"
      />
    </AsyncBoundary>
  </AppLayout>
</template>
