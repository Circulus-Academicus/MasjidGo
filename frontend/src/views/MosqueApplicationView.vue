<script setup lang="ts">
import { computed, reactive, ref } from 'vue'
import { RouterLink, useRouter } from 'vue-router'

import AppLayout from '@/components/layout/AppLayout.vue'
import LocationPinPicker from '@/components/map/LocationPinPicker.vue'
import AppIcon from '@/components/ui/AppIcon.vue'
import DetailToolbar from '@/components/ui/DetailToolbar.vue'
import { useToast } from '@/composables/useToast'
import { useAuthStore } from '@/stores/auth'
import { useMosqueApplicationStore } from '@/stores/mosqueApplication'
import { formatFileSize } from '@/utils/format'
import { PROOF_ACCEPT, PROOF_MAX_BYTES, getProofError, isValidPhone } from '@/utils/validators'

const router = useRouter()
const auth = useAuthStore()
const store = useMosqueApplicationStore()
const { show } = useToast()

const form = reactive({
  mosqueName: '',
  address: '',
  city: '',
  lat: -6.2088,
  lng: 106.8456,
  chairmanName: auth.profile.name,
  phone: auth.profile.phone,
  note: '',
  agree: false,
})

const fileInput = ref<HTMLInputElement | null>(null)
const proofFile = ref<File | null>(null)
const proofError = ref('')

const attempted = ref(false)
const isSubmitting = ref(false)
const errorMessage = ref('')

const errors = computed(() => ({
  mosqueName: form.mosqueName.trim().length >= 3 ? '' : 'Nama masjid minimal 3 karakter.',
  address: form.address.trim().length >= 10 ? '' : 'Alamat minimal 10 karakter agar mudah ditemukan.',
  city: form.city.trim().length >= 3 ? '' : 'Kota atau kabupaten wajib diisi.',
  coordinates:
    Number.isFinite(form.lat) &&
    Number.isFinite(form.lng) &&
    form.lat >= -90 &&
    form.lat <= 90 &&
    form.lng >= -180 &&
    form.lng <= 180
      ? ''
      : 'Titik koordinat masjid pada peta belum valid.',
  chairmanName: form.chairmanName.trim().length >= 3 ? '' : 'Nama pengurus minimal 3 karakter.',
  phone: isValidPhone(form.phone) ? '' : 'Nomor telepon/WhatsApp belum valid.',
  proof: proofError.value || (proofFile.value ? '' : 'Unggah bukti kepengurusan.'),
  agree: form.agree ? '' : 'Centang pernyataan ini untuk melanjutkan.',
}))

const isValid = computed(() => Object.values(errors.value).every((message) => message === ''))

function handleFileChange(event: Event) {
  const input = event.target as HTMLInputElement
  const file = input.files?.[0] ?? null

  proofError.value = ''
  proofFile.value = null

  if (!file) return

  const problem = getProofError(file)

  if (problem) {
    proofError.value = problem
    input.value = ''
    return
  }

  proofFile.value = file
}

function removeProof() {
  proofFile.value = null
  proofError.value = ''

  if (fileInput.value) fileInput.value.value = ''
}

async function submit() {
  attempted.value = true

  const file = proofFile.value

  if (!isValid.value || !file) {
    show('Lengkapi data yang ditandai dulu ya.', 'warning')
    return
  }

  isSubmitting.value = true
  errorMessage.value = ''

  const result = await store.submit({
    mosqueName: form.mosqueName.trim(),
    address: form.address.trim(),
    city: form.city.trim(),
    lat: form.lat,
    lng: form.lng,
    chairmanName: form.chairmanName.trim(),
    phone: form.phone.trim(),
    note: form.note.trim(),
    proof: { name: file.name, size: file.size, type: file.type },
    proofFile: file,
  })

  isSubmitting.value = false

  if (!result.ok) {
    errorMessage.value = result.message
    return
  }

  show('Pengajuan terkirim. Tim MasjidGo akan memeriksanya.', 'success')
  router.push('/profil')
}

const steps = [
  'Isi data masjid dan unggah bukti kepengurusan.',
  'Tim MasjidGo memeriksa pengajuanmu.',
  'Setelah terverifikasi, kelola masjid lewat dashboard takmir.',
]
</script>

<template>
  <AppLayout>
    <div class="space-y-5">
      <DetailToolbar eyebrow="Pengurus masjid" title="Daftarkan masjid" back-to="/profil" />

      <!-- Sudah punya pengajuan aktif -->
      <div v-if="!store.canApply" class="card card-pad text-center">
        <span
          class="mx-auto flex h-12 w-12 items-center justify-center rounded-full bg-primary-soft text-primary"
        >
          <AppIcon name="checkCircle" :size="26" />
        </span>
        <h2 class="mt-3 text-lg font-bold text-text">Kamu sudah mengajukan masjid</h2>
        <p class="mx-auto mt-1 max-w-md text-sm text-text-secondary">
          Pantau status pengajuanmu di halaman profil.
        </p>
        <RouterLink to="/profil" class="btn btn-primary btn-md mt-4">Kembali ke profil</RouterLink>
      </div>

      <div v-else class="grid gap-5 lg:grid-cols-3 lg:items-start">
        <form class="card card-pad space-y-4 lg:col-span-2" novalidate @submit.prevent="submit">
          <div>
            <label for="msj-name" class="field-label">Nama masjid</label>
            <input
              id="msj-name"
              v-model="form.mosqueName"
              type="text"
              class="input"
              placeholder="Contoh: Masjid Al-Ikhlas"
            />
            <p v-if="attempted && errors.mosqueName" class="mt-1.5 text-xs text-danger">
              {{ errors.mosqueName }}
            </p>
          </div>

          <div>
            <label for="msj-address" class="field-label">Alamat lengkap</label>
            <textarea
              id="msj-address"
              v-model="form.address"
              rows="3"
              class="input py-3"
              placeholder="Jalan, nomor, kelurahan, kecamatan"
            />
            <p v-if="attempted && errors.address" class="mt-1.5 text-xs text-danger">
              {{ errors.address }}
            </p>
          </div>

          <div>
            <label for="msj-city" class="field-label">Kota / kabupaten</label>
            <input
              id="msj-city"
              v-model="form.city"
              type="text"
              class="input"
              placeholder="Contoh: Surakarta"
            />
            <p v-if="attempted && errors.city" class="mt-1.5 text-xs text-danger">
              {{ errors.city }}
            </p>
          </div>

          <div>
            <span class="field-label">Titik lokasi bangunan masjid</span>
            <LocationPinPicker v-model:lat="form.lat" v-model:lng="form.lng" />
            <p v-if="attempted && errors.coordinates" class="mt-1.5 text-xs text-danger">
              {{ errors.coordinates }}
            </p>
          </div>

          <div class="grid gap-4 sm:grid-cols-2">
            <div>
              <label for="msj-chairman" class="field-label">Nama pengurus (penanggung jawab)</label>
              <input
                id="msj-chairman"
                v-model="form.chairmanName"
                type="text"
                class="input"
                autocomplete="name"
              />
              <p v-if="attempted && errors.chairmanName" class="mt-1.5 text-xs text-danger">
                {{ errors.chairmanName }}
              </p>
            </div>

            <div>
              <label for="msj-phone" class="field-label">Telepon / WhatsApp</label>
              <input
                id="msj-phone"
                v-model="form.phone"
                type="tel"
                class="input"
                autocomplete="tel"
                placeholder="+62 812-3456-7890"
              />
              <p v-if="attempted && errors.phone" class="mt-1.5 text-xs text-danger">
                {{ errors.phone }}
              </p>
            </div>
          </div>

          <!-- Bukti kepengurusan -->
          <div>
            <label for="msj-proof" class="field-label">Bukti kepengurusan</label>

            <div
              v-if="proofFile"
              class="flex items-center justify-between gap-3 rounded-lg border border-primary-muted bg-primary-soft/40 px-3.5 py-2.5"
            >
              <div class="min-w-0">
                <p class="truncate text-sm font-semibold text-text">{{ proofFile.name }}</p>
                <p class="text-xs text-text-muted">{{ formatFileSize(proofFile.size) }}</p>
              </div>
              <button type="button" class="btn btn-ghost btn-sm" @click="removeProof">Hapus</button>
            </div>

            <input
              v-show="!proofFile"
              id="msj-proof"
              ref="fileInput"
              type="file"
              :accept="PROOF_ACCEPT"
              class="input py-2.5 file:mr-3 file:rounded-md file:border-0 file:bg-primary-soft file:px-3 file:py-1.5 file:text-xs file:font-semibold file:text-primary-dark"
              @change="handleFileChange"
            />

            <p class="mt-1.5 text-[11px] text-text-muted">
              SK kepengurusan atau surat tugas. PDF, JPG, atau PNG, maksimal
              {{ formatFileSize(PROOF_MAX_BYTES) }}.
            </p>
            <p v-if="(attempted || proofError) && errors.proof" class="mt-1 text-xs text-danger">
              {{ errors.proof }}
            </p>
          </div>

          <div>
            <label for="msj-note" class="field-label">Catatan (opsional)</label>
            <textarea
              id="msj-note"
              v-model="form.note"
              rows="2"
              class="input py-3"
              placeholder="Informasi tambahan untuk tim verifikasi"
            />
          </div>

          <div>
            <label class="flex cursor-pointer items-start gap-2.5 text-xs leading-relaxed text-text-secondary">
              <input
                v-model="form.agree"
                type="checkbox"
                class="mt-0.5 h-4 w-4 shrink-0 rounded border-border-strong accent-primary-dark"
              />
              <span>
                Saya menyatakan data di atas benar dan berwenang mewakili pengurus masjid ini.
              </span>
            </label>
            <p v-if="attempted && errors.agree" class="mt-1.5 text-xs text-danger">
              {{ errors.agree }}
            </p>
          </div>

          <p v-if="errorMessage" class="callout callout-warning text-xs" role="alert">
            {{ errorMessage }}
          </p>

          <div class="flex flex-col gap-2 pt-1 sm:flex-row-reverse">
            <button
              type="submit"
              class="btn btn-primary btn-lg flex-1 bg-primary-dark hover:bg-primary-hover"
              :disabled="isSubmitting"
            >
              {{ isSubmitting ? 'Mengirim…' : 'Kirim pengajuan' }}
            </button>
            <RouterLink to="/profil" class="btn btn-ghost btn-lg flex-1">Batal</RouterLink>
          </div>
        </form>

        <aside class="card card-pad lg:sticky lg:top-20">
          <h2 class="text-sm font-bold text-text">Alur pendaftaran</h2>

          <ol class="mt-3 space-y-3">
            <li v-for="(step, index) in steps" :key="step" class="flex items-start gap-2.5">
              <span
                class="flex h-6 w-6 shrink-0 items-center justify-center rounded-full bg-primary-soft text-xs font-bold text-primary-dark"
              >
                {{ index + 1 }}
              </span>
              <span class="text-sm leading-relaxed text-text-secondary">{{ step }}</span>
            </li>
          </ol>
        </aside>
      </div>
    </div>
  </AppLayout>
</template>
