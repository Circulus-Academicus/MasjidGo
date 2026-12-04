<script setup lang="ts">
import { computed, onBeforeUnmount, ref, watch } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import {
  ArrowRight,
  Check,
  Download,
  FileWarning,
  Mail,
  MapPin,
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
const docLoading = ref(false)
const docError = ref(false)
const blobPreviewUrl = ref('')
const blobMimeType = ref('')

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

const resolvedDocUrl = computed(() => row.value?.documentUrl || blobPreviewUrl.value || '')

const fileKind = computed<'image' | 'pdf' | 'unknown'>(() => {
  const ct = (row.value?.documentContentType || blobMimeType.value || '').toLowerCase()
  if (ct === 'application/pdf') return 'pdf'
  if (ct.startsWith('image/')) return 'image'

  const raw = (row.value?.documentExt || row.value?.skDocumentUrl || '').toLowerCase().split('?')[0] ?? ''
  if (raw.endsWith('.pdf')) return 'pdf'
  if (
    raw.endsWith('.jpg') ||
    raw.endsWith('.jpeg') ||
    raw.endsWith('.png') ||
    raw.endsWith('.webp')
  ) {
    return 'image'
  }
  return 'unknown'
})

const revokeBlobUrl = () => {
  if (blobPreviewUrl.value) {
    URL.revokeObjectURL(blobPreviewUrl.value)
    blobPreviewUrl.value = ''
    blobMimeType.value = ''
  }
}

const loadFallbackDocument = async (id: string) => {
  revokeBlobUrl()
  docLoading.value = true
  docError.value = false
  try {
    const token = getStoredAccessToken()
    const res = await fetch(buildApiUrl(`/admin/verifications/${id}/document`), {
      headers: token ? { Authorization: `Bearer ${token}` } : {},
    })
    if (!res.ok) {
      docError.value = true
      return
    }
    const blob = await res.blob()
    blobMimeType.value = blob.type || ''
    blobPreviewUrl.value = URL.createObjectURL(blob)
  } catch {
    docError.value = true
  } finally {
    docLoading.value = false
  }
}

// pindah ke pengajuan lain atau saat data KYC berubah: reset state & muat fallback jika presigned URL belum ada
watch(
  () => [route.params.id, row.value?.id, row.value?.documentUrl, row.value?.skDocumentUrl] as const,
  ([, rowId, docUrl, skPath], oldVal) => {
    if (!oldVal || oldVal[0] !== route.params.id) {
      note.value = ''
      zoom.value = 100
    }
    docError.value = false
    revokeBlobUrl()

    if (rowId && !docUrl && skPath) {
      void loadFallbackDocument(rowId)
    }
  },
  { immediate: true },
)

onBeforeUnmount(() => {
  revokeBlobUrl()
})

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
  if (row.value.documentUrl) {
    window.open(row.value.documentUrl, '_blank', 'noopener,noreferrer')
    return
  }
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
    const ext = row.value.documentExt || ''
    a.download = `SK_Takmir_${row.value.name.replace(/\s+/g, '_')}${ext}`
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
            <button
              aria-label="Perkecil"
              :disabled="fileKind !== 'image' || !resolvedDocUrl || docError"
              @click="zoom = Math.max(50, zoom - 10)"
            >
              <ZoomOut :size="16" />
            </button>
            <button
              type="button"
              class="doc-zoom-reset"
              aria-label="Reset zoom ke 100%"
              :disabled="fileKind !== 'image' || !resolvedDocUrl || docError"
              @click="zoom = 100"
            >
              {{ zoom }}%
            </button>
            <button
              aria-label="Perbesar"
              :disabled="fileKind !== 'image' || !resolvedDocUrl || docError"
              @click="zoom = Math.min(200, zoom + 10)"
            >
              <ZoomIn :size="16" />
            </button>
            <button
              aria-label="Unduh dokumen"
              :disabled="!row.skDocumentUrl && !row.documentUrl"
              @click="download"
            >
              <Download :size="16" />
            </button>
          </div>
        </template>
      </SectionHead>
      <div class="document-preview">
        <div v-if="docLoading" class="document-fallback">
          <p>Memuat pratinjau dokumen SK...</p>
        </div>
        <div v-else-if="!resolvedDocUrl || docError" class="document-fallback">
          <FileWarning :size="28" />
          <strong>{{ docError ? 'Dokumen gagal dimuat' : 'Dokumen belum tersedia' }}</strong>
          <p>
            {{
              docError
                ? 'Pratinjau berkas tidak dapat ditampilkan. Silakan coba unduh berkas asli melalui tombol unduh di kanan atas.'
                : 'Berkas SK Takmir belum diunggah atau tautan dokumen belum tersedia.'
            }}
          </p>
        </div>
        <iframe
          v-else-if="fileKind === 'pdf'"
          :src="resolvedDocUrl"
          class="document-pdf-frame"
          title="Pratinjau Dokumen SK (PDF)"
          @error="docError = true"
        />
        <div v-else-if="fileKind === 'image'" class="document-image-wrap">
          <img
            :src="resolvedDocUrl"
            :alt="`Dokumen SK ${row.name}`"
            class="document-image"
            :style="{ transform: `scale(${zoom / 100})` }"
            @load="docError = false"
            @error="docError = true"
          />
        </div>
        <div v-else class="document-fallback">
          <FileWarning :size="28" />
          <strong>Format berkas tidak didukung untuk pratinjau</strong>
          <p>Silakan klik tombol unduh di kanan atas untuk membuka dokumen asli.</p>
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
