<script setup lang="ts">
import { computed } from 'vue'
import { useRoute } from 'vue-router'

import AppLayout from '@/components/layout/AppLayout.vue'
import AppIcon from '@/components/ui/AppIcon.vue'
import DetailToolbar from '@/components/ui/DetailToolbar.vue'
import AsyncBoundary from '@/components/ui/AsyncBoundary.vue'
import EmptyState from '@/components/ui/EmptyState.vue'
import SkeletonDetail from '@/components/ui/SkeletonDetail.vue'
import TicketHero from '@/components/jamaah/tiket/detail/TicketHero.vue'
import TicketInfoItem from '@/components/jamaah/tiket/detail/TicketInfoItem.vue'
import TicketQrCard from '@/components/jamaah/tiket/detail/TicketQrCard.vue'
import { useToast } from '@/composables/useToast'
import { useAuthStore } from '@/stores/auth'
import { useTicketStore } from '@/stores/tickets'

const route = useRoute()
const { show } = useToast()
const authStore = useAuthStore()
const ticketStore = useTicketStore()

ticketStore.ensureLoaded()

const ticket = computed(() => ticketStore.getById(String(route.params.id)))

const attendeeName = computed(
  () => ticket.value?.attendee?.name || authStore.user?.name || '',
)

async function copyBookingCode() {
  if (!ticket.value) return

  try {
    await navigator.clipboard.writeText(ticket.value.bookingCode)
    show('Kode booking berhasil disalin.', 'success')
  } catch {
    show('Kode booking gagal disalin.', 'warning')
  }
}
</script>

<template>
  <AppLayout>
    <AsyncBoundary :status="ticketStore.status" :error="ticketStore.error" @retry="ticketStore.load()">
      <template #loading>
        <SkeletonDetail />
      </template>

      <template v-if="ticket">
        <div class="space-y-5">
          <DetailToolbar eyebrow="Kegiatan saya" title="Detail tiket" back-to="/profil/tiket" />

          <div class="grid gap-5 lg:grid-cols-3 lg:items-start">
            <!-- Tiket -->
            <section class="card overflow-hidden lg:col-span-2">
              <TicketHero
                :category="ticket.category"
                :status="ticket.status"
                :title="ticket.title"
                subtitle=""
                :date="ticket.date"
                :time="ticket.time"
              />

              <div class="space-y-5 p-5 sm:p-6">
                <div class="flex flex-wrap items-end justify-between gap-3">
                  <div>
                    <p class="text-xs font-medium tracking-wider text-text-muted uppercase">
                      Kode booking
                    </p>
                    <p class="mt-1 font-mono text-lg font-bold tracking-wider text-text">
                      {{ ticket.bookingCode }}
                    </p>
                  </div>

                  <button
                    type="button"
                    class="btn btn-outline btn-sm text-xs font-semibold"
                    @click="copyBookingCode"
                  >
                    <AppIcon name="copy" :size="14" />
                    Salin kode
                  </button>
                </div>

                <!-- Informasi inti tiket (berlaku untuk Kajian maupun Jumat Berkah) -->
                <div class="grid gap-4 border-t border-border pt-5 text-sm sm:grid-cols-2">
                  <TicketInfoItem
                    v-if="attendeeName"
                    icon="user"
                    label="Atas nama"
                    :value="attendeeName"
                  />
                  <TicketInfoItem icon="mosque" label="Masjid" :value="ticket.mosque" />
                  <TicketInfoItem icon="mapPin" label="Lokasi kegiatan" :value="ticket.location" />
                </div>
              </div>
            </section>

            <!-- QR -->
            <aside class="space-y-4">
              <TicketQrCard :ticket="ticket" />
            </aside>
          </div>
        </div>
      </template>

      <EmptyState
        v-else
        icon="ticket"
        title="Tiket tidak ditemukan"
        description="Tiket yang kamu cari tidak tersedia atau tautannya sudah berubah."
        action-label="Kembali ke Tiket Saya"
        action-to="/profil/tiket"
      />
    </AsyncBoundary>
  </AppLayout>
</template>