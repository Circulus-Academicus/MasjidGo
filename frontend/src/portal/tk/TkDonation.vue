<script setup lang="ts">
import { computed, onBeforeUnmount, reactive, ref } from 'vue'
import { useRouter } from 'vue-router'

import {
  addCampaign,
  campaignCategories,
  campaigns,
  closeCampaign,
  notify,
  tk,
  type Campaign,
} from '../tkStore'
import { rupiah, toAmount } from './format'
import TkBtn from './TkBtn.vue'
import TkCard from './TkCard.vue'
import TkEmpty from './TkEmpty.vue'
import TkField from './TkField.vue'
import TkIcon from './TkIcon.vue'
import TkLocked from './TkLocked.vue'
import TkModal from './TkModal.vue'
import TkPageTitle from './TkPageTitle.vue'
import TkPill from './TkPill.vue'
import TkProgress from './TkProgress.vue'

const MAX_COVER_BYTES = 5 * 1024 * 1024
const ALLOWED_COVER_TYPES = new Set(['image/jpeg', 'image/png', 'image/webp'])

const router = useRouter()
const open = ref(false)
const saving = ref(false)
const needKyc = ref(false)
const closing = ref<Campaign | null>(null)
const coverInput = ref<HTMLInputElement | null>(null)
const selectedCoverFile = ref<File | null>(null)
const selectedCoverPreview = ref('')
const form = reactive({
  title: '',
  category: campaignCategories[0] ?? '',
  description: '',
  target: '',
})
const errors = reactive<Record<string, string>>({})
const pct = (c: Campaign) =>
  c.target ? Math.min(100, Math.round((c.collected / c.target) * 100)) : 0

function revokeCoverPreview() {
  if (selectedCoverPreview.value) {
    URL.revokeObjectURL(selectedCoverPreview.value)
    selectedCoverPreview.value = ''
  }
}

function clearCoverSelection() {
  revokeCoverPreview()
  selectedCoverFile.value = null
  delete errors.cover
}

function triggerCoverPicker() {
  coverInput.value?.click()
}

function onCoverFileChange(event: Event) {
  const input = event.target as HTMLInputElement
  const file = input.files?.[0]
  input.value = ''
  delete errors.cover

  if (!file) return

  if (!ALLOWED_COVER_TYPES.has(file.type)) {
    errors.cover = 'Format gambar harus JPG, PNG, atau WebP.'
    return
  }
  if (file.size > MAX_COVER_BYTES) {
    errors.cover = 'Ukuran gambar maksimal 5 MB.'
    return
  }

  revokeCoverPreview()
  selectedCoverFile.value = file
  selectedCoverPreview.value = URL.createObjectURL(file)
}

function closeCreateModal() {
  open.value = false
  clearCoverSelection()
}

const isMosqueVerified = computed(() => tk.mosqueStatus === 'verified')

function openCreate() {
  // Aturan: kampanye hanya untuk masjid yang sudah terverifikasi.
  if (!isMosqueVerified.value) {
    needKyc.value = true
    return
  }
  Object.keys(errors).forEach((k) => delete errors[k])
  clearCoverSelection()
  Object.assign(form, {
    title: '',
    category: campaignCategories[0] ?? '',
    description: '',
    target: '',
  })
  open.value = true
}
async function save() {
  Object.keys(errors).forEach((k) => delete errors[k])
  const target = toAmount(form.target)
  if (!form.title.trim()) errors.title = 'Judul kampanye wajib diisi.'
  if (target < 1000) errors.target = 'Target minimal Rp 1.000.'
  if (Object.keys(errors).length || saving.value) return
  saving.value = true
  const res = await addCampaign({
    title: form.title.trim(),
    target,
    coverFile: selectedCoverFile.value,
  })
  saving.value = false
  if (!res.ok) {
    errors.title = res.message || 'Gagal membuat kampanye.'
    return
  }
  closeCreateModal()
  notify(`Kampanye “${form.title.trim()}” dibuat dengan target ${rupiah(target)}.`)
}
async function confirmClose() {
  if (!closing.value) return
  const target = closing.value
  const res = await closeCampaign(target.id)
  closing.value = null
  if (!res.ok) {
    notify(res.message || 'Gagal menutup kampanye.')
    return
  }
  notify(`Kampanye “${target.title}” ditutup.`)
}
function toKyc() {
  needKyc.value = false
  router.push('/takmir/kyc')
}

onBeforeUnmount(() => {
  revokeCoverPreview()
})
</script>

<template>
  <TkPageTitle title="Kampanye Donasi" subtitle="Galang dukungan jamaah untuk kebutuhan masjid.">
    <TkBtn icon="plus" :disabled="!isMosqueVerified" @click="openCreate">Buat kampanye</TkBtn>
  </TkPageTitle>
  <TkLocked
    v-if="!isMosqueVerified"
    text="Masjid harus terverifikasi KYC terlebih dahulu sebelum dapat membuat kampanye donasi."
    cta="Lihat status KYC"
  />
  <TkCard v-for="c in campaigns" :key="c.id" class="campaign">
    <div v-if="c.coverImageUrl" class="campaign-cover">
      <img :src="c.coverImageUrl" :alt="`Sampul kampanye ${c.title}`" />
    </div>
    <div class="campaign-head">
      <div class="icon-round"><TkIcon name="heart" /></div>
      <TkPill
        :tone="c.status === 'Aktif' ? 'green' : 'gray'"
        :icon="c.status === 'Aktif' ? 'check' : 'lock'"
        >{{ c.status }}</TkPill
      >
    </div>
    <span>{{ c.category.toUpperCase() }}</span>
    <h2>{{ c.title }}</h2>
    <p>{{ c.description }}</p>
    <div class="amount-row">
      <b>{{ rupiah(c.collected) }}</b
      ><span>dari {{ rupiah(c.target) }}</span>
    </div>
    <TkProgress :value="pct(c)" />
    <div class="campaign-foot">
      <span>{{ pct(c) }}% terkumpul · {{ c.donors }} donatur</span>
      <TkBtn v-if="c.status === 'Aktif'" variant="outline" @click="closing = c"
        >Tutup kampanye</TkBtn
      >
    </div>
  </TkCard>
  <TkEmpty v-if="!campaigns.length" mode="empty" @reset="openCreate" />

  <TkModal
    :open="open"
    title="Buat kampanye donasi"
    description="Kampanye tampil di aplikasi Jamaah dan dibayar lewat QRIS."
    icon="heart"
    @close="closeCreateModal"
  >
    <div class="form-grid single">
      <TkField label="Judul kampanye" :error="errors.title"
        ><input v-model="form.title" placeholder="Contoh: Renovasi Tempat Wudhu"
      /></TkField>
      <TkField label="Kategori"
        ><select v-model="form.category">
          <option v-for="c in campaignCategories" :key="c">{{ c }}</option>
        </select></TkField
      >
      <TkField label="Target dana (Rp)" :error="errors.target"
        ><input v-model="form.target" inputmode="numeric" placeholder="Contoh: 50000000"
      /></TkField>
      <TkField label="Deskripsi singkat">
        <textarea v-model="form.description" placeholder="Ceritakan tujuan penggalangan dana" />
      </TkField>
      <TkField label="Gambar sampul kampanye (opsional)" :error="errors.cover">
        <input
          ref="coverInput"
          type="file"
          accept="image/jpeg,image/png,image/webp"
          class="hidden-file-input"
          @change="onCoverFileChange"
        />
        <div class="cover-upload-box">
          <div class="cover-preview">
            <img
              v-if="selectedCoverPreview"
              :src="selectedCoverPreview"
              alt="Pratinjau gambar sampul kampanye"
            />
            <div v-else class="cover-placeholder">
              <TkIcon name="camera" :size="24" />
              <span>Belum ada gambar dipilih</span>
              <small>Format JPG, PNG, atau WebP maks. 5 MB.</small>
            </div>
          </div>
          <div class="cover-actions">
            <TkBtn variant="outline" icon="camera" @click="triggerCoverPicker">
              {{ selectedCoverFile ? 'Ganti gambar' : 'Pilih gambar sampul' }}
            </TkBtn>
            <TkBtn v-if="selectedCoverFile" variant="outline" @click="clearCoverSelection">
              Hapus
            </TkBtn>
          </div>
        </div>
      </TkField>
    </div>
    <template #footer>
      <TkBtn variant="outline" :disabled="saving" @click="closeCreateModal">Batal</TkBtn>
      <TkBtn icon="check" :disabled="saving" @click="save">
        {{ saving ? 'Menyimpan...' : 'Buat kampanye' }}
      </TkBtn>
    </template>
  </TkModal>

  <TkModal
    :open="!!closing"
    title="Tutup kampanye?"
    description="Donasi baru tidak lagi diterima. Dana yang sudah terkumpul tetap tercatat."
    danger
    @close="closing = null"
  >
    <template #footer>
      <TkBtn variant="outline" @click="closing = null">Batal</TkBtn>
      <TkBtn variant="danger" @click="confirmClose">Tutup kampanye</TkBtn>
    </template>
  </TkModal>

  <TkModal
    :open="needKyc"
    title="Verifikasi diperlukan"
    description="Kampanye donasi hanya bisa dibuat setelah masjid terverifikasi. Cek atau lengkapi pengajuan KYC lebih dulu."
    icon="lock"
    @close="needKyc = false"
  >
    <template #footer>
      <TkBtn variant="outline" @click="needKyc = false">Nanti saja</TkBtn>
      <TkBtn icon="arrow" @click="toKyc">Lihat status KYC</TkBtn>
    </template>
  </TkModal>
</template>

<style scoped>
.campaign-cover {
  margin: -22px -22px 16px;
  height: 180px;
  overflow: hidden;
  border-bottom: 1px solid var(--border);
  border-radius: 14px 14px 0 0;
  background: var(--surface-muted, #f4f6f5);
}
.campaign-cover img {
  width: 100%;
  height: 100%;
  object-fit: cover;
  display: block;
}
.hidden-file-input {
  display: none;
}
.cover-upload-box {
  display: flex;
  flex-direction: column;
  gap: 10px;
}
.cover-preview {
  width: 100%;
  height: 150px;
  border-radius: 12px;
  border: 1px dashed var(--border);
  overflow: hidden;
  display: flex;
  align-items: center;
  justify-content: center;
  background: var(--surface-muted, #f6f8f7);
}
.cover-preview img {
  width: 100%;
  height: 100%;
  object-fit: cover;
  display: block;
}
.cover-placeholder {
  display: flex;
  flex-direction: column;
  align-items: center;
  gap: 4px;
  color: var(--muted);
  text-align: center;
  padding: 12px;
}
.cover-placeholder span {
  font-size: 13px;
  font-weight: 600;
}
.cover-placeholder small {
  font-size: 11px;
}
.cover-actions {
  display: flex;
  gap: 8px;
  flex-wrap: wrap;
}
</style>
