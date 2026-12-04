<script setup lang="ts">
import { computed, onBeforeUnmount, onMounted, reactive, ref } from 'vue'

import LocationPinPicker from '@/components/map/LocationPinPicker.vue'
import { useAuthStore } from '@/stores/auth'

import { usePortalIdentity } from '../identity'
import { loadMosqueCover, notify, tk, updateMosqueLocation, uploadMosqueCover } from '../tkStore'
import TkBtn from './TkBtn.vue'
import TkCard from './TkCard.vue'
import TkField from './TkField.vue'
import TkIcon from './TkIcon.vue'
import TkModal from './TkModal.vue'
import TkPageTitle from './TkPageTitle.vue'
import TkPill from './TkPill.vue'
import { isValidPhone } from './format'

const auth = useAuthStore()
const me = usePortalIdentity()

/* ---- ubah informasi akun ---- */
const editOpen = ref(false)
const edit = reactive({ name: '', phone: '', city: '' })
const editErr = reactive<Record<string, string>>({})
function openEdit() {
  Object.keys(editErr).forEach((k) => delete editErr[k])
  Object.assign(edit, {
    name: auth.profile.name,
    phone: auth.profile.phone,
    city: auth.profile.city,
  })
  editOpen.value = true
}
function saveEdit() {
  Object.keys(editErr).forEach((k) => delete editErr[k])
  if (!edit.name.trim()) editErr.name = 'Nama wajib diisi.'
  if (edit.phone.trim() && !isValidPhone(edit.phone))
    editErr.phone = 'Nomor HP tidak valid. Contoh: 0812 3456 7890.'
  if (Object.keys(editErr).length) return
  auth.updateProfile({ name: edit.name.trim(), phone: edit.phone.trim(), city: edit.city.trim() })
  editOpen.value = false
  notify('Informasi akun diperbarui.')
}

/* ---- reset password ---- */
const cur = ref('')
const nw = ref('')
const conf = ref('')
const err = ref('')
const saved = ref(false)
const busy = ref(false)
async function submit() {
  err.value = ''
  saved.value = false
  if (!cur.value) err.value = 'Isi password saat ini.'
  else if (nw.value.length < 8) err.value = 'Password baru minimal 8 karakter.'
  else if (nw.value !== conf.value) err.value = 'Konfirmasi password tidak sama.'
  if (err.value) return
  busy.value = true
  const result = await auth.changePassword(cur.value, nw.value)
  busy.value = false
  if (!result.ok) {
    err.value = result.message
    return
  }
  saved.value = true
  cur.value = nw.value = conf.value = ''
  notify('Password berhasil diperbarui.')
}

/* ---- foto sampul masjid ---- */
const MAX_COVER_BYTES = 5 * 1024 * 1024
const ALLOWED_COVER_TYPES = new Set(['image/jpeg', 'image/png', 'image/webp'])
const coverInput = ref<HTMLInputElement | null>(null)
const selectedCoverFile = ref<File | null>(null)
const selectedCoverPreview = ref('')
const coverErr = ref('')
const coverSaved = ref(false)
const coverBusy = ref(false)

const displayedCoverUrl = computed(() => selectedCoverPreview.value || tk.coverImageUrl)

function revokePreview() {
  if (selectedCoverPreview.value) {
    URL.revokeObjectURL(selectedCoverPreview.value)
    selectedCoverPreview.value = ''
  }
}

function triggerCoverPicker() {
  coverInput.value?.click()
}

function onCoverFileChange(event: Event) {
  const input = event.target as HTMLInputElement
  const file = input.files?.[0]
  input.value = ''
  coverErr.value = ''
  coverSaved.value = false

  if (!file) return

  if (!ALLOWED_COVER_TYPES.has(file.type)) {
    coverErr.value = 'Format foto harus JPG, PNG, atau WebP.'
    return
  }
  if (file.size > MAX_COVER_BYTES) {
    coverErr.value = 'Ukuran foto maksimal 5 MB.'
    return
  }

  revokePreview()
  selectedCoverFile.value = file
  selectedCoverPreview.value = URL.createObjectURL(file)
}

function cancelSelectedCover() {
  revokePreview()
  selectedCoverFile.value = null
  coverErr.value = ''
}

async function submitCover() {
  if (!selectedCoverFile.value) {
    coverErr.value = 'Pilih file foto sampul terlebih dahulu.'
    return
  }
  coverErr.value = ''
  coverSaved.value = false
  coverBusy.value = true

  const res = await uploadMosqueCover(selectedCoverFile.value)
  coverBusy.value = false

  if (!res.ok) {
    coverErr.value = res.message || 'Gagal mengunggah foto sampul masjid.'
    return
  }

  revokePreview()
  selectedCoverFile.value = null
  coverSaved.value = true
  notify('Foto sampul masjid berhasil diperbarui.')
}

/* ---- lokasi & koordinat masjid ---- */
const locForm = reactive({
  address: tk.mosqueAddress,
  lat: tk.mosqueLat,
  lng: tk.mosqueLng,
})
const locErr = ref('')
const locSaved = ref(false)
const locBusy = ref(false)

async function submitMosqueLocation() {
  locErr.value = ''
  locSaved.value = false

  if (
    !Number.isFinite(locForm.lat) ||
    !Number.isFinite(locForm.lng) ||
    locForm.lat < -90 ||
    locForm.lat > 90 ||
    locForm.lng < -180 ||
    locForm.lng > 180
  ) {
    locErr.value = 'Koordinat Latitude (-90 s.d. 90) dan Longitude (-180 s.d. 180) harus valid.'
    return
  }

  locBusy.value = true
  const res = await updateMosqueLocation({
    lat: locForm.lat,
    lng: locForm.lng,
    address: locForm.address,
  })
  locBusy.value = false

  if (!res.ok) {
    locErr.value = res.message || 'Gagal menyimpan lokasi masjid.'
    return
  }

  locSaved.value = true
  notify('Titik koordinat lokasi masjid berhasil diperbarui.')
}

onMounted(async () => {
  await loadMosqueCover()
  locForm.address = tk.mosqueAddress
  locForm.lat = tk.mosqueLat
  locForm.lng = tk.mosqueLng
})

onBeforeUnmount(() => {
  revokePreview()
})
</script>

<template>
  <TkPageTitle
    title="Akun & Pengaturan"
    subtitle="Kelola informasi akun, akses masjid, dan keamanan password."
  />
  <TkCard class="account-card">
    <div class="account-identity">
      <div class="avatar large">{{ me.initials.value }}</div>
      <div>
        <h2>{{ me.name.value }}</h2>
        <p>{{ me.takmirRole.value }} · Pengurus Masjid</p>
      </div>
      <TkPill tone="green" icon="check">Akun aktif</TkPill>
    </div>
    <div class="account-details">
      <div>
        <span>Nomor HP</span><b>{{ auth.profile.phone || 'Belum diisi' }}</b>
      </div>
      <div>
        <span>Email</span><b>{{ me.email.value }}</b>
      </div>
      <div>
        <span>Peran akun</span><b>{{ me.takmirRole.value }}</b>
      </div>
      <div>
        <span>Masjid dikelola</span><b>{{ me.mosqueName.value }}</b>
      </div>
    </div>
    <div class="account-actions">
      <TkBtn variant="outline" icon="edit" @click="openEdit">Ubah informasi akun</TkBtn>
    </div>
  </TkCard>

  <TkCard class="cover-card">
    <div class="form-section">
      <div class="icon-round"><TkIcon name="camera" /></div>
      <div>
        <h2>Foto Utama / Sampul Masjid</h2>
        <p>Ditampilkan di halaman Jelajah Masjid dan Detail Masjid (JPG, PNG, WebP maks. 5 MB).</p>
      </div>
    </div>

    <div class="cover-editor">
      <div class="cover-preview">
        <img
          v-if="displayedCoverUrl"
          :src="displayedCoverUrl"
          :alt="`Foto sampul ${me.mosqueName.value}`"
        />
        <div v-else class="cover-placeholder">
          <TkIcon name="mosque" :size="32" />
          <span>Belum ada foto sampul khusus</span>
          <small>Saat ini menggunakan gambar fallback bawaan.</small>
        </div>
      </div>

      <div class="cover-controls">
        <input
          ref="coverInput"
          type="file"
          accept="image/jpeg,image/png,image/webp"
          class="sr-only"
          @change="onCoverFileChange"
        />

        <div class="cover-actions">
          <TkBtn variant="outline" icon="upload" :disabled="coverBusy" @click="triggerCoverPicker">
            Pilih Foto
          </TkBtn>
          <TkBtn
            icon="check"
            :disabled="coverBusy || !selectedCoverFile"
            @click="submitCover"
          >
            {{ coverBusy ? 'Mengunggah…' : 'Simpan Foto Sampul' }}
          </TkBtn>
          <TkBtn
            v-if="selectedCoverFile && !coverBusy"
            variant="outline"
            icon="x"
            @click="cancelSelectedCover"
          >
            Batal
          </TkBtn>
        </div>

        <p v-if="selectedCoverFile" class="cover-meta">
          Dipilih: <b>{{ selectedCoverFile.name }}</b>
          ({{ (selectedCoverFile.size / (1024 * 1024)).toFixed(2) }} MB)
        </p>

        <div v-if="coverErr" class="status-banner red" role="alert">
          <TkIcon name="alert" :size="17" />
          <div>
            <b>{{ coverErr }}</b>
          </div>
        </div>
        <div v-if="coverSaved" class="inline-success">
          <TkIcon name="check" :size="17" />
          <span>Foto sampul masjid berhasil disimpan dan langsung aktif di portal jamaah.</span>
        </div>
      </div>
    </div>
  </TkCard>

  <TkCard class="cover-card">
    <div class="form-section">
      <div class="icon-round"><TkIcon name="map" /></div>
      <div>
        <h2>Lokasi &amp; Koordinat Masjid</h2>
        <p>Tentukan titik lokasi bangunan masjid secara manual menggunakan pin peta agar jarak jamaah akurat.</p>
      </div>
    </div>

    <div class="space-y-4">
      <TkField label="Alamat masjid">
        <input
          v-model="locForm.address"
          type="text"
          placeholder="Jalan, nomor, kelurahan, kecamatan, kota"
        />
      </TkField>

      <LocationPinPicker v-model:lat="locForm.lat" v-model:lng="locForm.lng" />

      <div v-if="locErr" class="status-banner red" role="alert">
        <TkIcon name="alert" :size="17" />
        <div>
          <b>{{ locErr }}</b>
        </div>
      </div>
      <div v-if="locSaved" class="inline-success">
        <TkIcon name="check" :size="17" />
        <span>Koordinat lokasi masjid berhasil disimpan dan langsung memperbarui jarak di portal jamaah.</span>
      </div>

      <div class="cover-actions">
        <TkBtn icon="check" :disabled="locBusy" @click="submitMosqueLocation">
          {{ locBusy ? 'Menyimpan…' : 'Simpan Lokasi Masjid' }}
        </TkBtn>
      </div>
    </div>
  </TkCard>

  <div class="settings-grid">
    <TkCard>
      <div class="form-section">
        <div class="icon-round"><TkIcon name="lock" /></div>
        <div>
          <h2>Reset password</h2>
          <p>Gunakan password yang berbeda dari akun lainnya.</p>
        </div>
      </div>
      <div class="form-grid single">
        <TkField label="Password saat ini"
          ><input
            v-model="cur"
            type="password"
            placeholder="Masukkan password saat ini"
            autocomplete="current-password"
        /></TkField>
        <TkField label="Password baru"
          ><input
            v-model="nw"
            type="password"
            placeholder="Minimal 8 karakter"
            autocomplete="new-password"
        /></TkField>
        <TkField label="Konfirmasi password baru"
          ><input
            v-model="conf"
            type="password"
            placeholder="Ulangi password baru"
            autocomplete="new-password"
        /></TkField>
      </div>
      <div v-if="err" class="status-banner red" role="alert">
        <TkIcon name="alert" :size="17" />
        <div>
          <b>{{ err }}</b>
        </div>
      </div>
      <div v-if="saved" class="inline-success">
        <TkIcon name="check" :size="17" /><span>Password berhasil diperbarui.</span>
      </div>
      <TkBtn icon="arrow" :disabled="busy" @click="submit">{{
        busy ? 'Menyimpan…' : 'Reset password'
      }}</TkBtn>
    </TkCard>
    <TkCard class="security-note">
      <div class="icon-round pale"><TkIcon name="alert" /></div>
      <div>
        <h3>Jaga keamanan akun</h3>
        <p>
          Jangan membagikan password atau kode verifikasi kepada siapa pun, termasuk pihak yang
          mengatasnamakan MasjidGo.
        </p>
      </div>
    </TkCard>
  </div>

  <TkModal
    :open="editOpen"
    title="Ubah informasi akun"
    description="Email tidak bisa diubah dari sini."
    icon="edit"
    @close="editOpen = false"
  >
    <div class="form-grid single">
      <TkField label="Nama lengkap" :error="editErr.name"><input v-model="edit.name" /></TkField>
      <TkField label="Nomor HP" :error="editErr.phone"
        ><input v-model="edit.phone" inputmode="tel" placeholder="08xx xxxx xxxx"
      /></TkField>
      <TkField label="Kota"><input v-model="edit.city" placeholder="Contoh: Surakarta" /></TkField>
    </div>
    <template #footer>
      <TkBtn variant="outline" @click="editOpen = false">Batal</TkBtn>
      <TkBtn icon="check" @click="saveEdit">Simpan</TkBtn>
    </template>
  </TkModal>
</template>

<style scoped>
.cover-card {
  margin-bottom: 18px;
}

.cover-editor {
  display: grid;
  grid-template-columns: minmax(220px, 320px) 1fr;
  gap: 18px;
  align-items: start;
}

.cover-preview {
  aspect-ratio: 16 / 10;
  width: 100%;
  border-radius: 14px;
  overflow: hidden;
  border: 1px solid var(--line);
  background: var(--surface-2, #f4f7f5);
}

.cover-preview img {
  width: 100%;
  height: 100%;
  object-fit: cover;
  display: block;
}

.cover-placeholder {
  width: 100%;
  height: 100%;
  display: flex;
  flex-direction: column;
  align-items: center;
  justify-content: center;
  gap: 6px;
  padding: 16px;
  text-align: center;
  color: var(--ink-soft, #5f7067);
}

.cover-placeholder span {
  font-weight: 600;
  font-size: 0.92rem;
}

.cover-placeholder small {
  font-size: 0.8rem;
  opacity: 0.85;
}

.cover-controls {
  display: flex;
  flex-direction: column;
  gap: 12px;
}

.cover-actions {
  display: flex;
  flex-wrap: wrap;
  gap: 10px;
}

.cover-meta {
  margin: 0;
  font-size: 0.88rem;
  color: var(--ink-soft, #5f7067);
}

.sr-only {
  position: absolute;
  width: 1px;
  height: 1px;
  padding: 0;
  margin: -1px;
  overflow: hidden;
  clip: rect(0, 0, 0, 0);
  white-space: nowrap;
  border: 0;
}

@media (max-width: 720px) {
  .cover-editor {
    grid-template-columns: 1fr;
  }
}
</style>
