<script setup lang="ts">
import { ref, onMounted, computed, watch } from 'vue'
import { useRoute, RouterLink } from 'vue-router'
import {
  Gift,
  Plus,
  QrCode,
  X,
  CheckCircle2,
  HeartHandshake,
  Utensils,
  Tag,
  Clock,
} from 'lucide-vue-next'
import TakmirLayout from '@/layouts/TakmirLayout.vue'
import { voucherService, type CreateVoucherCampaignPayload } from '@/services/voucherService'
import { eventService } from '@/services/eventService'
import { useAuthStore } from '@/stores/auth'
import { formatDateTimeIndo } from '@/utils/format'
import { ApiClientError } from '@/services/api'
import type { EventItem, VoucherCampaign } from '@/types'

const route = useRoute()
const authStore = useAuthStore()

const campaigns = ref<VoucherCampaign[]>([])
const events = ref<EventItem[]>([])
const isLoading = ref(true)
const activeMosqueId = computed(() => authStore.activeMosqueId)

// Modal: Terbitkan Kupon Konsumsi Jumat Berkah
const isCreateVoucherModalOpen = ref(false)
const voucherTitle = ref('Jumat Berkah Pekan Ini')
const selectedEventId = ref('')
const voucherSponsorName = ref('')
const voucherQuota = ref<number>(100)
const voucherClaimOpensAt = ref('')
const isSubmittingVoucher = ref(false)
const successMessage = ref('')

function openVoucherModal(eventId?: string) {
  voucherTitle.value = 'Jumat Berkah Pekan Ini'
  voucherSponsorName.value = ''
  voucherQuota.value = 100
  voucherClaimOpensAt.value = ''

  if (eventId) {
    selectedEventId.value = eventId
    const found = events.value.find((e) => e.id === eventId)
    if (found) {
      voucherTitle.value = `Konsumsi: ${found.title}`
      if (found.quota) {
        voucherQuota.value = found.quota
      }
    }
  } else {
    selectedEventId.value = ''
  }
  isCreateVoucherModalOpen.value = true
}

async function loadData() {
  if (!activeMosqueId.value) {
    isLoading.value = false
    return
  }
  try {
    isLoading.value = true

    const [campList, evList] = await Promise.all([
      voucherService.listCampaigns(activeMosqueId.value).catch(() => []),
      eventService.listEvents({ mosque_id: activeMosqueId.value }).catch(() => []),
    ])

    campaigns.value = Array.isArray(campList) ? campList : []
    events.value = Array.isArray(evList) ? evList : []

    const queryEventId = route.query.event_id as string
    if (queryEventId) {
      openVoucherModal(queryEventId)
    }
  } catch (err) {
    console.warn(err)
  } finally {
    isLoading.value = false
  }
}

async function handleCreateVoucherCampaign() {
  if (!activeMosqueId.value) {
    alert('ID masjid tidak tersedia.')
    return
  }
  if (!voucherTitle.value.trim()) {
    alert('Judul Program Jumat Berkah wajib diisi.')
    return
  }
  if (!voucherQuota.value || voucherQuota.value < 1) {
    alert('Jumlah kuota porsi minimal 1.')
    return
  }

  try {
    isSubmittingVoucher.value = true
    const payload: CreateVoucherCampaignPayload = {
      title: voucherTitle.value.trim(),
      event_id: selectedEventId.value ? selectedEventId.value : null,
      quota: voucherQuota.value,
      quota_total: voucherQuota.value,
      sponsor_name: voucherSponsorName.value.trim() || undefined,
      claim_opens_at: voucherClaimOpensAt.value
        ? new Date(voucherClaimOpensAt.value).toISOString()
        : undefined,
      claim_open_at: voucherClaimOpensAt.value
        ? new Date(voucherClaimOpensAt.value).toISOString()
        : undefined,
    }

    await voucherService.createCampaign(activeMosqueId.value, payload)

    isCreateVoucherModalOpen.value = false
    voucherTitle.value = 'Jumat Berkah Pekan Ini'
    selectedEventId.value = ''
    voucherSponsorName.value = ''
    voucherQuota.value = 100
    voucherClaimOpensAt.value = ''
    successMessage.value = 'Program kupon konsumsi Jumat Berkah berhasil diterbitkan!'
    setTimeout(() => {
      successMessage.value = ''
    }, 4000)
    await loadData()
  } catch (err: unknown) {
    if (err instanceof ApiClientError) {
      alert(err.message)
    } else {
      alert('Gagal membuat program kupon Jumat Berkah.')
    }
  } finally {
    isSubmittingVoucher.value = false
  }
}

onMounted(() => {
  loadData()
})

watch(
  () => authStore.activeMosqueId,
  () => {
    loadData()
  }
)
</script>

<template>
  <TakmirLayout>
    <div class="space-y-6">
      <!-- Header Action Bar -->
      <div class="flex flex-col sm:flex-row sm:items-center justify-between gap-4">
        <div>
          <h2 class="text-lg font-bold text-content-primary">Manajemen Kupon Konsumsi Jumat Berkah</h2>
          <p class="text-xs text-content-secondary mt-0.5">
            Daftar program kupon konsumsi Jumat Berkah yang telah diterbitkan untuk jamaah.
          </p>
        </div>

        <button
          type="button"
          @click="() => openVoucherModal()"
          class="px-4 py-2 bg-primary-700 hover:bg-primary-800 text-white font-bold text-xs rounded-xl shadow-sm transition flex items-center gap-1.5 self-start sm:self-auto cursor-pointer"
        >
          <Plus class="w-4 h-4" />
          <span>+ Buat Program Kupon Baru</span>
        </button>
      </div>

      <!-- Success Alert Banner -->
      <div
        v-if="successMessage"
        class="p-4 bg-emerald-50 border border-emerald-200 text-xs text-semantic-success font-semibold rounded-xl flex items-center gap-2"
      >
        <CheckCircle2 class="w-4 h-4" />
        <span>{{ successMessage }}</span>
      </div>

      <!-- Loading State -->
      <div v-if="isLoading" class="space-y-3">
        <div v-for="i in 3" :key="i" class="h-28 bg-slate-100 rounded-xl animate-pulse"></div>
      </div>

      <!-- Empty State: Belum Ada Program Kupon -->
      <div
        v-else-if="campaigns.length === 0"
        class="p-12 bg-surface border border-line rounded-2xl text-center shadow-card space-y-3"
      >
        <Gift class="w-10 h-10 text-content-muted mx-auto" />
        <h3 class="text-sm font-bold text-content-primary">Belum Ada Program Kupon Jumat Berkah</h3>
        <p class="text-xs text-content-secondary max-w-sm mx-auto">
          Terbitkan program kupon makanan / konsumsi Jumat Berkah untuk jamaah secara mandiri atau tautkan ke sesi kajian masjid.
        </p>
        <button
          type="button"
          @click="() => openVoucherModal()"
          class="inline-flex items-center gap-1.5 mt-2 px-4 py-2 bg-primary-700 text-white font-bold text-xs rounded-xl hover:bg-primary-800 transition shadow-sm cursor-pointer"
        >
          <Plus class="w-4 h-4" />
          <span>+ Buat Program Kupon Baru</span>
        </button>
      </div>

      <!-- Daftar Utama: HANYA Voucher Campaigns yang Sudah Diterbitkan -->
      <div v-else class="grid grid-cols-1 md:grid-cols-2 gap-4">
        <div
          v-for="camp in campaigns"
          :key="camp.id"
          class="bg-surface border border-line rounded-2xl p-5 shadow-card flex flex-col justify-between space-y-4"
        >
          <div>
            <!-- Status & Meta Row -->
            <div class="flex items-center justify-between text-xs mb-2">
              <div class="flex items-center gap-1.5 flex-wrap">
                <span
                  v-if="camp.status === 'open'"
                  class="font-bold uppercase tracking-wider text-[10px] px-2 py-0.5 rounded bg-emerald-50 border border-emerald-200 text-emerald-800"
                >
                  Buka Klaim
                </span>
                <span
                  v-else-if="camp.status === 'scheduled'"
                  class="font-bold uppercase tracking-wider text-[10px] px-2 py-0.5 rounded bg-blue-50 border border-blue-200 text-blue-800"
                >
                  Terjadwal
                </span>
                <span
                  v-else
                  class="font-semibold uppercase tracking-wider text-[10px] px-2 py-0.5 rounded bg-slate-100 border border-slate-200 text-slate-600"
                >
                  Ditutup
                </span>

                <span
                  v-if="camp.event"
                  class="font-semibold text-[10px] px-2 py-0.5 rounded bg-purple-50 border border-purple-200 text-purple-800 flex items-center gap-1"
                >
                  <Tag class="w-3 h-3 text-purple-700" />
                  <span>Kajian: {{ camp.event.title }}</span>
                </span>
                <span
                  v-else
                  class="font-semibold text-[10px] px-2 py-0.5 rounded bg-amber-50 border border-amber-200 text-amber-800"
                >
                  Program Mandiri
                </span>
              </div>

              <span class="tabular-nums text-content-muted text-[11px] shrink-0">
                {{ formatDateTimeIndo(camp.claim_opens_at) }}
              </span>
            </div>

            <!-- Program Title -->
            <h3 class="text-base font-bold text-content-primary">
              {{ camp.title || 'Kupon Konsumsi Jumat Berkah' }}
            </h3>

            <!-- Campaign Metrics Details -->
            <div class="mt-4 p-3 bg-emerald-50/60 border border-emerald-200 rounded-xl space-y-2 text-xs">
              <div class="flex items-center justify-between">
                <span class="text-content-secondary flex items-center gap-1.5">
                  <Utensils class="w-3.5 h-3.5 text-emerald-700" />
                  <span>Total Kuota Porsi:</span>
                </span>
                <span class="font-bold text-content-primary tabular-nums">
                  {{ camp.quota_total }} porsi (diklaim: {{ camp.quota_claimed }})
                </span>
              </div>

              <div class="flex items-center justify-between">
                <span class="text-content-secondary flex items-center gap-1.5">
                  <Gift class="w-3.5 h-3.5 text-emerald-700" />
                  <span>Sisa Kuota:</span>
                </span>
                <span class="font-bold text-emerald-800 tabular-nums">
                  {{ Math.max(0, camp.quota_total - camp.quota_claimed) }} porsi
                </span>
              </div>

              <div class="flex items-center justify-between">
                <span class="text-content-secondary flex items-center gap-1.5">
                  <HeartHandshake class="w-3.5 h-3.5 text-emerald-700" />
                  <span>Sponsor / Muhsinin:</span>
                </span>
                <span class="font-semibold text-content-primary">
                  {{ camp.sponsor_name || 'Hamba Allah' }}
                </span>
              </div>
            </div>
          </div>

          <!-- Bottom Action Buttons -->
          <div class="flex items-center justify-between pt-3 border-t border-line gap-2">
            <span class="text-[11px] text-content-muted flex items-center gap-1">
              <Clock class="w-3.5 h-3.5" />
              <span>Buka Klaim: {{ formatDateTimeIndo(camp.claim_opens_at) }}</span>
            </span>

            <RouterLink
              to="/takmir/scanner"
              class="px-3 py-1.5 bg-secondary-50 hover:bg-secondary-100 text-secondary-800 border border-amber-200 text-xs font-bold rounded-lg transition flex items-center gap-1.5"
            >
              <QrCode class="w-3.5 h-3.5" />
              <span>Scanner Lapangan</span>
            </RouterLink>
          </div>
        </div>
      </div>
    </div>

    <!-- Modal: Terbitkan Kupon Konsumsi Jumat Berkah -->
    <div
      v-if="isCreateVoucherModalOpen"
      class="fixed inset-0 z-50 flex items-center justify-center p-4 bg-slate-950/60"
      role="dialog"
      aria-modal="true"
    >
      <div class="bg-surface rounded-2xl border border-line max-w-md w-full p-6 shadow-2xl animate-in fade-in zoom-in-95">
        <div class="flex items-center justify-between pb-3 border-b border-line mb-4">
          <h3 class="text-sm font-bold text-content-primary">Terbitkan Kupon Konsumsi Jumat Berkah</h3>
          <button
            type="button"
            @click="isCreateVoucherModalOpen = false"
            class="p-1 rounded text-content-secondary hover:text-content-primary cursor-pointer"
          >
            <X class="w-5 h-5" />
          </button>
        </div>

        <form @submit.prevent="handleCreateVoucherCampaign" class="space-y-3.5">
          <!-- a) Input teks wajib: Judul Program Jumat Berkah -->
          <div>
            <label class="block text-xs font-semibold text-content-secondary mb-1">
              Judul Program Jumat Berkah <span class="text-rose-500">*</span>
            </label>
            <input
              v-model="voucherTitle"
              type="text"
              required
              placeholder="Contoh: Jumat Berkah Pekan Ini"
              class="w-full p-2.5 text-xs border border-line rounded-lg focus:border-primary-600 focus:outline-none bg-page text-content-primary font-medium"
            />
          </div>

          <!-- b) Dropdown OPSIONAL: Pilih Sesi Kajian dengan opsi pertama 'Tanpa Sesi Kajian (Mandiri)' -->
          <div>
            <label class="block text-xs font-semibold text-content-secondary mb-1">
              Pilih Sesi Kajian (Opsional)
            </label>
            <select
              v-model="selectedEventId"
              class="w-full p-2.5 text-xs border border-line rounded-lg focus:border-primary-600 focus:outline-none bg-page text-content-primary"
            >
              <option value="">Tanpa Sesi Kajian (Mandiri)</option>
              <option v-for="ev in events" :key="ev.id" :value="ev.id">
                {{ ev.title }} ({{ new Date(ev.starts_at).toLocaleDateString('id-ID') }})
              </option>
            </select>
            <p class="text-[11px] text-content-muted mt-1">
              Pilih 'Tanpa Sesi Kajian (Mandiri)' jika kupon konsumsi tidak terikat pada kajian tertentu.
            </p>
          </div>

          <!-- c) Input: Jumlah Kuota Porsi Makanan -->
          <div>
            <label class="block text-xs font-semibold text-content-secondary mb-1">
              Jumlah Kuota Porsi Makanan <span class="text-rose-500">*</span>
            </label>
            <input
              v-model.number="voucherQuota"
              type="number"
              min="1"
              required
              class="w-full p-2.5 text-xs border border-line rounded-lg focus:border-primary-600 focus:outline-none bg-page tabular-nums"
            />
          </div>

          <!-- c) Input: Nama Sponsor / Muhsinin (Opsional) -->
          <div>
            <label class="block text-xs font-semibold text-content-secondary mb-1">
              Nama Sponsor / Muhsinin (Opsional)
            </label>
            <input
              v-model="voucherSponsorName"
              type="text"
              placeholder="Contoh: Hamba Allah atau Keluarga H. Ahmad"
              class="w-full p-2.5 text-xs border border-line rounded-lg focus:border-primary-600 focus:outline-none bg-page"
            />
          </div>

          <!-- c) Input: Waktu Buka Klaim (Opsional) -->
          <div>
            <label class="block text-xs font-semibold text-content-secondary mb-1">
              Waktu Buka Klaim (Opsional)
            </label>
            <input
              v-model="voucherClaimOpensAt"
              type="datetime-local"
              class="w-full p-2.5 text-xs border border-line rounded-lg focus:border-primary-600 focus:outline-none bg-page"
            />
          </div>

          <!-- Action Buttons -->
          <div class="pt-3 flex justify-end gap-2 border-t border-line">
            <button
              type="button"
              @click="isCreateVoucherModalOpen = false"
              class="px-4 py-2 border border-line rounded-xl text-xs font-semibold text-content-secondary hover:bg-slate-50 cursor-pointer"
            >
              Batal
            </button>
            <button
              type="submit"
              :disabled="isSubmittingVoucher"
              class="px-5 py-2 bg-primary-700 hover:bg-primary-800 text-white font-bold text-xs rounded-xl shadow transition disabled:opacity-50 cursor-pointer"
            >
              {{ isSubmittingVoucher ? 'Memproses...' : 'Terbitkan Program Kupon' }}
            </button>
          </div>
        </form>
      </div>
    </div>
  </TakmirLayout>
</template>
