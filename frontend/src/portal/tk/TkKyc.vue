<script setup lang="ts">
import { computed, reactive, ref } from 'vue'
import { useRouter } from 'vue-router'

import { usePortalIdentity } from '../identity'
import { kycForm, notify, submitKyc, tk } from '../tkStore'
import TkBtn from './TkBtn.vue'
import TkCard from './TkCard.vue'
import TkField from './TkField.vue'
import TkIcon from './TkIcon.vue'
import TkLocked from './TkLocked.vue'
import TkPageTitle from './TkPageTitle.vue'
import type { IconName } from './icons'

const router = useRouter()
const me = usePortalIdentity()
const errors = reactive<Record<string, string>>({})
const skFile = ref<File | null>(null)
const saving = ref(false)

const steps = [
  ['1', 'Profil masjid'],
  ['2', 'Dokumen takmir'],
  ['3', 'Pengaturan QRIS'],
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
          text: tk.kycNote ? `Alasan: ${tk.kycNote}` : 'Silakan periksa kembali dokumen SK Takmir dan ajukan ulang.',
          icon: 'alert',
        },
)

function onFileChange(ev: Event) {
  skFile.value = (ev.target as HTMLInputElement).files?.[0] ?? null
}

async function submit() {
  Object.keys(errors).forEach((k) => delete errors[k])
  if (!kycForm.dmi.trim()) errors.dmi = 'Nomor DMI wajib diisi.'
  if (!skFile.value && !tk.skDocumentUrl) {
    errors.file = 'Berkas SK Takmir (PDF/JPG/PNG) wajib diunggah.'
  }
  if (Object.keys(errors).length || saving.value) return

  saving.value = true
  const res = await submitKyc({
    dmiNumber: kycForm.dmi.trim(),
    file: skFile.value,
  })
  saving.value = false

  if (!res.ok) {
    errors.dmi = res.message || 'Gagal mengirim pengajuan verifikasi.'
    return
  }
  skFile.value = null
  notify('Pengajuan verifikasi dikirim. Menunggu peninjauan admin (1–2 hari kerja).')
}
</script>

<template>
  <TkPageTitle
    title="Daftar Masjid & KYC"
    subtitle="Lengkapi data untuk mengaktifkan seluruh layanan MasjidGo."
  />

  <div :class="['status-banner', info.tone]">
    <TkIcon :name="info.icon" />
    <div>
      <b>{{ info.title }}</b
      ><span>{{ info.text }}</span>
    </div>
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
      <div
        v-for="(s, i) in steps"
        :key="s[0]"
        :class="['step', tk.kycStatus === 'approved' || i < 2 ? 'done' : 'current']"
      >
        <div class="step-dot">
          <TkIcon v-if="tk.kycStatus === 'approved' || i < 2" name="check" :size="16" />
          <template v-else>{{ s[0] }}</template>
        </div>
        <span>{{ s[1] }}</span>
      </div>
    </div>
    <div class="form-section">
      <div class="icon-round"><TkIcon name="qr" /></div>
      <div>
        <h2>Verifikasi Masjid &amp; Dokumen SK</h2>
        <p>{{ me.mosqueName.value }} · {{ tk.mosqueAddress || 'Alamat belum tersedia' }}</p>
      </div>
    </div>
    <div class="form-grid">
      <TkField label="Nomor DMI" :error="errors.dmi">
        <input v-model="kycForm.dmi" placeholder="Contoh: DMI-33.72.0012" />
      </TkField>
      <TkField label="Dokumen SK Takmir (PDF/JPG/PNG)" :error="errors.file">
        <input type="file" accept=".pdf,.jpg,.jpeg,.png" @change="onFileChange" />
      </TkField>
    </div>
    <TkBtn icon="arrow" :disabled="saving" @click="submit">
      {{ saving ? 'Mengirim…' : 'Simpan dan ajukan verifikasi' }}
    </TkBtn>
  </TkCard>

  <TkLocked
    v-if="tk.kycStatus !== 'approved'"
    text="Fitur donasi aktif setelah masjid terverifikasi."
    cta="Lihat status KYC"
  />
</template>
