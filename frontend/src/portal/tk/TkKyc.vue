<script setup lang="ts">
import { computed, reactive } from 'vue'
import { useRouter } from 'vue-router'

import { kycForm, notify, tk, type KycStatus } from '../tkStore'
import TkBtn from './TkBtn.vue'
import TkCard from './TkCard.vue'
import TkField from './TkField.vue'
import TkIcon from './TkIcon.vue'
import TkLocked from './TkLocked.vue'
import TkPageTitle from './TkPageTitle.vue'
import type { IconName } from './icons'

const router = useRouter()
const errors = reactive<Record<string, string>>({})
const steps = [
  ['1', 'Profil masjid'],
  ['2', 'Dokumen takmir'],
  ['3', 'Pengaturan QRIS'],
]
const tabs: [KycStatus, string][] = [
  ['wait', 'Menunggu'],
  ['approved', 'Disetujui'],
  ['rejected', 'Ditolak'],
]
const info = computed<{ tone: string; title: string; text: string; icon: IconName }>(() =>
  tk.kycStatus === 'wait'
    ? {
        tone: 'orange',
        title: 'Verifikasi sedang ditinjau',
        text: 'Dokumen Anda sedang diperiksa. Estimasi selesai 1–2 hari kerja.',
        icon: 'clock',
      }
    : tk.kycStatus === 'approved'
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

function submit() {
  Object.keys(errors).forEach((k) => delete errors[k])
  if (!kycForm.owner.trim()) errors.owner = 'Nama pemilik rekening wajib diisi.'
  if (!/^\d{8,20}$/.test(kycForm.account.replace(/\s/g, '')))
    errors.account = 'Nomor rekening harus 8–20 angka.'
  if (!kycForm.dmi.trim()) errors.dmi = 'Nomor DMI wajib diisi.'
  if (Object.keys(errors).length) return
  tk.kycStatus = 'wait'
  notify('Pengajuan verifikasi dikirim. Menunggu peninjauan admin (1–2 hari kerja).')
}
function resubmit() {
  tk.kycStatus = 'wait'
  notify('Pengajuan ulang dikirim. Menunggu peninjauan admin.')
}
</script>

<template>
  <TkPageTitle
    title="Daftar Masjid & KYC"
    subtitle="Lengkapi data untuk mengaktifkan seluruh layanan MasjidGo."
  />
  <p class="demo-note">Simulasi keputusan admin (khusus demo):</p>
  <div class="state-tabs">
    <button
      v-for="t in tabs"
      :key="t[0]"
      :class="{ active: tk.kycStatus === t[0] }"
      @click="tk.kycStatus = t[0]"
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
    <TkBtn v-if="tk.kycStatus === 'rejected'" variant="danger" @click="resubmit"
      >Ajukan ulang</TkBtn
    >
    <TkBtn
      v-if="tk.kycStatus === 'approved'"
      variant="outline"
      icon="arrow"
      @click="router.push('/takmir/donasi')"
      >Buka Kampanye Donasi</TkBtn
    >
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
      <TkField label="Nama pemilik rekening" :error="errors.owner"
        ><input v-model="kycForm.owner"
      /></TkField>
      <TkField label="Bank"
        ><select v-model="kycForm.bank">
          <option>Bank Syariah Indonesia</option>
          <option>Bank Mandiri</option>
          <option>Bank BCA</option>
          <option>Bank BRI</option>
        </select></TkField
      >
      <TkField label="Nomor rekening" :error="errors.account"
        ><input v-model="kycForm.account" inputmode="numeric"
      /></TkField>
      <TkField label="Nomor DMI" :error="errors.dmi"><input v-model="kycForm.dmi" /></TkField>
    </div>
    <TkBtn icon="arrow" @click="submit">Simpan dan ajukan verifikasi</TkBtn>
  </TkCard>
  <TkLocked
    v-if="tk.kycStatus !== 'approved'"
    text="Fitur donasi aktif setelah masjid terverifikasi."
    cta="Lihat status KYC"
  />
</template>
