<script setup lang="ts">
import { ref, computed } from 'vue'
import { useRouter } from 'vue-router'
import {
  Building2,
  FileText,
  QrCode,
  Check,
  Navigation,
  ArrowRight,
  ArrowLeft,
  UploadCloud,
  CheckCircle2,
} from 'lucide-vue-next'
import { mosqueService } from '@/services/mosqueService'
import { useAuthStore } from '@/stores/auth'
import { ApiClientError } from '@/services/api'
import { normalizeRelativeFilePath, getCleanFileName } from '@/utils/path'

const router = useRouter()
const authStore = useAuthStore()

const currentStep = ref<1 | 2 | 3>(1)
const isSubmitting = ref(false)
const errorMessage = ref('')

// Step 1: Profil & Koordinat
const name = ref('')
const slug = ref('')
const address = ref('')
const lat = ref<number>(-6.2088)
const lng = ref<number>(106.8456)
const isDetectingGps = ref(false)

// Step 2: Legalitas KYC
const dmiNumber = ref('')
const skFile = ref<File | null>(null)
const skDocumentUrl = ref('')
const skFileName = ref('')
const isUploadingSk = ref(false)

const displayFileName = computed(() => {
  return getCleanFileName(skDocumentUrl.value, skFileName.value)
})

// Step 3: Pengaturan QRIS
const qrisRef = ref('')

function handleNameChange() {
  slug.value = name.value
    .toLowerCase()
    .replace(/[^a-z0-9]+/g, '-')
    .replace(/(^-|-$)+/g, '')
}

function detectGps() {
  if (!navigator.geolocation) {
    alert('Geolocation tidak didukung peramban ini.')
    return
  }
  isDetectingGps.value = true
  navigator.geolocation.getCurrentPosition(
    (pos) => {
      lat.value = parseFloat(pos.coords.latitude.toFixed(6))
      lng.value = parseFloat(pos.coords.longitude.toFixed(6))
      isDetectingGps.value = false
    },
    () => {
      isDetectingGps.value = false
      alert('Gagal mendeteksi koordinat GPS.')
    }
  )
}

async function handleFileSelect(event: Event) {
  const target = event.target as HTMLInputElement
  if (target.files && target.files[0]) {
    const file = target.files[0]
    if (file.size > 5 * 1024 * 1024) {
      alert('Ukuran berkas melebihi batas maksimal 5 MB.')
      return
    }

    const ext = file.name.split('.').pop()?.toLowerCase() || ''
    if (!['pdf', 'jpg', 'jpeg', 'png'].includes(ext)) {
      alert('Format berkas harus PDF, JPG, atau PNG.')
      return
    }

    skFile.value = file
    skFileName.value = file.name

    try {
      isUploadingSk.value = true
      // Unggah file asli menggunakan FormData multipart/form-data ke endpoint /upload
      const uploadRes = await mosqueService.uploadSkDocument(file)
      // Simpan path relatif bersih dari respons upload
      skDocumentUrl.value = normalizeRelativeFilePath(uploadRes.path, file.name)
    } catch (err: unknown) {
      console.warn('Upload awal saat pemilihan berkas gagal, akan diulang saat submit:', err)
      skDocumentUrl.value = ''
    } finally {
      isUploadingSk.value = false
    }
  }
}

async function handleCompleteOnboarding() {
  try {
    isSubmitting.value = true
    errorMessage.value = ''

    // 1. Jika berkas dipilih tetapi belum diunggah atau upload sebelumnya gagal, unggah sekarang
    let cleanSkPath: string | undefined = undefined

    if (skFile.value) {
      if (!skDocumentUrl.value || skDocumentUrl.value.startsWith('data:')) {
        isUploadingSk.value = true
        try {
          const uploadRes = await mosqueService.uploadSkDocument(skFile.value)
          skDocumentUrl.value = normalizeRelativeFilePath(uploadRes.path, skFile.value.name)
        } finally {
          isUploadingSk.value = false
        }
      }
      cleanSkPath = normalizeRelativeFilePath(skDocumentUrl.value, skFileName.value)
    }

    // 2. Create Mosque
    const mosque = await mosqueService.createMosque({
      name: name.value.trim(),
      slug: slug.value.trim() || `mosque-${Date.now()}`,
      address: address.value.trim(),
      lat: lat.value,
      lng: lng.value,
      qris_ref: qrisRef.value.trim() || undefined,
      dmi_number: dmiNumber.value.trim() || undefined,
      sk_document_url: cleanSkPath,
    })

    // 3. Submit Verification KYC if SK document is attached
    if (cleanSkPath) {
      await mosqueService.submitVerification(mosque.id, {
        sk_document_url: cleanSkPath,
        dmi_number: dmiNumber.value.trim() || undefined,
      })
    }

    // Refresh Takmir Mosques in Store
    await authStore.fetchMyMosques()
    authStore.setActiveMosque(mosque.id)

    router.push('/takmir')
  } catch (err: unknown) {
    if (err instanceof ApiClientError) {
      errorMessage.value = err.message
    } else {
      errorMessage.value = 'Gagal mendaftarkan masjid. Periksa kembali kelengkapan form.'
    }
  } finally {
    isSubmitting.value = false
    isUploadingSk.value = false
  }
}
</script>

<template>
  <div class="min-h-screen bg-page flex flex-col justify-center items-center p-4">
    <div class="w-full max-w-xl bg-surface border border-line rounded-2xl shadow-card overflow-hidden">
      <!-- Header & Stepper Indicator -->
      <div class="p-6 border-b border-line bg-slate-50">
        <h2 class="text-base font-bold text-content-primary">Pendaftaran Masjid & Verifikasi KYC</h2>
        <p class="text-xs text-content-secondary mt-0.5">
          Proses onboarding resmi pengurus DKM untuk membuka seluruh modul operasional.
        </p>

        <!-- Stepper -->
        <div class="grid grid-cols-3 gap-2 mt-5">
          <div
            :class="[
              'p-2 rounded-xl border text-center transition flex items-center gap-2',
              currentStep === 1
                ? 'bg-primary-50 border-primary-500 text-primary-900 font-bold'
                : currentStep > 1
                ? 'bg-slate-100 border-line text-semantic-success font-medium'
                : 'bg-page border-line text-content-muted',
            ]"
          >
            <div
              :class="[
                'w-5 h-5 rounded-full text-[10px] flex items-center justify-center font-bold shrink-0',
                currentStep > 1 ? 'bg-semantic-success text-white' : 'bg-primary-700 text-white',
              ]"
            >
              <Check v-if="currentStep > 1" class="w-3 h-3" />
              <span v-else>1</span>
            </div>
            <span class="text-xs truncate">Profil & Peta</span>
          </div>

          <div
            :class="[
              'p-2 rounded-xl border text-center transition flex items-center gap-2',
              currentStep === 2
                ? 'bg-primary-50 border-primary-500 text-primary-900 font-bold'
                : currentStep > 2
                ? 'bg-slate-100 border-line text-semantic-success font-medium'
                : 'bg-page border-line text-content-muted',
            ]"
          >
            <div
              :class="[
                'w-5 h-5 rounded-full text-[10px] flex items-center justify-center font-bold shrink-0',
                currentStep > 2
                  ? 'bg-semantic-success text-white'
                  : currentStep === 2
                  ? 'bg-primary-700 text-white'
                  : 'bg-slate-300 text-slate-700',
              ]"
            >
              <Check v-if="currentStep > 2" class="w-3 h-3" />
              <span v-else>2</span>
            </div>
            <span class="text-xs truncate">Legalitas KYC</span>
          </div>

          <div
            :class="[
              'p-2 rounded-xl border text-center transition flex items-center gap-2',
              currentStep === 3
                ? 'bg-primary-50 border-primary-500 text-primary-900 font-bold'
                : 'bg-page border-line text-content-muted',
            ]"
          >
            <div
              :class="[
                'w-5 h-5 rounded-full text-[10px] flex items-center justify-center font-bold shrink-0',
                currentStep === 3 ? 'bg-primary-700 text-white' : 'bg-slate-300 text-slate-700',
              ]"
            >
              <span>3</span>
            </div>
            <span class="text-xs truncate">QRIS Masjid</span>
          </div>
        </div>
      </div>

      <!-- Error Alert -->
      <div v-if="errorMessage" class="p-3 mx-6 mt-4 bg-red-50 border border-red-200 rounded-xl text-xs text-semantic-danger">
        {{ errorMessage }}
      </div>

      <!-- Step 1: Profil & Koordinat Peta -->
      <div v-if="currentStep === 1" class="p-6 space-y-4">
        <div>
          <label class="block text-xs font-semibold text-content-secondary mb-1">
            Nama Resmi Masjid
          </label>
          <input
            v-model="name"
            @input="handleNameChange"
            type="text"
            placeholder="Contoh: Masjid Raya Al-Barkah"
            required
            class="w-full p-2.5 text-xs border border-line rounded-lg focus:border-primary-600 focus:outline-none bg-page"
          />
        </div>

        <div>
          <label class="block text-xs font-semibold text-content-secondary mb-1">
            Slug / Tautan Unik
          </label>
          <div class="flex items-center text-xs text-content-muted">
            <span class="px-2.5 py-2.5 bg-slate-100 border border-r-0 border-line rounded-l-lg font-mono text-[11px]">
              masjidgo.id/m/
            </span>
            <input
              v-model="slug"
              type="text"
              placeholder="masjid-al-barkah"
              class="w-full p-2.5 border border-line rounded-r-lg focus:border-primary-600 focus:outline-none bg-page text-content-primary"
            />
          </div>
        </div>

        <div>
          <label class="block text-xs font-semibold text-content-secondary mb-1">
            Alamat Lengkap
          </label>
          <textarea
            v-model="address"
            rows="2"
            placeholder="Jalan, RT/RW, Kelurahan, Kecamatan, Kota..."
            class="w-full p-2.5 text-xs border border-line rounded-lg focus:border-primary-600 focus:outline-none bg-page"
          ></textarea>
        </div>

        <!-- Coordinates & GPS Detector -->
        <div class="p-3.5 bg-slate-50 border border-line rounded-xl space-y-3">
          <div class="flex items-center justify-between">
            <span class="text-xs font-bold text-content-primary">Koordinat Peta (Latitude & Longitude)</span>
            <button
              type="button"
              @click="detectGps"
              :disabled="isDetectingGps"
              class="text-xs font-semibold text-primary-700 hover:underline flex items-center gap-1"
            >
              <Navigation class="w-3.5 h-3.5" :class="{ 'animate-spin': isDetectingGps }" />
              <span>Deteksi GPS Saat Ini</span>
            </button>
          </div>

          <div class="grid grid-cols-2 gap-2">
            <div>
              <label class="block text-[11px] text-content-secondary mb-0.5">Latitude</label>
              <input
                v-model.number="lat"
                type="number"
                step="0.000001"
                class="w-full p-2 text-xs border border-line rounded-lg bg-white tabular-nums font-mono"
              />
            </div>
            <div>
              <label class="block text-[11px] text-content-secondary mb-0.5">Longitude</label>
              <input
                v-model.number="lng"
                type="number"
                step="0.000001"
                class="w-full p-2 text-xs border border-line rounded-lg bg-white tabular-nums font-mono"
              />
            </div>
          </div>
        </div>

        <div class="pt-3 flex justify-end">
          <button
            type="button"
            @click="currentStep = 2"
            :disabled="!name.trim() || !address.trim()"
            class="px-5 py-2.5 bg-primary-700 text-white font-bold text-xs rounded-xl hover:bg-primary-800 transition disabled:opacity-50 flex items-center gap-1.5"
          >
            <span>Lanjut: Legalitas KYC</span>
            <ArrowRight class="w-4 h-4" />
          </button>
        </div>
      </div>

      <!-- Step 2: Legalitas KYC -->
      <div v-else-if="currentStep === 2" class="p-6 space-y-4">
        <div>
          <label class="block text-xs font-semibold text-content-secondary mb-1">
            Nomor Registrasi DMI (Dewan Masjid Indonesia)
          </label>
          <input
            v-model="dmiNumber"
            type="text"
            placeholder="Contoh: DMI-3171-2026-0891"
            class="w-full p-2.5 text-xs border border-line rounded-lg focus:border-primary-600 focus:outline-none bg-page"
          />
          <p class="text-[11px] text-content-muted mt-1">
            Dapat ditemukan pada surat keputusan pengurus ranting atau cabang DMI.
          </p>
        </div>

        <!-- Document Upload Box (PDF/JPG/PNG Max 5 MB) -->
        <div>
          <label class="block text-xs font-semibold text-content-secondary mb-1">
            Unggah Dokumen SK Takmir / SK Kepengurusan (PDF/JPG/PNG Maks. 5 MB)
          </label>

          <div class="border-2 border-dashed border-line rounded-xl p-6 text-center hover:bg-slate-50 transition cursor-pointer relative">
            <input
              type="file"
              accept=".pdf,image/png,image/jpeg"
              @change="handleFileSelect"
              class="absolute inset-0 opacity-0 cursor-pointer w-full h-full"
            />
            <UploadCloud class="w-8 h-8 text-primary-700 mx-auto mb-2" />
            <p v-if="isUploadingSk" class="text-xs font-semibold text-primary-700 animate-pulse">
              Mengunggah dokumen SK ke server...
            </p>
            <p v-else-if="displayFileName && displayFileName !== '-'" class="text-xs font-bold text-semantic-success flex items-center justify-center gap-1">
              <CheckCircle2 class="w-4 h-4" />
              <span>{{ displayFileName }}</span>
            </p>
            <div v-else>
              <p class="text-xs font-semibold text-content-primary">Klik atau seret dokumen SK ke area ini</p>
              <p class="text-[11px] text-content-muted mt-0.5">Format berkas PDF, JPG, atau PNG (Maks. 5 MB)</p>
            </div>
          </div>
        </div>

        <div class="pt-3 flex justify-between">
          <button
            type="button"
            @click="currentStep = 1"
            class="px-4 py-2 border border-line rounded-xl text-xs font-semibold text-content-secondary hover:bg-slate-50 transition"
          >
            &larr; Kembali
          </button>

          <button
            type="button"
            @click="currentStep = 3"
            class="px-5 py-2.5 bg-primary-700 text-white font-bold text-xs rounded-xl hover:bg-primary-800 transition flex items-center gap-1.5"
          >
            <span>Lanjut: Pengaturan QRIS</span>
            <ArrowRight class="w-4 h-4" />
          </button>
        </div>
      </div>

      <!-- Step 3: Pengaturan QRIS Masjid -->
      <div v-else class="p-6 space-y-4">
        <div>
          <label class="block text-xs font-semibold text-content-secondary mb-1">
            Nomor Referensi QRIS Masjid (NMID)
          </label>
          <input
            v-model="qrisRef"
            type="text"
            placeholder="Contoh: ID1020038192831"
            class="w-full p-2.5 text-xs border border-line rounded-lg focus:border-primary-600 focus:outline-none bg-page font-mono tabular-nums"
          />
          <p class="text-[11px] text-content-muted mt-1">
            ID QRIS resmi yang dikeluarkan oleh bank atau penyedia jasa pembayaran (PJP) atas nama rekening masjid.
          </p>
        </div>

        <!-- Summary Review Box -->
        <div class="p-4 bg-slate-50 border border-line rounded-xl text-xs space-y-2">
          <h4 class="font-bold text-content-primary">Ringkasan Pendaftaran:</h4>
          <div class="flex justify-between py-0.5">
            <span class="text-content-secondary">Nama Masjid:</span>
            <span class="font-bold text-content-primary">{{ name }}</span>
          </div>
          <div class="flex justify-between py-0.5">
            <span class="text-content-secondary">No. Registrasi DMI:</span>
            <span class="font-medium text-content-primary">{{ dmiNumber || '-' }}</span>
          </div>
          <div class="flex justify-between py-0.5">
            <span class="text-content-secondary">Dokumen SK Takmir:</span>
            <span class="font-medium text-content-primary">{{ displayFileName !== '-' ? displayFileName : 'Belum Dilampirkan' }}</span>
          </div>
          <div class="flex justify-between py-0.5">
            <span class="text-content-secondary">Referensi QRIS:</span>
            <span class="font-mono text-content-primary">{{ qrisRef || '-' }}</span>
          </div>
        </div>

        <div class="pt-3 flex justify-between">
          <button
            type="button"
            @click="currentStep = 2"
            class="px-4 py-2 border border-line rounded-xl text-xs font-semibold text-content-secondary hover:bg-slate-50 transition"
          >
            &larr; Kembali
          </button>

          <button
            type="button"
            @click="handleCompleteOnboarding"
            :disabled="isSubmitting"
            class="px-6 py-2.5 bg-primary-700 hover:bg-primary-800 text-white font-bold text-xs rounded-xl shadow-md transition disabled:opacity-50"
          >
            {{ isSubmitting ? 'Mendaftarkan Masjid...' : 'Kirim Pendaftaran & Verifikasi' }}
          </button>
        </div>
      </div>
    </div>
  </div>
</template>
