<script setup lang="ts">
import { ref } from 'vue'
import { useRouter } from 'vue-router'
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
import PageTitle from '../components/PageTitle.vue'
import UiCard from '../components/UiCard.vue'
import UiBadge from '../components/UiBadge.vue'
import UiButton from '../components/UiButton.vue'
import SectionHead from '../components/SectionHead.vue'
import AuditTrail from '../components/AuditTrail.vue'
import { ui } from '../store'

const router = useRouter()
const zoom = ref(100)
const note = ref('')
const details = [
  ['Nama Masjid', 'Masjid Agung Surakarta'],
  ['Kota', 'Surakarta'],
  ['Alamat', 'Jl. Masjid Agung No. 1, Kauman'],
  ['Nomor Registrasi DMI', 'DMI-3372-0198'],
  ['Nama Ketua Takmir', 'H. Ahmad Fauzi'],
  ['Email Ketua Takmir', 'ahmad.fauzi@masjidagung.id'],
]
const openReject = () => {
  ui.reason = note.value
  ui.dialog = { type: 'reject-kyc' }
}
const next = () => {
  ui.decided = null
  router.push('/admin/kyc')
}
</script>
<template>
  <PageTitle
    title="Tinjau Dokumen KYC"
    description="KYC-2401 · Diajukan 18 Juni 2025"
    back
    @back="router.push('/admin/kyc')"
  >
    <template #action>
      <UiBadge v-if="ui.decided" :tone="ui.decided.type === 'approved' ? 'green' : 'red'">{{
        ui.decided.type === 'approved' ? 'Disetujui' : 'Ditolak'
      }}</UiBadge>
      <UiBadge v-else tone="orange">Menunggu keputusan</UiBadge>
    </template>
  </PageTitle>
  <div class="kyc-detail">
    <UiCard class="document-card">
      <SectionHead title="Pratinjau Dokumen PDF" subtitle="SK_Takmir_Masjid.pdf · 2,4 MB">
        <template #action>
          <div class="doc-tools">
            <button aria-label="Perkecil" @click="zoom = Math.max(80, zoom - 10)">
              <ZoomOut :size="16" />
            </button>
            <span>{{ zoom }}%</span>
            <button aria-label="Perbesar" @click="zoom = Math.min(130, zoom + 10)">
              <ZoomIn :size="16" />
            </button>
            <button aria-label="Unduh dokumen"><Download :size="16" /></button>
          </div>
        </template>
      </SectionHead>
      <div class="document-preview">
        <div class="document-paper" :style="{ transform: `scale(${zoom / 100})` }">
          <div class="doc-letterhead">
            <div class="doc-seal"><Mosque :size="24" /></div>
            <div>
              <strong>DEWAN KEMAKMURAN MASJID</strong><span>MASJID AGUNG SURAKARTA</span
              ><small>Jl. Masjid Agung No. 1, Surakarta</small>
            </div>
          </div>
          <div class="doc-rule" />
          <h3>SURAT KEPUTUSAN TAKMIR</h3>
          <p>Nomor: 018/DKM-MAS/VI/2025</p>
          <div class="fake-lines">
            <span
              v-for="(n, i) in [94, 88, 96, 72, 90, 84, 92, 60]"
              :key="i"
              :style="{ width: n + '%' }"
            />
          </div>
          <div class="signature">
            <span>Surakarta, 12 Juni 2025</span>
            <div />
            <strong>H. Ahmad Fauzi</strong>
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
            <span>Titik peta</span><a><MapPin :size="14" /> -7.5755, 110.8268</a>
          </div>
          <div>
            <span>ID Referensi QRIS Masjid</span><strong class="mono">QRIS-MAS-3372-0198</strong>
          </div>
          <div class="mini-map" role="img" aria-label="Peta lokasi Masjid Agung Surakarta">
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
          :disabled="!!ui.decided"
        />
        <div class="notification-note">
          <Mail :size="16" /> Hasil evaluasi akan dikirim melalui Notifikasi In-App &amp; Email
          Takmir
        </div>
        <div v-if="ui.decided" class="trail-stack" style="margin-top: 12px">
          <AuditTrail
            :title="ui.decided.type === 'approved' ? 'Disetujui' : 'Ditolak'"
            actor="Fajar Ramadhan (Peninjau)"
            :time="ui.decided.time"
            :text="
              ui.decided.type === 'approved'
                ? 'Pengajuan KYC disetujui'
                : `Alasan: ${ui.decided.reason || '-'}`
            "
          />
        </div>
      </UiCard>
    </div>
  </div>
  <div class="sticky-actions">
    <div>
      <ShieldCheck :size="18" /><span>{{
        ui.decided
          ? 'Keputusan sudah tercatat.'
          : 'Pastikan dokumen dan data masjid telah sesuai sebelum mengambil keputusan.'
      }}</span>
    </div>
    <div>
      <UiButton v-if="ui.decided" @click="next"
        ><template #icon><ArrowRight :size="17" /></template>Lanjut ke antrean berikutnya</UiButton
      >
      <template v-else>
        <UiButton variant="danger" @click="openReject"
          ><template #icon><X :size="17" /></template>Tolak Pengajuan</UiButton
        >
        <UiButton @click="ui.dialog = { type: 'approve-kyc' }"
          ><template #icon><Check :size="17" /></template>Setujui &amp; Verifikasi Masjid</UiButton
        >
      </template>
    </div>
  </div>
</template>
