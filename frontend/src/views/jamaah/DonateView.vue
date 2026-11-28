<script setup lang="ts">
import { ref, onMounted, onUnmounted, computed } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import {
  ArrowLeft,
  HeartHandshake,
  QrCode,
  ShieldCheck,
  CheckCircle2,
  Clock,
  RefreshCw,
} from 'lucide-vue-next'
import QrcodeVue from 'qrcode.vue'
import { donationService } from '@/services/donationService'
import { mosqueService } from '@/services/mosqueService'
import { useAuthStore } from '@/stores/auth'
import CaptchaWidget from '@/components/CaptchaWidget.vue'
import ReceiptModal from '@/components/ReceiptModal.vue'
import { formatRupiah } from '@/utils/format'
import { ApiClientError } from '@/services/api'
import type { DonationCampaign, Donation, Mosque, DonationChannel } from '@/types'

const route = useRoute()
const router = useRouter()
const authStore = useAuthStore()

const mosqueId = route.query.mosque as string || ''
const campaignIdParam = route.query.campaign as string || ''

const selectedMosque = ref<Mosque | null>(null)
const campaigns = ref<DonationCampaign[]>([])
const selectedCampaignId = ref<string>(campaignIdParam)

const quickAmounts = [20000, 50000, 100000, 250000]
const customAmount = ref<number | ''>(50000)
const isAnonymous = ref(false)
const donorName = ref(authStore.user?.name || '')
const prayerNote = ref('')
const captchaToken = ref('')

const isSubmitting = ref(false)
const activeDonation = ref<Donation | null>(null)
const qrString = ref<string>('')
const isPolling = ref(false)
const isPaid = ref(false)
const showReceiptModal = ref(false)
let pollTimer: number | null = null

const finalAmount = computed(() => {
  return typeof customAmount.value === 'number' ? customAmount.value : 0
})

async function init() {
  if (mosqueId) {
    try {
      const [m, camps] = await Promise.all([
        mosqueService.getMosque(mosqueId),
        donationService.listMosqueCampaigns(mosqueId),
      ])
      selectedMosque.value = m
      campaigns.value = camps
      if (!selectedCampaignId.value && camps.length > 0 && camps[0]) {
        selectedCampaignId.value = camps[0].id
      }
    } catch (e) {
      console.warn(e)
    }
  }
}

async function handleCreateDonation() {
  if (!finalAmount.value || finalAmount.value < 1000) {
    alert('Nominal donasi minimal Rp 1.000.')
    return
  }

  // If no campaign selected, fallback or use dummy UUID for general fund
  const campId = selectedCampaignId.value || '00000000-0000-0000-0000-000000000000'

  try {
    isSubmitting.value = true
    const idempotencyKey = `don_${Date.now()}_${Math.random().toString(36).substring(2, 8)}`

    const res = await donationService.createDonation(
      {
        campaign_id: campId,
        amount: finalAmount.value,
        channel: 'qris',
        captcha_token: !authStore.isAuthenticated ? captchaToken.value : undefined,
        donor_name: isAnonymous.value ? 'Hamba Allah' : donorName.value || 'Hamba Allah',
        notes: prayerNote.value.trim() || undefined,
      },
      idempotencyKey
    )

    qrString.value = res.qr_string || `00020101021226${res.donation_id}5204000053033605802ID5913${selectedMosque.value?.name || 'MASJIDGO'}6007JAKARTA6304`
    
    // Fetch initial donation object
    const don = await donationService.getDonationByIdempotencyKey(idempotencyKey)
    activeDonation.value = don

    startPolling(idempotencyKey)
  } catch (err: unknown) {
    if (err instanceof ApiClientError) {
      alert(err.message)
    } else {
      alert('Gagal membuat tagihan QRIS.')
    }
  } finally {
    isSubmitting.value = false
  }
}

function startPolling(idempotencyKey: string) {
  isPolling.value = true
  if (pollTimer) clearInterval(pollTimer)

  pollTimer = window.setInterval(async () => {
    try {
      const don = await donationService.getDonationByIdempotencyKey(idempotencyKey)
      activeDonation.value = don

      if (don.status === 'paid') {
        stopPolling()
        isPaid.value = true
        showReceiptModal.value = true
      } else if (don.status === 'failed' || don.status === 'expired') {
        stopPolling()
        alert('Status tagihan telah kedaluwarsa atau dibatalkan.')
      }
    } catch {
      // Continue polling
    }
  }, 3000)
}

function stopPolling() {
  isPolling.value = false
  if (pollTimer) {
    clearInterval(pollTimer)
    pollTimer = null
  }
}

onMounted(() => {
  init()
})

onUnmounted(() => {
  stopPolling()
})
</script>

<template>
  <div class="min-h-screen bg-page flex justify-center">
    <div class="w-full max-w-md min-h-screen bg-surface border-x border-line flex flex-col pb-12">
      <!-- Top Header -->
      <header class="sticky top-0 z-30 bg-surface/95 backdrop-blur border-b border-line px-4 py-3 flex items-center justify-between">
        <button
          type="button"
          @click="router.back()"
          class="p-1 rounded-lg text-content-secondary hover:text-content-primary transition"
          aria-label="Kembali"
        >
          <ArrowLeft class="w-5 h-5" />
        </button>

        <h1 class="text-sm font-bold text-content-primary">Donasi Langsung via QRIS</h1>

        <div class="w-6"></div>
      </header>

      <!-- Trust Notice -->
      <div class="p-4 bg-emerald-50 border-b border-emerald-200 text-xs text-primary-900 flex items-start gap-2.5">
        <ShieldCheck class="w-4 h-4 text-primary-700 shrink-0 mt-0.5" />
        <div>
          <p class="font-bold">100% Dana Langsung Masuk ke QRIS Resmi Masjid</p>
          <p class="text-[11px] text-emerald-800 mt-0.5">
            Sistem MasjidGo tidak memotong biaya admin donasi. Transaksi tercatat aman pada sistem perbankan nasional.
          </p>
        </div>
      </div>

      <!-- State 1: Form Donasi -->
      <div v-if="!qrString" class="p-5 space-y-5">
        <!-- Target Mosque / Campaign Selector -->
        <div>
          <label class="block text-xs font-semibold text-content-secondary mb-1.5">
            Masjid Tujuan & Program
          </label>
          <div class="p-3 bg-slate-50 border border-line rounded-xl">
            <p class="text-xs font-bold text-content-primary">{{ selectedMosque?.name || 'Kas Masjid Resmi' }}</p>
            <p class="text-[11px] text-content-secondary">{{ selectedMosque?.address || 'Terverifikasi DMI' }}</p>

            <div v-if="campaigns.length > 0" class="mt-2.5 pt-2 border-t border-line">
              <label class="block text-[11px] font-medium text-content-secondary mb-1">
                Pilih Program:
              </label>
              <select
                v-model="selectedCampaignId"
                class="w-full text-xs p-2 border border-line rounded-lg bg-white focus:border-primary-600 focus:outline-none"
              >
                <option v-for="c in campaigns" :key="c.id" :value="c.id">
                  {{ c.title }}
                </option>
              </select>
            </div>
          </div>
        </div>

        <!-- Quick Amounts Grid -->
        <div>
          <label class="block text-xs font-semibold text-content-secondary mb-1.5">
            Pilih Nominal Donasi:
          </label>
          <div class="grid grid-cols-2 gap-2">
            <button
              v-for="amt in quickAmounts"
              :key="amt"
              type="button"
              @click="customAmount = amt"
              :class="[
                'py-2.5 px-3 rounded-xl border text-xs font-bold transition tabular-nums text-center',
                customAmount === amt
                  ? 'bg-primary-700 text-white border-primary-700 shadow-sm'
                  : 'bg-surface text-content-primary border-line hover:bg-slate-50',
              ]"
            >
              {{ formatRupiah(amt) }}
            </button>
          </div>
        </div>

        <!-- Custom Amount Input -->
        <div>
          <label class="block text-xs font-semibold text-content-secondary mb-1">
            Atau Ketik Nominal Lain (Rp):
          </label>
          <input
            v-model.number="customAmount"
            type="number"
            min="1000"
            step="1000"
            placeholder="Contoh: 150000"
            class="w-full p-2.5 text-sm font-bold border border-line rounded-xl focus:border-primary-600 focus:outline-none bg-surface tabular-nums"
          />
        </div>

        <!-- Hamba Allah Toggle -->
        <div class="flex items-center justify-between p-3 bg-slate-50 border border-line rounded-xl">
          <div>
            <p class="text-xs font-bold text-content-primary">Donasi sebagai Hamba Allah</p>
            <p class="text-[11px] text-content-secondary">Nama Anda disamarkan dari daftar publik</p>
          </div>
          <input
            v-model="isAnonymous"
            type="checkbox"
            class="w-4 h-4 rounded text-primary-700 focus:ring-primary-600"
          />
        </div>

        <!-- Donor Name (if not anonymous) -->
        <div v-if="!isAnonymous">
          <label class="block text-xs font-semibold text-content-secondary mb-1">
            Nama Donatur
          </label>
          <input
            v-model="donorName"
            type="text"
            placeholder="Nama lengkap donatur"
            class="w-full p-2 text-xs border border-line rounded-xl focus:border-primary-600 focus:outline-none bg-surface"
          />
        </div>

        <!-- Prayer / Dua Note -->
        <div>
          <label class="block text-xs font-semibold text-content-secondary mb-1">
            Doa / Hajat Kebaikan (Opsional)
          </label>
          <textarea
            v-model="prayerNote"
            rows="2"
            placeholder="Tuliskan doa atau hajat kebaikan yang diinginkan..."
            class="w-full p-2.5 text-xs border border-line rounded-xl focus:border-primary-600 focus:outline-none bg-surface"
          ></textarea>
        </div>

        <!-- Captcha if unauthenticated -->
        <div v-if="!authStore.isAuthenticated">
          <CaptchaWidget @verified="(t) => (captchaToken = t)" />
        </div>

        <!-- Submit Button -->
        <button
          type="button"
          @click="handleCreateDonation"
          :disabled="isSubmitting || !finalAmount || finalAmount < 1000"
          class="w-full py-3 bg-primary-700 hover:bg-primary-800 text-white font-bold text-xs rounded-xl shadow-md transition disabled:opacity-50"
        >
          {{ isSubmitting ? 'Membuat QRIS...' : `Lanjutkan Donasi ${formatRupiah(finalAmount)}` }}
        </button>
      </div>

      <!-- State 2: QRIS Display & Auto-Polling -->
      <div v-else class="p-6 flex flex-col items-center text-center space-y-4">
        <div class="px-3 py-1 bg-amber-50 border border-amber-200 rounded-full text-xs text-amber-900 font-bold flex items-center gap-1.5">
          <Clock class="w-3.5 h-3.5 text-amber-700 shrink-0" />
          <span>Menunggu Pembayaran (Auto-Check Tiap 3 Detik)</span>
        </div>

        <p class="text-xs text-content-secondary max-w-xs">
          Pindai kode QRIS di bawah menggunakan aplikasi perbankan atau e-wallet apa pun:
        </p>

        <!-- QRIS Box -->
        <div class="p-4 bg-white border border-line rounded-2xl shadow-md flex flex-col items-center">
          <QrcodeVue :value="qrString" :size="220" level="M" render-as="svg" />
          <p class="text-xs font-bold text-content-primary mt-3 tabular-nums">
            Total: {{ formatRupiah(finalAmount) }}
          </p>
          <span class="text-[10px] text-content-muted">NMID / QRIS Standar Bank Indonesia</span>
        </div>

        <!-- Polling Indicator -->
        <div class="flex items-center gap-2 text-xs text-content-secondary">
          <RefreshCw class="w-4 h-4 text-primary-700 animate-spin" />
          <span>Mendeteksi status pembayaran otomatis...</span>
        </div>

        <!-- Manual Cancel or Done -->
        <div class="w-full pt-4 border-t border-line space-y-2">
          <button
            type="button"
            @click="stopPolling(); qrString = ''"
            class="w-full py-2 bg-slate-100 hover:bg-slate-200 text-content-secondary font-semibold text-xs rounded-xl transition"
          >
            Batal atau Ubah Nominal
          </button>
        </div>
      </div>

      <!-- Digital Receipt Modal -->
      <ReceiptModal
        v-if="activeDonation"
        :is-open="showReceiptModal"
        :donation="activeDonation"
        @close="showReceiptModal = false; router.push('/profil')"
      />
    </div>
  </div>
</template>
