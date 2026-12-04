<script setup lang="ts">
import { computed, ref } from 'vue'

import {
  events,
  jumatPrograms,
  scanCheckinToken,
  scanRedeemToken,
  tk,
} from '../tkStore'
import { fmtDate } from './format'
import TkBtn from './TkBtn.vue'
import TkIcon from './TkIcon.vue'

type ScanResult = {
  tone: 'success' | 'danger'
  title: string
  text: string
}

const mode = ref<'checkin' | 'redeem'>('checkin')
const token = ref('')
const busy = ref(false)
const currentResult = ref<ScanResult | null>(null)

const activeEvent = computed(() => events.find((e) => e.status === 'Terbit') ?? events[0])
const activeJumat = computed(
  () => jumatPrograms.find((p) => p.status === 'Berjalan') ?? jumatPrograms[0],
)

const bannerTitle = computed(() =>
  mode.value === 'checkin'
    ? (activeEvent.value?.title ?? 'Scanner Presensi Kajian')
    : (activeJumat.value?.title ?? 'Scanner Voucher Jumat Berkah'),
)

const bannerSub = computed(() => {
  if (mode.value === 'checkin') {
    return activeEvent.value
      ? `${fmtDate(activeEvent.value.dateISO)} · ${activeEvent.value.time.replace(':', '.')} WIB`
      : 'Belum ada kajian terbit'
  }
  return activeJumat.value
    ? `${fmtDate(activeJumat.value.dateISO)} · ${activeJumat.value.claimed}/${activeJumat.value.quota} porsi`
    : 'Belum ada program Jumat Berkah'
})

async function submitScan() {
  const value = token.value.trim()
  if (!value || tk.offline || busy.value) return
  busy.value = true
  currentResult.value = null

  const res =
    mode.value === 'checkin' ? await scanCheckinToken(value) : await scanRedeemToken(value)
  busy.value = false

  if (res.ok) {
    currentResult.value = {
      tone: 'success',
      title: `Sah: ${res.data.user_name || 'Jamaah'}`,
      text: res.data.message || 'Berhasil dipindai.',
    }
    token.value = ''
  } else {
    currentResult.value = {
      tone: 'danger',
      title: 'Gagal memindai QR',
      text: res.message || 'QR tidak valid atau sudah digunakan.',
    }
  }
}
</script>

<template>
  <div class="scanner">
    <div class="scanner-bg" />
    <div class="scan-event">
      <span>{{ bannerTitle }}</span>
      <b>{{ bannerSub }}</b>
    </div>

    <div class="scan-controls" style="position: relative; z-index: 2; display: grid; gap: 12px; width: min(420px, 90vw); margin-top: 16px;">
      <div class="state-tabs" style="justify-content: center;">
        <button :class="{ active: mode === 'checkin' }" @click="mode = 'checkin'">
          Tiket Kajian
        </button>
        <button :class="{ active: mode === 'redeem' }" @click="mode = 'redeem'">
          Jumat Berkah
        </button>
      </div>

      <div class="scan-frame" style="pointer-events: none;">
        <i /><i /><i /><i />
        <div>
          <TkIcon name="qr" :size="42" />
          <span>{{
            tk.offline ? 'Scan nonaktif saat offline' : 'Masukkan / pindai token QR jamaah'
          }}</span>
        </div>
      </div>

      <form style="display: flex; gap: 8px;" @submit.prevent="submitScan">
        <input
          v-model="token"
          type="text"
          :disabled="tk.offline || busy"
          placeholder="Tempel token QR dinamis jamaah..."
          aria-label="Token QR"
          style="flex: 1; padding: 10px 12px; border-radius: 10px; border: 1px solid rgba(255,255,255,0.2); background: rgba(15,23,42,0.8); color: #fff;"
        />
        <TkBtn type="submit" icon="scan" :disabled="tk.offline || busy || !token.trim()">
          {{ busy ? 'Memproses...' : 'Verifikasi' }}
        </TkBtn>
      </form>
    </div>

    <div
      v-if="currentResult"
      :class="['result-sheet', currentResult.tone]"
      role="status"
      aria-live="assertive"
    >
      <div class="result-icon">
        <TkIcon :name="currentResult.tone === 'danger' ? 'x' : 'check'" :size="30" />
      </div>
      <div>
        <span>HASIL PEMINDAIAN</span>
        <h2>{{ currentResult.title }}</h2>
        <p>{{ currentResult.text }}</p>
      </div>
      <button aria-label="Tutup hasil" @click="currentResult = null"><TkIcon name="x" /></button>
    </div>
  </div>
</template>
