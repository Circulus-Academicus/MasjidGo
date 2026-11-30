<script setup lang="ts">
import { computed, ref } from 'vue'
import TkIcon from './TkIcon.vue'
import TkCard from './TkCard.vue'
import TkBtn from './TkBtn.vue'
import TkLocked from './TkLocked.vue'
import TkPageTitle from './TkPageTitle.vue'
import type { IconName } from './icons'

const status = ref<'wait' | 'approved' | 'rejected'>('wait')
const info = computed<{ tone: string; title: string; text: string; icon: IconName }>(() =>
  status.value === 'wait'
    ? {
        tone: 'orange',
        title: 'Verifikasi sedang ditinjau',
        text: 'Dokumen Anda sedang diperiksa. Estimasi selesai 1–2 hari kerja.',
        icon: 'clock',
      }
    : status.value === 'approved'
      ? {
          tone: 'green',
          title: 'Masjid telah terverifikasi',
          text: 'Semua fitur donasi dan QRIS sudah dapat digunakan.',
          icon: 'check',
        }
      : {
          tone: 'red',
          title: 'Dokumen perlu diajukan ulang',
          text: 'Alasan: Nama pengurus pada SK tidak terlihat jelas.',
          icon: 'alert',
        },
)
const steps = [
  ['1', 'Profil masjid'],
  ['2', 'Dokumen takmir'],
  ['3', 'Pengaturan QRIS'],
]
const tabs = [
  ['wait', 'Menunggu'],
  ['approved', 'Disetujui'],
  ['rejected', 'Ditolak'],
] as const
</script>
<template>
  <TkPageTitle
    title="Daftar Masjid & KYC"
    subtitle="Lengkapi data untuk mengaktifkan seluruh layanan MasjidGo."
  />
  <div class="state-tabs">
    <button
      v-for="t in tabs"
      :key="t[0]"
      :class="{ active: status === t[0] }"
      @click="status = t[0]"
    >
      {{ t[1] }}
    </button>
  </div>
  <div :class="['status-banner', info.tone]">
    <TkIcon :name="info.icon" />
    <div>
      <b>{{ info.title }}</b
      ><span>{{ info.text }}</span>
    </div>
    <TkBtn v-if="status === 'rejected'" variant="danger">Ajukan ulang</TkBtn>
  </div>
  <TkCard>
    <div class="stepper">
      <div v-for="(s, i) in steps" :key="s[0]" :class="['step', i < 2 ? 'done' : 'current']">
        <div class="step-dot">
          <TkIcon v-if="i < 2" name="check" :size="16" /><template v-else>{{ s[0] }}</template>
        </div>
        <span>{{ s[1] }}</span>
      </div>
    </div>
    <div class="form-section">
      <div class="icon-round"><TkIcon name="qr" /></div>
      <div>
        <h2>Pengaturan QRIS</h2>
        <p>Rekening pencairan dana donasi</p>
      </div>
    </div>
    <div class="form-grid">
      <label>Nama pemilik rekening<input value="Takmir Masjid Agung Surakarta" /></label>
      <label
        >Bank<select>
          <option>Bank Syariah Indonesia</option>
        </select></label
      >
      <label>Nomor rekening<input value="7123456789" /></label>
      <label>Nomor DMI<input value="DMI-33.72.0012" /></label>
    </div>
    <TkBtn icon="arrow">Simpan dan ajukan verifikasi</TkBtn>
  </TkCard>
  <TkLocked
    v-if="status !== 'approved'"
    text="Fitur donasi aktif setelah masjid terverifikasi."
    cta="Lihat status KYC"
  />
</template>
