<script setup lang="ts">
import { ref, onMounted, watch } from 'vue'
import { useRoute } from 'vue-router'
import {
  ShieldCheck,
  ShieldAlert,
  FileText,
  CheckCircle2,
  XCircle,
  ExternalLink,
  Building,
  Mail,
  Bell,
} from 'lucide-vue-next'
import AdminLayout from '@/layouts/AdminLayout.vue'
import { adminService } from '@/services/adminService'
import { ApiClientError } from '@/services/api'
import type { MosqueVerification } from '@/types'

const route = useRoute()

const verifications = ref<MosqueVerification[]>([])
const activeReview = ref<MosqueVerification | null>(null)
const isLoading = ref(true)

const rejectionNote = ref('')
const isProcessing = ref(false)

async function loadQueue() {
  try {
    isLoading.value = true
    const list = await adminService.listKycQueue()
    const safeList = Array.isArray(list) ? list : []
    verifications.value = safeList

    // Check if review query param is set
    const reviewId = route.query.review as string
    if (reviewId) {
      const match = safeList.find((v) => v.id === reviewId)
      if (match) {
        selectReview(match)
      }
    } else if (safeList.length > 0 && safeList[0]) {
      selectReview(safeList[0])
    }
  } catch (err) {
    console.warn(err)
  } finally {
    isLoading.value = false
  }
}

function selectReview(item: MosqueVerification) {
  activeReview.value = item
  rejectionNote.value = ''
}

function getDocumentDisplayUrl(url?: string): string {
  if (!url) return ''
  if (url.startsWith('http://') || url.startsWith('https://') || url.startsWith('data:') || url.startsWith('blob:')) {
    return url
  }
  const clean = url.replace(/^\/+/, '')
  if (!clean.startsWith('uploads/')) {
    return '/uploads/' + clean
  }
  return '/' + clean
}

async function handleApprove() {
  if (!activeReview.value) return
  if (!confirm(`Konfirmasi menyetujui verifikasi masjid "${activeReview.value.mosque?.name}"?`)) return

  try {
    isProcessing.value = true
    await adminService.approveMosque(activeReview.value.mosque_id)
    alert('Masjid berhasil diverifikasi! Notifikasi In-App dan Email telah dikirimkan ke takmir.')
    await loadQueue()
  } catch (err: unknown) {
    if (err instanceof ApiClientError) {
      alert(err.message)
    } else {
      alert('Gagal menyetujui verifikasi.')
    }
  } finally {
    isProcessing.value = false
  }
}

async function handleReject() {
  if (!activeReview.value) return
  if (!rejectionNote.value.trim()) {
    alert('Silakan tuliskan alasan penolakan pada kolom catatan.')
    return
  }

  try {
    isProcessing.value = true
    await adminService.rejectVerification(activeReview.value.id, rejectionNote.value.trim())
    alert('Pengajuan verifikasi telah ditolak. Alasan penolakan dikirim via Notifikasi In-App dan Email.')
    await loadQueue()
  } catch (err: unknown) {
    if (err instanceof ApiClientError) {
      alert(err.message)
    } else {
      alert('Gagal menolak verifikasi.')
    }
  } finally {
    isProcessing.value = false
  }
}

onMounted(() => {
  loadQueue()
})

watch(
  () => route.query.review,
  (val) => {
    if (val && verifications.value.length > 0) {
      const match = verifications.value.find((v) => v.id === val)
      if (match) selectReview(match)
    }
  }
)
</script>

<template>
  <AdminLayout>
    <div class="space-y-6">
      <div class="flex items-center justify-between pb-4 border-b border-line">
        <div>
          <h2 class="text-xl font-black text-content-primary">Verifikasi KYC Legalitas Masjid</h2>
          <p class="text-xs text-content-secondary mt-0.5">
            Tinjauan berkas SK Takmir dan validasi nomor registrasi Dewan Masjid Indonesia (DMI).
          </p>
        </div>

        <span class="px-3 py-1 rounded-full bg-amber-50 border border-amber-200 text-amber-900 font-bold text-xs tabular-nums">
          {{ verifications.filter(v => v.status === 'submitted').length }} Menunggu Keputusan
        </span>
      </div>

      <!-- Split-Screen Review Layout -->
      <div class="grid grid-cols-1 lg:grid-cols-12 gap-6 items-start">
        <!-- Kolom Kiri (6 Cols): Pratinjau Dokumen SK Takmir -->
        <div class="lg:col-span-6 bg-surface border border-line rounded-2xl overflow-hidden shadow-card flex flex-col h-[750px]">
          <div class="p-4 border-b border-line bg-slate-50 flex items-center justify-between">
            <div class="flex items-center gap-2">
              <FileText class="w-4 h-4 text-primary-700" />
              <h3 class="text-xs font-bold uppercase tracking-wider text-content-primary">
                Dokumen SK Takmir Pengurus
              </h3>
            </div>
            <a
              v-if="activeReview?.sk_document_url"
              :href="getDocumentDisplayUrl(activeReview.sk_document_url)"
              target="_blank"
              class="text-xs font-semibold text-primary-700 hover:underline flex items-center gap-1"
            >
              <span>Buka Layar Penuh</span>
              <ExternalLink class="w-3.5 h-3.5" />
            </a>
          </div>

          <!-- Document Frame -->
          <div class="flex-1 bg-slate-100 p-2 flex items-center justify-center overflow-auto">
            <div v-if="!activeReview" class="text-center text-xs text-content-muted p-8">
              Pilih permohonan verifikasi dari daftar untuk melihat dokumen.
            </div>

            <iframe
              v-else-if="activeReview.sk_document_url?.includes('.pdf') || activeReview.sk_document_url?.startsWith('data:application/pdf')"
              :src="getDocumentDisplayUrl(activeReview.sk_document_url)"
              class="w-full h-full border-0 rounded bg-white"
              title="Dokumen SK Takmir"
            ></iframe>

            <img
              v-else-if="activeReview.sk_document_url"
              :src="getDocumentDisplayUrl(activeReview.sk_document_url)"
              alt="Dokumen SK Takmir"
              class="max-w-full max-h-full object-contain rounded bg-white shadow-sm"
            />

            <div v-else class="text-center text-xs text-content-muted p-8">
              Takmir belum melampirkan berkas fisik SK kepengurusan.
            </div>
          </div>
        </div>

        <!-- Kolom Kanan (6 Cols): Metadata Masjid & Form Persetujuan -->
        <div class="lg:col-span-6 space-y-4">
          <!-- Metadata Card -->
          <div class="bg-surface border border-line rounded-2xl p-5 shadow-card space-y-4">
            <div class="pb-3 border-b border-line flex items-center justify-between">
              <h3 class="text-xs font-bold uppercase tracking-wider text-content-primary">
                Metadata Pengajuan Masjid
              </h3>
              <span
                v-if="activeReview"
                :class="[
                  'px-2.5 py-0.5 rounded text-[10px] font-bold uppercase',
                  activeReview.status === 'approved'
                    ? 'bg-emerald-100 text-emerald-800'
                    : activeReview.status === 'rejected'
                    ? 'bg-red-100 text-red-800'
                    : 'bg-amber-100 text-amber-900',
                ]"
              >
                {{ activeReview.status }}
              </span>
            </div>

            <div v-if="activeReview" class="space-y-3 text-xs">
              <div>
                <span class="text-content-secondary block text-[11px]">Nama Masjid</span>
                <span class="font-bold text-base text-content-primary">{{ activeReview.mosque?.name }}</span>
              </div>

              <div>
                <span class="text-content-secondary block text-[11px]">Alamat Lengkap</span>
                <span class="text-content-primary leading-relaxed">{{ activeReview.mosque?.address }}</span>
              </div>

              <div class="grid grid-cols-2 gap-3 pt-2 border-t border-line">
                <div>
                  <span class="text-content-secondary block text-[11px]">Nomor Registrasi DMI</span>
                  <span class="font-bold text-content-primary font-mono tabular-nums">
                    {{ activeReview.dmi_number || '-' }}
                  </span>
                </div>

                <div>
                  <span class="text-content-secondary block text-[11px]">ID Referensi QRIS (NMID)</span>
                  <span class="font-bold text-content-primary font-mono tabular-nums">
                    {{ activeReview.mosque?.qris_ref || '-' }}
                  </span>
                </div>
              </div>

              <!-- Rejection Reason Textarea -->
              <div class="pt-3 border-t border-line">
                <label class="block text-xs font-semibold text-content-secondary mb-1">
                  Catatan / Alasan Penolakan (Bila Ditolak)
                </label>
                <textarea
                  v-model="rejectionNote"
                  rows="3"
                  placeholder="Contoh: Dokumen SK takmir telah kedaluwarsa atau cap basah DMI tidak terbaca jelas..."
                  class="w-full p-2.5 text-xs border border-line rounded-xl focus:border-primary-600 focus:outline-none bg-page"
                ></textarea>
              </div>

              <!-- Notice Info: In-App & Email -->
              <div class="p-3 bg-slate-50 border border-line rounded-xl text-[11px] text-content-secondary flex items-start gap-2">
                <div class="flex gap-1 shrink-0 mt-0.5 text-primary-700">
                  <Bell class="w-3.5 h-3.5" />
                  <Mail class="w-3.5 h-3.5" />
                </div>
                <span>
                  Keputusan persetujuan atau penolakan akan dikirim secara otomatis melalui <strong>Notifikasi In-App</strong> dan <strong>Email resmi takmir</strong>.
                </span>
              </div>

              <!-- Decision Buttons -->
              <div class="pt-2 flex items-center justify-end gap-3">
                <button
                  type="button"
                  @click="handleReject"
                  :disabled="isProcessing"
                  class="px-4 py-2.5 border border-red-200 bg-red-50 hover:bg-red-100 text-semantic-danger font-bold text-xs rounded-xl transition flex items-center gap-1.5 disabled:opacity-50"
                >
                  <XCircle class="w-4 h-4" />
                  <span>Tolak Pengajuan</span>
                </button>

                <button
                  type="button"
                  @click="handleApprove"
                  :disabled="isProcessing"
                  class="px-6 py-2.5 bg-primary-700 hover:bg-primary-800 text-white font-bold text-xs rounded-xl shadow-md transition flex items-center gap-1.5 disabled:opacity-50"
                >
                  <CheckCircle2 class="w-4 h-4" />
                  <span>Setujui & Verifikasi Masjid</span>
                </button>
              </div>
            </div>

            <div v-else class="text-center py-10 text-xs text-content-muted">
              Pilih masjid dari daftar antrean.
            </div>
          </div>

          <!-- Queue List Selection Cards -->
          <div class="bg-surface border border-line rounded-2xl p-4 shadow-card">
            <h4 class="text-xs font-bold uppercase tracking-wider text-content-secondary mb-3">
              Daftar Antrean Lainnya
            </h4>
            <div class="space-y-2 max-h-56 overflow-y-auto">
              <button
                v-for="v in verifications"
                :key="v.id"
                type="button"
                @click="selectReview(v)"
                :class="[
                  'w-full p-2.5 rounded-xl border text-left text-xs transition flex items-center justify-between',
                  activeReview?.id === v.id
                    ? 'bg-primary-50 border-primary-500 font-bold text-primary-900'
                    : 'bg-page border-line text-content-primary hover:bg-slate-100',
                ]"
              >
                <div class="truncate pr-2">
                  <p class="truncate">{{ v.mosque?.name }}</p>
                  <span class="text-[10px] text-content-muted font-normal">DMI: {{ v.dmi_number || '-' }}</span>
                </div>
                <span class="text-[10px] uppercase font-bold px-1.5 py-0.5 rounded bg-slate-200">
                  {{ v.status }}
                </span>
              </button>
            </div>
          </div>
        </div>
      </div>
    </div>
  </AdminLayout>
</template>
