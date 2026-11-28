<script setup lang="ts">
import { ref, onMounted, computed, watch } from 'vue'
import {
  QrCode,
  Ticket,
  Gift,
  Camera,
  Keyboard,
  CheckCircle2,
  AlertOctagon,
  Users,
} from 'lucide-vue-next'
import TakmirLayout from '@/layouts/TakmirLayout.vue'
import CameraScannerModal from '@/components/CameraScannerModal.vue'
import { eventService } from '@/services/eventService'
import { scannerService } from '@/services/scannerService'
import { useAuthStore } from '@/stores/auth'
import { ApiClientError } from '@/services/api'
import type { EventItem } from '@/types'

const authStore = useAuthStore()
const activeTab = ref<'checkin' | 'redeem'>('checkin')

const events = ref<EventItem[]>([])
const selectedEventId = ref<string>('')
const isModalScannerOpen = ref(false)

// Inline quick manual scan
const inlineCode = ref('')
const isInlineSubmitting = ref(false)

// Result Feedback
type FeedbackState = 'success' | 'error' | null
const feedbackState = ref<FeedbackState>(null)
const feedbackTitle = ref('')
const feedbackName = ref('')
const feedbackSubtext = ref('')

const selectedEvent = computed(() => {
  return events.value.find((e) => e.id === selectedEventId.value) || events.value[0] || null
})

async function loadActiveSessions() {
  if (!authStore.activeMosqueId) return
  try {
    const list = await eventService.listEvents({
      mosque_id: authStore.activeMosqueId,
      status: 'published',
    })
    const safeList = Array.isArray(list) ? list : []
    events.value = safeList
    if (safeList.length > 0 && safeList[0] && !selectedEventId.value) {
      selectedEventId.value = safeList[0].id
    }
  } catch (err) {
    console.warn(err)
  }
}

async function handleInlineScan() {
  if (!inlineCode.value.trim() || isInlineSubmitting.value) return
  const token = inlineCode.value.trim()

  try {
    isInlineSubmitting.value = true
    if (activeTab.value === 'checkin') {
      const res = await scannerService.checkin(token)
      feedbackState.value = 'success'
      feedbackTitle.value = 'SAH : PRESENSI TERCATAT'
      feedbackName.value = res.user_name || 'Jamaah Terverifikasi'
      feedbackSubtext.value = 'Presensi kajian berhasil dikonfirmasi.'
    } else {
      const res = await scannerService.redeem(token)
      feedbackState.value = 'success'
      feedbackTitle.value = 'SAH : SERAHKAN 1 PORSI'
      feedbackName.value = res.user_name || 'Penerima Kupon Terverifikasi'
      feedbackSubtext.value = 'Kupon Jumat Berkah sah ditukarkan dengan 1 porsi makan siang.'
    }
    inlineCode.value = ''
  } catch (err: unknown) {
    feedbackState.value = 'error'
    if (err instanceof ApiClientError) {
      if (err.code === 'QR_EXPIRED') {
        feedbackTitle.value = 'DITOLAK : KODE QR KEDALUWARSA'
        feedbackName.value = 'Waktu rotasi QR habis'
        feedbackSubtext.value = 'Minta jamaah membuka aplikasi untuk memperbarui QR 30 detik.'
      } else if (err.code === 'ALREADY_CHECKED_IN' || err.code === 'ALREADY_REDEEMED') {
        feedbackTitle.value = 'DITOLAK : TIKET SUDAH DIGUNAKAN'
        feedbackName.value = err.message
        feedbackSubtext.value = 'Kode ini telah dipindai sebelumnya.'
      } else if (err.code === 'QR_INVALID') {
        feedbackTitle.value = 'DITOLAK : TIKET SALAH JENIS'
        feedbackName.value = 'Format QR Tidak Cocok'
        feedbackSubtext.value = 'Pastikan jamaah menunjukkan tiket sesuai tab yang dipilih.'
      } else {
        feedbackTitle.value = 'DITOLAK : PEMINDAIAN GAGAL'
        feedbackName.value = err.message
        feedbackSubtext.value = 'Periksa kembali status tiket jamaah.'
      }
    } else {
      feedbackTitle.value = 'DITOLAK : KESALAHAN JARINGAN'
      feedbackName.value = 'Tidak dapat menghubungi server'
      feedbackSubtext.value = 'Silakan coba beberapa saat lagi.'
    }
  } finally {
    isInlineSubmitting.value = false
  }
}

function resetFeedback() {
  feedbackState.value = null
  feedbackTitle.value = ''
  feedbackName.value = ''
  feedbackSubtext.value = ''
}

onMounted(() => {
  loadActiveSessions()
})

watch(
  () => authStore.activeMosqueId,
  () => {
    loadActiveSessions()
  }
)
</script>

<template>
  <TakmirLayout>
    <div class="space-y-6 max-w-2xl mx-auto">
      <!-- Header -->
      <div class="text-center">
        <h2 class="text-lg font-bold text-content-primary">Web Scanner Lapangan 2 Jalur</h2>
        <p class="text-xs text-content-secondary mt-0.5">
          Gunakan kamera atau pemindai kode manual untuk validasi tiket kajian dan penukaran kupon Jumat Berkah.
        </p>
      </div>

      <!-- Active Session Selector & Quota Badge -->
      <div class="p-4 bg-surface border border-line rounded-2xl shadow-card space-y-3">
        <div class="flex items-center justify-between text-xs">
          <span class="font-bold text-content-primary">Pilih Sesi Kajian / Kegiatan Aktif:</span>
          <span
            v-if="selectedEvent"
            class="px-2 py-0.5 rounded-full bg-emerald-50 text-primary-800 border border-primary-200 font-bold tabular-nums text-[11px]"
          >
            Sisa Kuota: {{ Math.max(0, selectedEvent.quota - (selectedEvent.registered_count || 0)) }} Jamaah
          </span>
        </div>

        <select
          v-model="selectedEventId"
          class="w-full p-2.5 text-xs border border-line rounded-xl bg-page focus:border-primary-600 focus:outline-none text-content-primary"
        >
          <option v-for="ev in events" :key="ev.id" :value="ev.id">
            {{ ev.title }} ({{ ev.speaker }})
          </option>
        </select>
      </div>

      <!-- 2 Standalone Tabs -->
      <div class="grid grid-cols-2 p-1.5 bg-slate-200/80 rounded-2xl border border-line text-xs font-bold shadow-inner">
        <!-- Tab 1: Tiket Kajian -->
        <button
          type="button"
          @click="activeTab = 'checkin'; resetFeedback()"
          :class="[
            'py-3 rounded-xl transition flex items-center justify-center gap-2',
            activeTab === 'checkin'
              ? 'bg-primary-700 text-white shadow-md'
              : 'text-content-secondary hover:text-content-primary',
          ]"
        >
          <Ticket class="w-4 h-4" />
          <span>Jalur 1: Tiket Kajian</span>
        </button>

        <!-- Tab 2: Jumat Berkah -->
        <button
          type="button"
          @click="activeTab = 'redeem'; resetFeedback()"
          :class="[
            'py-3 rounded-xl transition flex items-center justify-center gap-2',
            activeTab === 'redeem'
              ? 'bg-secondary-600 text-white shadow-md'
              : 'text-content-secondary hover:text-content-primary',
          ]"
        >
          <Gift class="w-4 h-4" />
          <span>Jalur 2: Jumat Berkah</span>
        </button>
      </div>

      <!-- Result Card Display -->
      <div
        v-if="feedbackState"
        :class="[
          'rounded-2xl p-6 text-center text-white shadow-xl transition-all',
          feedbackState === 'success' ? 'bg-semantic-success' : 'bg-semantic-danger',
        ]"
      >
        <div class="w-14 h-14 rounded-full bg-white/20 flex items-center justify-center mx-auto mb-3">
          <CheckCircle2 v-if="feedbackState === 'success'" class="w-8 h-8 text-white" />
          <AlertOctagon v-else class="w-8 h-8 text-white" />
        </div>

        <h3 class="text-sm font-black tracking-wider uppercase">{{ feedbackTitle }}</h3>
        <p class="text-xl font-bold mt-1">{{ feedbackName }}</p>
        <p class="text-xs text-white/90 mt-1 max-w-sm mx-auto">{{ feedbackSubtext }}</p>

        <button
          type="button"
          @click="resetFeedback"
          class="mt-5 px-6 py-2.5 bg-white text-content-primary font-bold text-xs rounded-xl shadow hover:bg-slate-100 transition"
        >
          Lanjut ke Jamaah Berikutnya
        </button>
      </div>

      <!-- Scanner Actions Container -->
      <div v-else class="p-6 bg-surface border border-line rounded-2xl shadow-card text-center space-y-5">
        <div class="max-w-xs mx-auto">
          <p class="text-xs font-bold text-content-primary">
            Mode Pemindaian Aktif:
            <span
              :class="activeTab === 'checkin' ? 'text-primary-700' : 'text-secondary-600'"
              class="uppercase"
            >
              {{ activeTab === 'checkin' ? 'Presensi Kajian' : 'Kupon Konsumsi' }}
            </span>
          </p>
          <p class="text-[11px] text-content-secondary mt-0.5">
            Setiap tab memproses verifikasi mandiri untuk menjamin akurasi kuota.
          </p>
        </div>

        <!-- Launch Camera Scanner Button -->
        <button
          type="button"
          @click="isModalScannerOpen = true"
          :class="[
            'w-full py-4 text-white font-black text-sm rounded-xl shadow-lg transition flex items-center justify-center gap-2',
            activeTab === 'checkin'
              ? 'bg-primary-700 hover:bg-primary-800'
              : 'bg-secondary-600 hover:bg-secondary-700',
          ]"
        >
          <Camera class="w-5 h-5" />
          <span>Buka Kamera Pemindai QR</span>
        </button>

        <!-- Divider -->
        <div class="relative flex items-center justify-center my-2">
          <div class="w-full border-t border-line"></div>
          <span class="absolute bg-surface px-3 text-[11px] font-semibold text-content-muted">
            Atau Ketik Kode Token Manual
          </span>
        </div>

        <!-- Manual Input Form -->
        <form @submit.prevent="handleInlineScan" class="flex gap-2">
          <input
            v-model="inlineCode"
            type="text"
            placeholder="Ketik kode token jamaah..."
            class="flex-1 p-2.5 text-xs border border-line rounded-xl focus:border-primary-600 focus:outline-none bg-page tabular-nums"
          />
          <button
            type="submit"
            :disabled="!inlineCode.trim() || isInlineSubmitting"
            class="px-5 py-2.5 bg-slate-900 hover:bg-slate-800 text-white font-bold text-xs rounded-xl shadow transition disabled:opacity-50"
          >
            {{ isInlineSubmitting ? 'Cek...' : 'Validasi' }}
          </button>
        </form>
      </div>
    </div>

    <!-- Camera Scanner Full Modal -->
    <CameraScannerModal
      v-if="isModalScannerOpen"
      :mode="activeTab"
      :title="selectedEvent?.title || 'Sesi Kajian Masjid'"
      @close="isModalScannerOpen = false"
      @success="() => { isModalScannerOpen = false; loadActiveSessions() }"
    />
  </TakmirLayout>
</template>
