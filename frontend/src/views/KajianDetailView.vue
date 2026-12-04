<script setup lang="ts">
import { computed, ref } from 'vue'
import { useRoute, useRouter } from 'vue-router'

import AppLayout from '@/components/layout/AppLayout.vue'
import AppIcon from '@/components/ui/AppIcon.vue'
import AsyncBoundary from '@/components/ui/AsyncBoundary.vue'
import EmptyState from '@/components/ui/EmptyState.vue'
import SkeletonDetail from '@/components/ui/SkeletonDetail.vue'
import type { IconName } from '@/components/ui/icons'
import KajianDetailDescription from '@/components/jamaah/kajian/detail/KajianDetailDescription.vue'
import KajianDetailHeader from '@/components/jamaah/kajian/detail/KajianDetailHeader.vue'
import KajianDetailHero from '@/components/jamaah/kajian/detail/KajianDetailHero.vue'
import KajianDetailInfo from '@/components/jamaah/kajian/detail/KajianDetailInfo.vue'
import KajianDetailQuota from '@/components/jamaah/kajian/detail/KajianDetailQuota.vue'
import EventRegistrationModal from '@/components/jamaah/tiket/EventRegistrationModal.vue'
import { useEventActions } from '@/composables/useEventActions'
import { useToast } from '@/composables/useToast'
import { useEventStore } from '@/stores/events'
import { useTicketStore } from '@/stores/tickets'
import type { EntityId, Ticket } from '@/types/jamaah'
import { combineStatus } from '@/utils/loadStatus'

type CtaState = 'open' | 'registered' | 'full' | 'ended'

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

const showRegistrationModal = ref(false)
const createdTicket = ref<Ticket | null>(null)

const kajian = computed(() => events.getKajianById(String(route.params.id)))

const existingTicket = computed(() =>
  kajian.value ? ticketStore.findFor('Kajian', kajian.value.id) : undefined,
)

const remainingSeats = computed(() =>
  kajian.value ? Math.max(kajian.value.quota - kajian.value.registered, 0) : 0,
)

const ctaState = computed<CtaState>(() => {
  if (!kajian.value) return 'ended'
  if (existingTicket.value) return 'registered'
  if (kajian.value.status === 'Selesai') return 'ended'
  if (kajian.value.status === 'Kuota Penuh') return 'full'

  return 'open'
})

const cta: Record<CtaState, { label: string; icon: IconName }> = {
  open: { label: 'Daftar sekarang', icon: 'checkCircle' },
  registered: { label: 'Lihat tiket saya', icon: 'ticket' },
  full: { label: 'Kuota penuh', icon: 'close' },
  ended: { label: 'Kajian telah selesai', icon: 'close' },
}

function handleCta() {
  if (ctaState.value === 'registered' && existingTicket.value) {
    router.push(`/profil/tiket/${existingTicket.value.id}`)
    return
  }

  if (ctaState.value !== 'open') return

  createdTicket.value = null
  showRegistrationModal.value = true
}

async function submitRegistration() {
  if (!kajian.value) return

  const result = await ticketStore.registerKajian(kajian.value.id)

  if (!result.ok) {
    show(result.message, 'warning')
    return
  }

  createdTicket.value = result.data
}

function viewTicket(ticketId: EntityId) {
  showRegistrationModal.value = false
  router.push(`/profil/tiket/${ticketId}`)
}

function handleShare() {
  if (!kajian.value) return

  shareLink({
    title: `${kajian.value.title} — MasjidGo`,
    text: `Ikuti kajian ${kajian.value.title} di ${kajian.value.mosque}.`,
  })
}

function handleOpenMaps() {
  if (!kajian.value) return

  openMaps(`${kajian.value.mosque}, ${kajian.value.location}`)
}
</script>

<template>
  <AppLayout>
    <AsyncBoundary :status="pageStatus" :error="pageError" @retry="reload">
      <template #loading>
        <SkeletonDetail />
      </template>

      <template v-if="kajian">
        <div class="space-y-4 lg:space-y-5">
          <KajianDetailHeader @share="handleShare" />

          <div class="grid min-w-0 gap-4 lg:grid-cols-3 lg:items-start lg:gap-5">
            <!-- Kolom Utama -->
            <div class="min-w-0 space-y-4 lg:col-span-2 lg:space-y-5">
              <KajianDetailHero
                :image="kajian.image"
                :category="kajian.category"
                :status="kajian.status"
                :is-full="kajian.status !== 'Pendaftaran Dibuka'"
              />

              <KajianDetailInfo
                :title="kajian.title"
                :summary="kajian.summary"
                :speaker="kajian.speaker"
                :speaker-role="kajian.speakerRole"
                :mosque="kajian.mosque"
                :mosque-id="kajian.mosqueId"
                :verified="kajian.verified"
                :date="kajian.date"
                :time="kajian.time"
                :location="kajian.location"
                :city="kajian.city"
                :is-online="kajian.isOnline"
                @open-maps="handleOpenMaps"
              />

              <KajianDetailDescription :description="kajian.description" />
            </div>

            <!-- Sidebar Kuota & Pendaftaran -->
            <aside class="min-w-0 space-y-4 lg:sticky lg:top-20">
              <KajianDetailQuota :registered="kajian.registered" :quota="kajian.quota" />

              <!-- Kartu Pendaftaran: Ringkas di mobile, lengkap di desktop -->
              <section class="card p-4 sm:p-5">
                <div class="flex items-center justify-between gap-2">
                  <div class="min-w-0">
                    <p class="text-sm font-bold text-text">Pendaftaran</p>
                    <p class="text-xs text-text-muted lg:hidden">Gratis • E-tiket otomatis</p>
                  </div>
                  <span class="badge badge-primary shrink-0">Gratis</span>
                </div>

                <!-- Deskripsi panjang hanya tampil di desktop -->
                <p class="mt-2 hidden text-xs leading-relaxed text-text-secondary lg:block">
                  Tiket digital otomatis tersimpan di Profil › Tiket saya setelah pendaftaran.
                </p>

                <button
                  type="button"
                  class="btn btn-primary btn-md mt-3.5 w-full lg:btn-lg lg:mt-4"
                  :disabled="ctaState === 'full' || ctaState === 'ended'"
                  @click="handleCta"
                >
                  <AppIcon :name="cta[ctaState].icon" :size="17" />
                  {{ cta[ctaState].label }}
                </button>

                <p class="mt-2 hidden text-center text-[11px] text-text-muted lg:block">
                  Tidak dipungut biaya pendaftaran
                </p>
              </section>
            </aside>
          </div>
        </div>

        <EventRegistrationModal
          :open="showRegistrationModal"
          kind="Kajian"
          :title="kajian.title"
          :date="kajian.date"
          :time="kajian.time"
          :location="`${kajian.location}, ${kajian.city}`"
          :remaining="remainingSeats"
          :ticket-id="createdTicket ? String(createdTicket.id) : undefined"
          @close="showRegistrationModal = false"
          @submit="submitRegistration"
          @view-ticket="viewTicket"
        />
      </template>

      <EmptyState
        v-else
        icon="bookOpen"
        title="Kajian tidak ditemukan"
        description="Jadwal kajian yang kamu cari sudah tidak tersedia atau tautannya berubah."
        action-label="Lihat tiket kajian"
        action-to="/tiket?jenis=kajian"
      />
    </AsyncBoundary>
  </AppLayout>
</template>