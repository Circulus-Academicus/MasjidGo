<script setup lang="ts">
import { ref, onMounted } from 'vue'
import { Ticket, Gift, RefreshCw, Calendar, Building2 } from 'lucide-vue-next'
import JamaahLayout from '@/layouts/JamaahLayout.vue'
import DynamicQrCard from '@/components/DynamicQrCard.vue'
import { eventService } from '@/services/eventService'
import { voucherService } from '@/services/voucherService'
import { useAuthStore } from '@/stores/auth'
import { formatDateTimeIndo } from '@/utils/format'
import type { EventRegistration, VoucherClaim, DynamicQRResponse } from '@/types'

const authStore = useAuthStore()
const activeTab = ref<'kajian' | 'jumat'>('kajian')
const isLoading = ref(true)

const tickets = ref<EventRegistration[]>([])
const vouchers = ref<VoucherClaim[]>([])

async function loadData() {
  if (!authStore.isAuthenticated) {
    isLoading.value = false
    return
  }
  try {
    isLoading.value = true
    const [tList, vList] = await Promise.all([
      eventService.getMyTickets().catch(() => []),
      voucherService.getMyVouchers().catch(() => []),
    ])
    tickets.value = Array.isArray(tList) ? tList : []
    vouchers.value = Array.isArray(vList) ? vList : []
  } finally {
    isLoading.value = false
  }
}

onMounted(() => {
  loadData()
})

function getTicketQrFetcher(registrationId: string) {
  return () => eventService.getTicketQR(registrationId)
}

function getVoucherQrFetcher(claimId: string) {
  return () => voucherService.getVoucherQR(claimId)
}
</script>

<template>
  <JamaahLayout>
    <div class="p-4 space-y-4">
      <div>
        <h2 class="text-base font-bold text-content-primary">Dompet Tiket & Kupon</h2>
        <p class="text-xs text-content-secondary mt-0.5">
          Tunjukkan QR dinamis ini kepada petugas panitia di lokasi saat presensi.
        </p>
      </div>

      <!-- Segmented Tab: Tiket Kajian vs Jumat Berkah -->
      <div class="grid grid-cols-2 p-1 bg-slate-200/80 rounded-xl text-xs font-bold border border-line">
        <button
          type="button"
          @click="activeTab = 'kajian'"
          :class="[
            'py-2 rounded-lg transition flex items-center justify-center gap-1.5',
            activeTab === 'kajian' ? 'bg-white text-primary-800 shadow-sm' : 'text-content-secondary hover:text-content-primary',
          ]"
        >
          <Ticket class="w-4 h-4" />
          <span>Tiket Kajian ({{ tickets.length }})</span>
        </button>

        <button
          type="button"
          @click="activeTab = 'jumat'"
          :class="[
            'py-2 rounded-lg transition flex items-center justify-center gap-1.5',
            activeTab === 'jumat' ? 'bg-white text-secondary-800 shadow-sm' : 'text-content-secondary hover:text-content-primary',
          ]"
        >
          <Gift class="w-4 h-4" />
          <span>Jumat Berkah ({{ vouchers.length }})</span>
        </button>
      </div>

      <!-- Loading State -->
      <div v-if="isLoading" class="py-12 flex flex-col items-center justify-center">
        <RefreshCw class="w-8 h-8 text-primary-700 animate-spin mb-2" />
        <p class="text-xs text-content-secondary">Memuat tiket aktif...</p>
      </div>

      <!-- Not Authenticated State -->
      <div v-else-if="!authStore.isAuthenticated" class="p-8 bg-surface border border-line rounded-2xl text-center">
        <Ticket class="w-10 h-10 text-content-muted mx-auto mb-2" />
        <h3 class="text-xs font-bold text-content-primary">Masuk untuk Melihat Tiket Anda</h3>
        <p class="text-xs text-content-secondary mt-1">Daftar atau masuk akun untuk mengakses tiket kajian dan kupon makan siang.</p>
        <RouterLink
          to="/auth?redirect=/tiket"
          class="mt-4 inline-block px-5 py-2 bg-primary-700 text-white font-bold text-xs rounded-xl hover:bg-primary-800 transition"
        >
          Masuk Akun Sekarang
        </RouterLink>
      </div>

      <!-- Tab 1: Tiket Kajian -->
      <div v-else-if="activeTab === 'kajian'" class="space-y-4">
        <div v-if="tickets.length === 0" class="p-8 bg-surface border border-line rounded-2xl text-center">
          <Ticket class="w-10 h-10 text-content-muted mx-auto mb-2" />
          <h3 class="text-xs font-bold text-content-primary">Belum Ada Tiket Kajian</h3>
          <p class="text-xs text-content-secondary mt-1">Anda belum mendaftar kajian apa pun.</p>
          <RouterLink
            to="/masjid"
            class="mt-4 inline-block px-4 py-2 bg-primary-700 text-white font-semibold text-xs rounded-xl hover:bg-primary-800 transition"
          >
            Cari Kajian Terdekat
          </RouterLink>
        </div>

        <div v-else class="space-y-4">
          <DynamicQrCard
            v-for="t in tickets"
            :key="t.id"
            :fetch-qr-fn="getTicketQrFetcher(t.id)"
            :title="t.event?.title || 'Kajian Majelis Ilmu'"
            :subtitle="t.event?.mosque?.name || 'Masjid Resmi'"
            :ticket-number="t.id"
            category="kajian"
            :status-badge="t.status === 'checked_in' ? 'Telah Hadir' : 'Siap Presensi'"
          />
        </div>
      </div>

      <!-- Tab 2: Jumat Berkah -->
      <div v-else class="space-y-4">
        <div v-if="vouchers.length === 0" class="p-8 bg-surface border border-line rounded-2xl text-center">
          <Gift class="w-10 h-10 text-content-muted mx-auto mb-2" />
          <h3 class="text-xs font-bold text-content-primary">Belum Ada Kupon Jumat Berkah</h3>
          <p class="text-xs text-content-secondary mt-1">
            Klaim kupon makan siang gratis dari masjid yang membuka program konsumsi Jumat Berkah.
          </p>
          <RouterLink
            to="/masjid"
            class="mt-4 inline-block px-4 py-2 bg-secondary-600 text-white font-semibold text-xs rounded-xl hover:bg-secondary-700 transition"
          >
            Jelajahi Program Masjid
          </RouterLink>
        </div>

        <div v-else class="space-y-4">
          <DynamicQrCard
            v-for="v in vouchers"
            :key="v.id"
            :fetch-qr-fn="getVoucherQrFetcher(v.id)"
            :title="'Kupon Konsumsi 1 Porsi'"
            :subtitle="v.campaign?.sponsor_name ? `Sponsor: ${v.campaign.sponsor_name}` : 'Program Berkah Jamaah'"
            :ticket-number="v.id"
            category="jumat"
            :status-badge="v.status === 'redeemed' ? 'Telah Diambil' : 'Siap Ditukarkan'"
          />
        </div>
      </div>
    </div>
  </JamaahLayout>
</template>
