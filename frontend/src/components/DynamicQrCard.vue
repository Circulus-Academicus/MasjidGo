<script setup lang="ts">
import { ref, onMounted, onUnmounted, computed } from 'vue'
import QrcodeVue from 'qrcode.vue'
import { AlertCircle, Clock, ShieldCheck, RefreshCw } from 'lucide-vue-next'
import type { DynamicQRResponse } from '@/types'

const props = defineProps<{
  fetchQrFn: () => Promise<DynamicQRResponse>
  title: string
  subtitle?: string
  ticketNumber?: string
  category: 'kajian' | 'jumat'
  statusBadge?: string
}>()

const token = ref<string>('')
const remainingSec = ref<number>(30)
const totalSec = ref<number>(30)
const isLoading = ref<boolean>(false)
const errorMsg = ref<string>('')
let timerInterval: number | null = null

const progressPercent = computed(() => {
  return Math.min(100, Math.max(0, (remainingSec.value / totalSec.value) * 100))
})

async function refreshQr() {
  try {
    isLoading.value = true
    errorMsg.value = ''
    const res = await props.fetchQrFn()
    token.value = res.token
    totalSec.value = res.refresh_interval || 30
    remainingSec.value = res.expires_in_sec || 30
  } catch (err: unknown) {
    const error = err as { message?: string }
    errorMsg.value = error.message || 'Gagal memuat token QR'
  } finally {
    isLoading.value = false
  }
}

function startCountdown() {
  if (timerInterval) clearInterval(timerInterval)
  timerInterval = window.setInterval(() => {
    if (remainingSec.value > 1) {
      remainingSec.value -= 1
    } else {
      refreshQr()
    }
  }, 1000)
}

onMounted(async () => {
  await refreshQr()
  startCountdown()
})

onUnmounted(() => {
  if (timerInterval) clearInterval(timerInterval)
})
</script>

<template>
  <div
    class="select-none relative bg-surface border border-line rounded-xl overflow-hidden shadow-card"
    @contextmenu.prevent
    style="user-select: none; -webkit-user-select: none;"
  >
    <!-- Ticket Header -->
    <div class="p-4 bg-slate-50 border-b border-line flex items-center justify-between">
      <div>
        <div class="flex items-center gap-2">
          <span
            :class="[
              'text-xs font-semibold px-2 py-0.5 rounded',
              category === 'kajian' ? 'bg-primary-50 text-primary-700 border border-primary-200' : 'bg-secondary-50 text-secondary-800 border border-secondary-200',
            ]"
          >
            {{ category === 'kajian' ? 'Tiket Kajian' : 'Kupon Jumat Berkah' }}
          </span>
          <span
            v-if="statusBadge"
            class="text-xs font-medium px-2 py-0.5 rounded bg-slate-100 text-content-secondary border border-line"
          >
            {{ statusBadge }}
          </span>
        </div>
        <h3 class="text-sm font-bold text-content-primary mt-1 line-clamp-1">{{ title }}</h3>
        <p v-if="subtitle" class="text-xs text-content-secondary line-clamp-1">{{ subtitle }}</p>
      </div>

      <button
        type="button"
        @click="refreshQr"
        class="p-2 text-content-secondary hover:text-primary-700 transition"
        :aria-label="'Segarkan QR'"
        title="Segarkan QR"
      >
        <RefreshCw class="w-4 h-4" :class="{ 'animate-spin': isLoading }" />
      </button>
    </div>

    <!-- Perforated Line with Side Cutouts -->
    <div class="relative flex items-center justify-center my-0">
      <div class="absolute -left-3 w-6 h-6 rounded-full bg-page border border-line"></div>
      <div class="w-full border-t border-dashed border-line mx-4"></div>
      <div class="absolute -right-3 w-6 h-6 rounded-full bg-page border border-line"></div>
    </div>

    <!-- QR Section -->
    <div class="p-6 flex flex-col items-center">
      <div
        class="p-3 bg-white border border-line rounded-lg shadow-sm flex items-center justify-center min-w-[200px] min-h-[200px]"
      >
        <div v-if="isLoading && !token" class="text-xs text-content-secondary flex flex-col items-center gap-2">
          <RefreshCw class="w-6 h-6 animate-spin text-primary-600" />
          <span>Membuat token presensi...</span>
        </div>
        <div v-else-if="errorMsg" class="text-xs text-semantic-danger text-center max-w-[180px]">
          <p>{{ errorMsg }}</p>
          <button
            type="button"
            @click="refreshQr"
            class="mt-2 text-xs font-semibold text-primary-700 underline"
          >
            Coba Lagi
          </button>
        </div>
        <QrcodeVue
          v-else-if="token"
          :value="token"
          :size="180"
          level="M"
          render-as="svg"
          class="block"
        />
      </div>

      <!-- Rotation Progress Bar -->
      <div class="w-full max-w-[220px] mt-4">
        <div class="flex items-center justify-between text-xs text-content-secondary mb-1">
          <span class="flex items-center gap-1 font-medium">
            <Clock class="w-3.5 h-3.5 text-secondary-600" />
            Rotasi Token:
          </span>
          <span class="font-bold tabular-nums text-content-primary">{{ remainingSec }} detik</span>
        </div>
        <div class="w-full h-1.5 bg-slate-100 rounded-full overflow-hidden border border-line">
          <div
            class="h-full bg-primary-600 transition-all duration-1000 ease-linear"
            :style="{ width: `${progressPercent}%` }"
          ></div>
        </div>
      </div>

      <!-- Security Anti-Screenshot Warning -->
      <div class="mt-4 px-3 py-2 bg-amber-50 border border-amber-200 rounded text-xs text-amber-900 flex items-start gap-2 max-w-sm">
        <AlertCircle class="w-4 h-4 text-amber-700 shrink-0 mt-0.5" />
        <div>
          <p class="font-semibold">Screenshot / Tangkapan Layar Tidak Berlaku</p>
          <p class="text-[11px] text-amber-800">
            QR berotasi otomatis setiap 30 detik secara kriptografis. Buka halaman ini langsung di hadapan panitia.
          </p>
        </div>
      </div>

      <!-- Ticket Identifier -->
      <div v-if="ticketNumber" class="mt-3 text-[11px] text-content-muted tabular-nums">
        ID Referensi: {{ ticketNumber }}
      </div>
    </div>
  </div>
</template>
