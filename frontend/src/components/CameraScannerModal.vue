<script setup lang="ts">
import { ref, onMounted, onUnmounted } from 'vue'
import { Html5Qrcode } from 'html5-qrcode'
import { X, CheckCircle, AlertOctagon, Camera, Keyboard } from 'lucide-vue-next'
import { scannerService } from '@/services/scannerService'
import { ApiClientError } from '@/services/api'

const props = defineProps<{
  mode: 'checkin' | 'redeem'
  title: string
}>()

const emit = defineEmits<{
  (e: 'close'): void
  (e: 'success', data: unknown): void
}>()

const isScanning = ref(true)
const manualCode = ref('')
const isSubmitting = ref(false)
const scannerId = 'reader-' + Math.random().toString(36).substring(2, 8)
let html5QrCode: Html5Qrcode | null = null

type FeedbackType = 'success' | 'error' | null
const feedbackState = ref<FeedbackType>(null)
const feedbackTitle = ref('')
const feedbackMessage = ref('')
const feedbackSubtext = ref('')

async function startCamera() {
  try {
    html5QrCode = new Html5Qrcode(scannerId)
    await html5QrCode.start(
      { facingMode: 'environment' },
      {
        fps: 10,
        qrbox: { width: 250, height: 250 },
      },
      (decodedText) => {
        handleQrDecoded(decodedText)
      },
      () => {
        // Frame parse failure, continue
      }
    )
  } catch (err) {
    console.warn('Gagal memulai kamera scanner:', err)
  }
}

async function stopCamera() {
  if (html5QrCode && html5QrCode.isScanning) {
    try {
      await html5QrCode.stop()
      await html5QrCode.clear()
    } catch (e) {
      console.warn(e)
    }
  }
}

async function handleQrDecoded(tokenText: string) {
  if (isSubmitting.value || feedbackState.value) return
  await processToken(tokenText)
}

async function handleManualSubmit() {
  if (!manualCode.value.trim() || isSubmitting.value) return
  await processToken(manualCode.value.trim())
}

async function processToken(token: string) {
  try {
    isSubmitting.value = true
    if (props.mode === 'checkin') {
      const res = await scannerService.checkin(token)
      feedbackState.value = 'success'
      feedbackTitle.value = 'SAH : PRESENSI TERCATAT'
      feedbackMessage.value = res.user_name || 'Jamaah Terverifikasi'
      feedbackSubtext.value = 'Check-in kajian berhasil dikonfirmasi.'
      emit('success', res)
    } else {
      const res = await scannerService.redeem(token)
      feedbackState.value = 'success'
      feedbackTitle.value = 'SAH : SERAHKAN 1 PORSI'
      feedbackMessage.value = res.user_name || 'Penerima Kupon Terverifikasi'
      feedbackSubtext.value = 'Voucher sah digunakan untuk 1 porsi konsumsi.'
      emit('success', res)
    }
  } catch (err: unknown) {
    feedbackState.value = 'error'
    if (err instanceof ApiClientError) {
      if (err.code === 'QR_EXPIRED') {
        feedbackTitle.value = 'DITOLAK : KODE QR KEDALUWARSA'
        feedbackMessage.value = 'Masa berlaku QR 30 detik telah habis'
        feedbackSubtext.value = 'Minta jamaah membuka kembali aplikasi untuk memuat kode baru.'
      } else if (err.code === 'ALREADY_CHECKED_IN' || err.code === 'ALREADY_REDEEMED') {
        feedbackTitle.value = 'DITOLAK : TIKET SUDAH DIGUNAKAN'
        feedbackMessage.value = err.message
        feedbackSubtext.value = 'Kupon atau tiket ini telah dipindai sebelumnya.'
      } else if (err.code === 'QR_INVALID') {
        feedbackTitle.value = 'DITOLAK : TIKET SALAH JENIS'
        feedbackMessage.value = 'Tanda tangan atau jenis token QR tidak sesuai'
        feedbackSubtext.value = 'Pastikan jamaah menunjukkan tiket pada tab yang tepat.'
      } else {
        feedbackTitle.value = 'DITOLAK : PEMINDAIAN GAGAL'
        feedbackMessage.value = err.message
        feedbackSubtext.value = 'Periksa kembali status tiket jamaah.'
      }
    } else {
      feedbackTitle.value = 'DITOLAK : KESALAHAN JARINGAN'
      feedbackMessage.value = 'Tidak dapat menghubungi server'
      feedbackSubtext.value = 'Silakan coba beberapa saat lagi.'
    }
  } finally {
    isSubmitting.value = false
  }
}

function resetFeedback() {
  feedbackState.value = null
  feedbackTitle.value = ''
  feedbackMessage.value = ''
  feedbackSubtext.value = ''
  manualCode.value = ''
}

onMounted(() => {
  startCamera()
})

onUnmounted(() => {
  stopCamera()
})
</script>

<template>
  <div
    class="fixed inset-0 z-50 flex items-center justify-center p-4 bg-slate-950/80"
    role="dialog"
    aria-modal="true"
  >
    <div class="bg-surface rounded-2xl border border-line max-w-lg w-full overflow-hidden shadow-2xl flex flex-col relative">
      <!-- Modal Header -->
      <div class="px-5 py-4 border-b border-line flex items-center justify-between bg-slate-50">
        <div>
          <span
            :class="[
              'text-[11px] font-bold px-2 py-0.5 rounded uppercase tracking-wider',
              mode === 'checkin' ? 'bg-primary-100 text-primary-800' : 'bg-secondary-100 text-secondary-900',
            ]"
          >
            {{ mode === 'checkin' ? 'Jalur Tiket Kajian' : 'Jalur Jumat Berkah' }}
          </span>
          <h3 class="text-sm font-bold text-content-primary mt-1">{{ title }}</h3>
        </div>

        <button
          type="button"
          @click="emit('close')"
          class="p-2 text-content-secondary hover:text-content-primary rounded-lg transition"
          aria-label="Tutup Pemindai"
        >
          <X class="w-5 h-5" />
        </button>
      </div>

      <!-- Result Overlay (FullScreen within Modal) -->
      <div
        v-if="feedbackState"
        :class="[
          'p-8 flex flex-col items-center justify-center text-center transition-all',
          feedbackState === 'success' ? 'bg-semantic-success text-white' : 'bg-semantic-danger text-white',
        ]"
      >
        <div class="w-16 h-16 rounded-full bg-white/20 flex items-center justify-center mb-4">
          <CheckCircle v-if="feedbackState === 'success'" class="w-10 h-10 text-white" />
          <AlertOctagon v-else class="w-10 h-10 text-white" />
        </div>

        <h4 class="text-lg font-black tracking-wide uppercase">{{ feedbackTitle }}</h4>
        <p class="text-xl font-bold mt-2">{{ feedbackMessage }}</p>
        <p class="text-xs text-white/90 mt-1 max-w-xs">{{ feedbackSubtext }}</p>

        <button
          type="button"
          @click="resetFeedback"
          class="mt-6 px-6 py-2.5 bg-white text-content-primary font-bold text-xs rounded-xl shadow-md hover:bg-slate-100 transition"
        >
          Pindai Jamaah Berikutnya
        </button>
      </div>

      <!-- Camera View & Manual Input -->
      <div v-else class="p-5 flex flex-col items-center">
        <!-- Camera Stream Container -->
        <div class="w-full max-w-[320px] aspect-square rounded-xl overflow-hidden bg-black relative border border-line flex items-center justify-center">
          <div :id="scannerId" class="w-full h-full"></div>
          <div
            v-if="isSubmitting"
            class="absolute inset-0 bg-slate-900/70 flex flex-col items-center justify-center text-white text-xs gap-2"
          >
            <div class="w-6 h-6 border-2 border-white border-t-transparent rounded-full animate-spin"></div>
            <span>Memverifikasi tiket...</span>
          </div>
        </div>

        <!-- Manual Input Alternative -->
        <div class="w-full mt-4 pt-4 border-t border-line">
          <form @submit.prevent="handleManualSubmit" class="flex gap-2">
            <div class="relative flex-1">
              <Keyboard class="w-4 h-4 text-content-muted absolute left-3 top-3" />
              <input
                v-model="manualCode"
                type="text"
                placeholder="Ketik kode token manual..."
                class="w-full pl-9 pr-3 py-2 text-xs border border-line rounded-lg focus:border-primary-600 focus:outline-none bg-page tabular-nums"
              />
            </div>
            <button
              type="submit"
              :disabled="!manualCode.trim() || isSubmitting"
              class="px-4 py-2 bg-primary-700 text-white text-xs font-semibold rounded-lg hover:bg-primary-800 disabled:opacity-50 transition"
            >
              Cek
            </button>
          </form>
        </div>
      </div>
    </div>
  </div>
</template>
