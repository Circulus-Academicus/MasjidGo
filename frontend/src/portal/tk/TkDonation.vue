<script setup lang="ts">
import { reactive, ref } from 'vue'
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
import TkField from './TkField.vue'
import TkIcon from './TkIcon.vue'
import TkLocked from './TkLocked.vue'
import TkModal from './TkModal.vue'
import TkPageTitle from './TkPageTitle.vue'
import TkPill from './TkPill.vue'
import TkProgress from './TkProgress.vue'

const router = useRouter()
const open = ref(false)
const needKyc = ref(false)
const closing = ref<Campaign | null>(null)
const form = reactive({
  title: '',
  category: campaignCategories[0] ?? '',
  description: '',
  target: '',
})
const errors = reactive<Record<string, string>>({})
const pct = (c: Campaign) =>
  c.target ? Math.min(100, Math.round((c.collected / c.target) * 100)) : 0

function openCreate() {
  // Aturan: kampanye hanya untuk masjid yang sudah terverifikasi.
  if (tk.kycStatus !== 'approved') {
    needKyc.value = true
    return
  }
  Object.keys(errors).forEach((k) => delete errors[k])
  Object.assign(form, {
    title: '',
    category: campaignCategories[0] ?? '',
    description: '',
    target: '',
  })
  open.value = true
}
function save() {
  Object.keys(errors).forEach((k) => delete errors[k])
  const target = toAmount(form.target)
  if (!form.title.trim()) errors.title = 'Judul kampanye wajib diisi.'
  if (target <= 0) errors.target = 'Target harus lebih dari Rp 0.'
  if (Object.keys(errors).length) return
  addCampaign({
    title: form.title.trim(),
    category: form.category,
    description: form.description.trim() || 'Dukung kebutuhan masjid bersama jamaah.',
    target,
  })
  open.value = false
  notify(`Kampanye “${form.title.trim()}” dibuat dengan target ${rupiah(target)}.`)
}
function confirmClose() {
  if (!closing.value) return
  closeCampaign(closing.value.id)
  notify(`Kampanye “${closing.value.title}” ditutup.`)
  closing.value = null
}
function toKyc() {
  needKyc.value = false
  router.push('/takmir/kyc')
}
</script>

<template>
  <TkPageTitle title="Kampanye Donasi" subtitle="Galang dukungan jamaah untuk kebutuhan masjid.">
    <TkBtn icon="plus" @click="openCreate">Buat kampanye</TkBtn>
  </TkPageTitle>
  <TkCard v-for="c in campaigns" :key="c.id" class="campaign">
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
  <TkCard v-if="!campaigns.length" class="empty-inline"
    >Belum ada kampanye. Klik “Buat kampanye” untuk memulai.</TkCard
  >
  <TkLocked
    v-if="tk.kycStatus !== 'approved'"
    text="Fitur donasi aktif setelah masjid terverifikasi."
    cta="Lihat status KYC"
  />

  <TkModal
    :open="open"
    title="Buat kampanye donasi"
    description="Kampanye tampil di aplikasi Jamaah dan dibayar lewat QRIS."
    icon="heart"
    @close="open = false"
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
    </div>
    <template #footer>
      <TkBtn variant="outline" @click="open = false">Batal</TkBtn>
      <TkBtn icon="check" @click="save">Buat kampanye</TkBtn>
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
