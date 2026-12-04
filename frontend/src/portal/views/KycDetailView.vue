<script setup lang="ts">
import { computed, ref, watch } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import {
  ArrowRight,
  Check,
  Download,
  Mail,
  MapPin,
  Mosque,
  ShieldCheck,
  X,
  ZoomIn,
  ZoomOut,
} from '@lucide/vue'
import { buildApiUrl, getStoredAccessToken } from '@/services/apiClient'
import PageTitle from '../components/PageTitle.vue'
import UiCard from '../components/UiCard.vue'
import UiBadge from '../components/UiBadge.vue'
import UiButton from '../components/UiButton.vue'
import SectionHead from '../components/SectionHead.vue'
import AuditTrail from '../components/AuditTrail.vue'
import { admin, notify, ui } from '../store'

const route = useRoute()
const router = useRouter()
const zoom = ref(100)
const note = ref('')
const row = computed(() => admin.kyc.find((r) => r.id === route.params.id))
const decided = computed(() => (row.value && row.value.status !== 'Menunggu' ? row.value : null))
const details = computed(() =>
  row.value
    ? [
        ['Nama Masjid', row.value.name],
        ['Kota', row.value.city],
        ['Alamat', row.value.address],
        ['Nomor Registrasi DMI', row.value.dmi],
        ['Nama Ketua Takmir', row.value.chair],
        ['Email Ketua Takmir', row.value.email],
      ]
    : [],
)
// pindah ke pengajuan lain: kosongkan catatan dan zoom
watch(
  () => route.params.id,
  () => {
    note.value = ''
    zoom.value = 100
  },
)
const openReject = () => {
  if (!row.value) return
  ui.reason = note.value
  ui.dialog = { type: 'reject-kyc', data: { id: row.value.id } }
}
const openApprove = () => {
  if (!row.value) return
  ui.dialog = { type: 'approve-kyc', data: { id: row.value.id, name: row.value.name } }
}
const download = async () => {
  if (!row.value) return
  try {
    const token = getStoredAccessToken()
    const res = await fetch(buildApiUrl(`/admin/verifications/${row.value.id}/document`), {
      headers: token ? { Authorization: `Bearer ${token}` } : {},
    })
    if (!res.ok) {
      notify('Dokumen KYC belum tersedia untuk diunduh.', 'Gagal')
      return
    }
    const blob = await res.blob()
    const url = URL.createObjectURL(blob)
    const a = document.createElement('a')
    a.href = url
    a.download = `SK_Takmir_${row.value.name.replace(/\s+/g, '_')}`
    a.click()
    URL.revokeObjectURL(url)
  } catch {
    notify('Gagal mengunduh dokumen dari server.', 'Gagal')
  }
}
// lanjut ke pengajuan "Menunggu" berikutnya; bila sudah habis kembali ke daftar
const next = () => {
  const target = admin.kyc.find((r) => r.status === 'Menunggu' && r.id !== row.value?.id)
  if (target) router.push('/admin/kyc/' + target.id)
  else {
    notify('Antrean KYC sudah kosong.', 'Selesai')
    router.push('/admin/kyc')
  }
}
</script>
<template>
  <PageTitle
    title="Tinjau Dokumen KYC"
    :description="row ? `${row.id} · Diajukan ${row.date}` : 'Pengajuan tidak ditemukan'"
    back
    @back="router.push('/admin/kyc')"
  >
    <template #action>
      <UiBadge v-if="decided" :tone="decided.status === 'Disetujui' ? 'green' : 'red'">{{
        decided.status
      }}</UiBadge>
      <UiBadge v-else-if="row" tone="orange">Menunggu keputusan</UiBadge>
    </template>
  </PageTitle>
  <UiCard v-if="!row">
    <p>Pengajuan KYC dengan ID ini tidak ada di daftar.</p>
    <UiButton @click="router.push('/admin/kyc')">Kembali ke daftar KYC</UiButton>
  </UiCard>
  <div v-else class="kyc-detail">
    <UiCard class="document-card">
      <SectionHead
        title="Pratinjau Dokumen SK"
        :subtitle="row.skDocumentUrl || 'Belum ada berkas'"
      >
        <template #action>
          <div class="doc-tools">
            <button aria-label="Perkecil" @click="zoom = Math.max(80, zoom - 10)">
              <ZoomOut :size="16" />
            </button>
            <span>{{ zoom }}%</span>
            <button aria-label="Perbesar" @click="zoom = Math.min(130, zoom + 10)">
              <ZoomIn :size="16" />
            </button>
            <button aria-label="Unduh dokumen" @click="download"><Download :size="16" /></button>
          </div>
        </template>
      </SectionHead>
      <div class="document-preview">
        <div class="document-paper" :style="{ transform: `scale(${zoom / 100})` }">
          <div class="doc-letterhead">
            <div class="doc-seal"><Mosque :size="24" /></div>
            <div>
              <strong>DEWAN KEMAKMURAN MASJID</strong><span>{{ row.name.toUpperCase() }}</span
              ><small>{{ row.address }}, {{ row.city }}</small>
            </div>
          </div>
          <div class="doc-rule" />
          <h3>SURAT KEPUTUSAN TAKMIR</h3>
          <p>Nomor DMI: {{ row.dmi }}</p>
          <div class="fake-lines">
            <span
              v-for="(n, i) in [94, 88, 96, 72, 90, 84, 92, 60]"
              :key="i"
              :style="{ width: n + '%' }"
            />
          </div>
          <div class="signature">
            <span>{{ row.city }}, {{ row.date }}</span>
            <div />
            <strong>{{ row.chair }}</strong>
          </div>
        </div>
      </div>
    </UiCard>
    <div class="detail-side">
      <UiCard>
        <SectionHead title="Data Masjid" subtitle="Pastikan data sesuai dengan dokumen" />
        <div class="detail-list">
          <div v-for="d in details" :key="d[0]">
            <span>{{ d[0] }}</span
            ><strong>{{ d[1] }}</strong>
          </div>
          <div>
            <span>Titik peta</span
            ><a><MapPin :size="14" /> {{ row.lat ?? '-' }}, {{ row.lng ?? '-' }}</a>
          </div>
          <div>
            <span>ID Referensi QRIS Masjid</span
            ><strong class="mono">{{ row.qrisRef || '-' }}</strong>
          </div>
          <div class="mini-map" role="img" :aria-label="`Peta lokasi ${row.name}`">
            <svg viewBox="0 0 300 90" preserveAspectRatio="none" aria-hidden="true">
              <path d="M0 60 L90 50 L140 70 L220 30 L300 45" />
              <path d="M60 0 L80 90" />
              <path d="M190 0 L170 90" />
            </svg>
            <span class="map-pin"><MapPin :size="22" /></span>
          </div>
        </div>
      </UiCard>
      <UiCard>
        <SectionHead title="Catatan Verifikasi" subtitle="Wajib diisi jika pengajuan ditolak" />
        <textarea
          v-model="note"
          class="input textarea verification-note"
          placeholder="Tulis Catatan Verifikasi / Alasan Penolakan..."
          :disabled="!!decided"
        />
        <div class="notification-note">
          <Mail :size="16" /> Hasil evaluasi akan dikirim melalui Notifikasi In-App &amp; Email
          Takmir
        </div>
        <div v-if="decided" class="trail-stack" style="margin-top: 12px">
          <AuditTrail
            :title="decided.status"
            actor="Admin Peninjau"
            :time="decided.decidedAt ?? ''"
            :text="
              decided.status === 'Disetujui'
                ? 'Pengajuan KYC disetujui'
                : `Alasan: ${decided.note || '-'}`
            "
          />
        </div>
      </UiCard>
    </div>
  </div>
  <div v-if="row" class="sticky-actions">
    <div>
      <ShieldCheck :size="18" /><span>{{
        decided
          ? 'Keputusan sudah tercatat.'
          : 'Pastikan dokumen dan data masjid telah sesuai sebelum mengambil keputusan.'
      }}</span>
    </div>
    <div>
      <UiButton v-if="decided" @click="next"
        ><template #icon><ArrowRight :size="17" /></template>Lanjut ke antrean berikutnya</UiButton
      >
      <template v-else>
        <UiButton variant="danger" @click="openReject"
          ><template #icon><X :size="17" /></template>Tolak Pengajuan</UiButton
        >
        <UiButton @click="openApprove"
          ><template #icon><Check :size="17" /></template>Setujui &amp; Verifikasi Masjid</UiButton
        >
      </template>
    </div>
  </div>
</template>
