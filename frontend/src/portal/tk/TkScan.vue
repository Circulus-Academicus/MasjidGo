<script setup lang="ts">
import { computed, ref } from 'vue'
import TkIcon from './TkIcon.vue'
import { tk } from '../tkStore'

const results = [
  { tone: 'success', title: 'Sah: Ahmad Fauzan', text: 'Presensi tercatat, serahkan 1 porsi' },
  { tone: 'success', title: 'Sudah hadir sebelumnya', text: 'Serahkan 1 porsi' },
  {
    tone: 'danger',
    title: 'Makan sudah diambil pukul 20.51 WIB',
    text: 'Voucher tidak dapat digunakan kembali',
  },
  { tone: 'gold', title: 'Presensi tercatat', text: 'Tidak ada klaim voucher' },
  { tone: 'success', title: 'Presensi tercatat', text: 'Acara ini tidak menyediakan makan' },
  { tone: 'danger', title: 'QR kedaluwarsa', text: 'Minta jamaah menyegarkan layar' },
  { tone: 'danger', title: 'QR tidak dikenali', text: 'Scan ulang kode jamaah' },
]
const result = ref<number | null>(null)
const currentResult = computed(() => (result.value !== null ? results[result.value] : null))
const next = () => (result.value = result.value === null ? 0 : (result.value + 1) % results.length)
</script>
<template>
  <div class="scanner">
    <div class="scanner-bg" />
    <button class="scan-flash" aria-label="Nyalakan senter"><TkIcon name="flash" /></button>
    <div class="scan-event">
      <span>Tafsir Ayat-Ayat Muamalah Kontemporer</span><b>24 Mei · 19.30 WIB</b>
    </div>
    <button
      class="scan-frame"
      :disabled="tk.offline"
      aria-label="Simulasi hasil pemindaian"
      @click="next"
    >
      <i /><i /><i /><i />
      <div>
        <TkIcon name="qr" :size="42" /><span>{{
          tk.offline ? 'Scan nonaktif saat offline' : 'Arahkan QR ke dalam bingkai'
        }}</span>
      </div>
    </button>
    <div class="scanner-hint">
      <TkIcon name="camera" :size="18" /> Ketuk bingkai untuk simulasi hasil berikutnya
    </div>
    <div
      v-if="currentResult"
      :class="['result-sheet', currentResult.tone]"
      role="status"
      aria-live="assertive"
      @click="next"
    >
      <div class="result-icon">
        <TkIcon :name="currentResult.tone === 'danger' ? 'x' : 'check'" :size="30" />
      </div>
      <div>
        <span>HASIL PEMINDAIAN</span>
        <h2>{{ currentResult.title }}</h2>
        <p>{{ currentResult.text }}</p>
        <small
          ><TkIcon name="vibrate" :size="15" /><TkIcon name="volume" :size="15" /> Getar dan suara
          aktif · Ketuk untuk hasil berikutnya</small
        >
      </div>
      <button aria-label="Tutup hasil" @click.stop="result = null"><TkIcon name="x" /></button>
    </div>
  </div>
</template>
