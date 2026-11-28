<script setup lang="ts">
import { ref, onMounted, computed, watch } from 'vue'
import { RouterLink } from 'vue-router'
import {
  HeartHandshake,
  Plus,
  BookOpen,
  ExternalLink,
  Copy,
  Check,
  CheckCircle2,
  AlertCircle,
  X,
  TrendingUp,
  Target,
  ShieldAlert,
} from 'lucide-vue-next'
import TakmirLayout from '@/layouts/TakmirLayout.vue'
import { donationService } from '@/services/donationService'
import { useAuthStore } from '@/stores/auth'
import { formatRupiah } from '@/utils/format'
import { ApiClientError } from '@/services/api'
import type { DonationCampaign } from '@/types'

const authStore = useAuthStore()

const campaigns = ref<DonationCampaign[]>([])
const isLoading = ref(true)
const activeMosqueId = computed(() => authStore.activeMosqueId)
const isMosqueVerified = computed(() => authStore.currentMosque?.status === 'verified')

// Modal: Buat Program Donasi
const isCreateModalOpen = ref(false)
const campaignTitle = ref('')
const campaignTargetAmount = ref<number>(5000000)
const isSubmitting = ref(false)
const copiedId = ref<string | null>(null)
const successMessage = ref('')
const errorMessage = ref('')

const totalCollected = computed(() => {
  return campaigns.value.reduce((acc, c) => acc + (c.collected_amount || 0), 0)
})

const totalTarget = computed(() => {
  return campaigns.value.reduce((acc, c) => acc + (c.target_amount || 0), 0)
})

async function loadCampaigns() {
  if (!activeMosqueId.value) {
    isLoading.value = false
    return
  }
  try {
    isLoading.value = true
    const list = await donationService.listMosqueCampaigns(activeMosqueId.value)
    campaigns.value = Array.isArray(list) ? list : []
  } catch (err) {
    console.warn(err)
    campaigns.value = []
  } finally {
    isLoading.value = false
  }
}

async function handleCreateCampaign() {
  if (!activeMosqueId.value || !campaignTitle.value.trim() || !campaignTargetAmount.value) {
    errorMessage.value = 'Harap lengkapi judul program dan target donasi.'
    return
  }
  if (campaignTargetAmount.value < 1000) {
    errorMessage.value = 'Target donasi minimal Rp 1.000.'
    return
  }

  try {
    isSubmitting.value = true
    errorMessage.value = ''
    await donationService.createCampaign(activeMosqueId.value, {
      title: campaignTitle.value.trim(),
      target_amount: campaignTargetAmount.value,
    })
    isCreateModalOpen.value = false
    campaignTitle.value = ''
    campaignTargetAmount.value = 5000000
    successMessage.value = 'Program donasi digital berhasil diterbitkan!'
    setTimeout(() => {
      successMessage.value = ''
    }, 4000)
    await loadCampaigns()
  } catch (err: unknown) {
    if (err instanceof ApiClientError) {
      if (err.code === 'MOSQUE_NOT_VERIFIED') {
        errorMessage.value = 'Pembuatan donasi digital memerlukan status masjid yang telah Terverifikasi KYC.'
      } else {
        errorMessage.value = err.message
      }
    } else {
      errorMessage.value = 'Gagal membuat program donasi.'
    }
  } finally {
    isSubmitting.value = false
  }
}

function copyDonationLink(campId: string) {
  const url = `${window.location.origin}/donasi?campaign=${campId}&mosque=${activeMosqueId.value}`
  navigator.clipboard.writeText(url)
  copiedId.value = campId
  setTimeout(() => {
    copiedId.value = null
  }, 2000)
}

onMounted(() => {
  loadCampaigns()
})

watch(
  () => authStore.activeMosqueId,
  () => {
    loadCampaigns()
  }
)
</script>

<template>
  <TakmirLayout>
    <div class="space-y-6">
      <!-- Header Action Bar -->
      <div class="flex flex-col sm:flex-row sm:items-center justify-between gap-4">
        <div>
          <h2 class="text-lg font-bold text-content-primary">Manajemen Program Donasi Masjid</h2>
          <p class="text-xs text-content-secondary mt-0.5">
            Publikasikan program penggalangan dana digital yang terhubung langsung ke QRIS resmi masjid.
          </p>
        </div>

        <button
          type="button"
          @click="isCreateModalOpen = true"
          class="px-4 py-2 bg-primary-700 hover:bg-primary-800 text-white font-bold text-xs rounded-xl shadow-sm transition flex items-center gap-1.5 self-start sm:self-auto"
        >
          <Plus class="w-4 h-4" />
          <span>Buat Program Donasi Baru</span>
        </button>
      </div>

      <!-- Notice if KYC Pending -->
      <div
        v-if="!isMosqueVerified"
        class="p-4 bg-amber-50 border border-amber-200 rounded-xl text-xs text-secondary-900 flex items-start gap-3"
      >
        <ShieldAlert class="w-5 h-5 text-secondary-600 shrink-0 mt-0.5" />
        <div>
          <p class="font-bold">Status Legalitas Masjid: Menunggu Verifikasi KYC</p>
          <p class="text-[11px] text-secondary-800 mt-0.5">
            Sesuai regulasi perbankan dan standar operasional MasjidGo, penerbitan program donasi via QRIS aktif setelah SK Takmir disetujui Admin Pusat.
          </p>
        </div>
      </div>

      <!-- Success Alert Banner -->
      <div
        v-if="successMessage"
        class="p-4 bg-emerald-50 border border-emerald-200 text-xs text-semantic-success font-semibold rounded-xl flex items-center gap-2"
      >
        <CheckCircle2 class="w-4 h-4" />
        <span>{{ successMessage }}</span>
      </div>

      <!-- Summary KPI Grid -->
      <div class="grid grid-cols-1 sm:grid-cols-3 gap-4">
        <div class="bg-surface border border-line rounded-xl p-4 shadow-card">
          <div class="flex items-center gap-2 text-content-secondary text-xs mb-1">
            <HeartHandshake class="w-4 h-4 text-primary-700" />
            <span class="font-semibold uppercase tracking-wider text-[11px]">Program Donasi</span>
          </div>
          <p class="text-2xl font-black text-content-primary tabular-nums mt-1">
            {{ campaigns.length }}
          </p>
          <p class="text-[10px] text-content-muted mt-0.5">Total kampanye aktif</p>
        </div>

        <div class="bg-surface border border-line rounded-xl p-4 shadow-card">
          <div class="flex items-center gap-2 text-content-secondary text-xs mb-1">
            <TrendingUp class="w-4 h-4 text-semantic-success" />
            <span class="font-semibold uppercase tracking-wider text-[11px]">Dana Terkumpul</span>
          </div>
          <p class="text-2xl font-black text-primary-700 tabular-nums mt-1">
            {{ formatRupiah(totalCollected) }}
          </p>
          <p class="text-[10px] text-content-muted mt-0.5">100% masuk ke QRIS resmi</p>
        </div>

        <div class="bg-surface border border-line rounded-xl p-4 shadow-card">
          <div class="flex items-center gap-2 text-content-secondary text-xs mb-1">
            <Target class="w-4 h-4 text-blue-600" />
            <span class="font-semibold uppercase tracking-wider text-[11px]">Akumulasi Target</span>
          </div>
          <p class="text-2xl font-black text-content-primary tabular-nums mt-1">
            {{ formatRupiah(totalTarget) }}
          </p>
          <p class="text-[10px] text-content-muted mt-0.5">Target dari seluruh program</p>
        </div>
      </div>

      <!-- Loading State -->
      <div v-if="isLoading" class="space-y-3">
        <div v-for="i in 3" :key="i" class="h-28 bg-slate-100 rounded-xl animate-pulse"></div>
      </div>

      <!-- Empty State -->
      <div
        v-else-if="campaigns.length === 0"
        class="p-12 bg-surface border border-line rounded-2xl text-center shadow-card space-y-3"
      >
        <HeartHandshake class="w-10 h-10 text-content-muted mx-auto" />
        <h3 class="text-sm font-bold text-content-primary">Belum Ada Program Donasi</h3>
        <p class="text-xs text-content-secondary max-w-sm mx-auto">
          Mulai dengan membuat program donasi pertama untuk memudahkan jamaah berinfaq via QRIS dinamis.
        </p>
        <button
          type="button"
          @click="isCreateModalOpen = true"
          class="mt-2 px-4 py-2 bg-primary-700 text-white font-bold text-xs rounded-xl hover:bg-primary-800 transition shadow-sm"
        >
          + Tambah Program Donasi Pertama
        </button>
      </div>

      <!-- Campaign Cards List -->
      <div v-else class="grid grid-cols-1 md:grid-cols-2 gap-4">
        <div
          v-for="camp in campaigns"
          :key="camp.id"
          class="bg-surface border border-line rounded-2xl p-5 shadow-card flex flex-col justify-between space-y-4"
        >
          <div>
            <div class="flex items-center justify-between text-xs mb-2">
              <span class="font-bold text-primary-700 uppercase tracking-wider text-[10px] px-2 py-0.5 rounded bg-primary-50 border border-primary-200">
                {{ camp.status || 'Aktif' }}
              </span>
              <span class="text-[11px] text-content-muted tabular-nums">
                Target: {{ formatRupiah(camp.target_amount) }}
              </span>
            </div>

            <h3 class="text-base font-bold text-content-primary">{{ camp.title }}</h3>

            <div class="mt-4 space-y-2">
              <div class="flex justify-between text-xs text-content-secondary">
                <span>Perolehan Donasi:</span>
                <span class="font-bold text-primary-700 tabular-nums">
                  {{ formatRupiah(camp.collected_amount || 0) }}
                </span>
              </div>

              <!-- Progress Bar -->
              <div class="w-full h-2 bg-slate-100 rounded-full overflow-hidden border border-line">
                <div
                  class="h-full bg-primary-600 rounded-full transition-all"
                  :style="{
                    width: `${Math.min(100, Math.max(0, ((camp.collected_amount || 0) / (camp.target_amount || 1)) * 100))}%`,
                  }"
                ></div>
              </div>

              <div class="flex justify-between text-[11px] text-content-muted">
                <span>Pencapaian</span>
                <span class="tabular-nums font-semibold">
                  {{ Math.round(((camp.collected_amount || 0) / (camp.target_amount || 1)) * 100) }}%
                </span>
              </div>
            </div>
          </div>

          <!-- Bottom Action Buttons -->
          <div class="flex items-center justify-between pt-3 border-t border-line gap-2">
            <button
              type="button"
              @click="copyDonationLink(camp.id)"
              class="px-3 py-1.5 bg-slate-50 hover:bg-slate-100 text-content-secondary border border-line text-xs font-semibold rounded-lg transition flex items-center gap-1.5"
            >
              <Check v-if="copiedId === camp.id" class="w-3.5 h-3.5 text-semantic-success" />
              <Copy v-else class="w-3.5 h-3.5 text-content-muted" />
              <span>{{ copiedId === camp.id ? 'Tersalin' : 'Salin Tautan' }}</span>
            </button>

            <div class="flex items-center gap-2">
              <RouterLink
                :to="`/donasi?campaign=${camp.id}&mosque=${activeMosqueId}`"
                target="_blank"
                class="px-3 py-1.5 bg-primary-50 hover:bg-primary-100 text-primary-800 border border-primary-200 text-xs font-bold rounded-lg transition flex items-center gap-1.5"
              >
                <span>Halaman Donasi</span>
                <ExternalLink class="w-3.5 h-3.5" />
              </RouterLink>

              <RouterLink
                to="/takmir/ledger"
                class="px-3 py-1.5 bg-slate-50 hover:bg-slate-100 text-content-secondary border border-line text-xs font-semibold rounded-lg transition flex items-center gap-1.5"
              >
                <BookOpen class="w-3.5 h-3.5" />
                <span>Buku Kas</span>
              </RouterLink>
            </div>
          </div>
        </div>
      </div>
    </div>

    <!-- Modal: Buat Program Donasi Baru -->
    <div
      v-if="isCreateModalOpen"
      class="fixed inset-0 z-50 flex items-center justify-center p-4 bg-slate-950/60"
      role="dialog"
      aria-modal="true"
    >
      <div class="bg-surface rounded-2xl border border-line max-w-md w-full p-6 shadow-2xl animate-in fade-in zoom-in-95">
        <div class="flex items-center justify-between pb-3 border-b border-line mb-4">
          <h3 class="text-sm font-bold text-content-primary">Buat Program Donasi Baru</h3>
          <button
            type="button"
            @click="isCreateModalOpen = false"
            class="p-1 rounded text-content-secondary hover:text-content-primary"
          >
            <X class="w-5 h-5" />
          </button>
        </div>

        <form @submit.prevent="handleCreateCampaign" class="space-y-3.5">
          <div
            v-if="errorMessage"
            class="p-3 bg-red-50 border border-red-200 text-xs text-semantic-danger rounded-xl flex items-center gap-2"
          >
            <AlertCircle class="w-4 h-4 shrink-0" />
            <span>{{ errorMessage }}</span>
          </div>

          <div>
            <label class="block text-xs font-semibold text-content-secondary mb-1">
              Nama / Judul Program Donasi
            </label>
            <input
              v-model="campaignTitle"
              type="text"
              placeholder="Contoh: Operasional & Kebersihan Masjid"
              required
              class="w-full p-2.5 text-xs border border-line rounded-lg focus:border-primary-600 focus:outline-none bg-page"
            />
          </div>

          <div>
            <label class="block text-xs font-semibold text-content-secondary mb-1">
              Target Perolehan Dana (Rp)
            </label>
            <input
              v-model.number="campaignTargetAmount"
              type="number"
              min="1000"
              step="50000"
              required
              class="w-full p-2.5 text-xs border border-line rounded-lg focus:border-primary-600 focus:outline-none bg-page tabular-nums font-bold"
            />
            <p class="text-[10px] text-content-muted mt-1 tabular-nums">
              Format: {{ formatRupiah(campaignTargetAmount) }}
            </p>
          </div>

          <div class="pt-3 flex justify-end gap-2 border-t border-line">
            <button
              type="button"
              @click="isCreateModalOpen = false"
              class="px-4 py-2 border border-line rounded-xl text-xs font-semibold text-content-secondary hover:bg-slate-50"
            >
              Batal
            </button>
            <button
              type="submit"
              :disabled="isSubmitting"
              class="px-5 py-2 bg-primary-700 hover:bg-primary-800 text-white font-bold text-xs rounded-xl shadow transition disabled:opacity-50"
            >
              {{ isSubmitting ? 'Menerbitkan...' : 'Terbitkan Program Donasi' }}
            </button>
          </div>
        </form>
      </div>
    </div>
  </TakmirLayout>
</template>
