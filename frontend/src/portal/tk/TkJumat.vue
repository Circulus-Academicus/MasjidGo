<script setup lang="ts">
import { computed, reactive, ref } from 'vue'
import { useRouter } from 'vue-router'

import { addJumat, finishJumat, jumatPrograms, notify, tk, type JumatProgram } from '../tkStore'
import { fmtDate } from './format'
import TkBtn from './TkBtn.vue'
import TkCard from './TkCard.vue'
import TkEmpty from './TkEmpty.vue'
import TkField from './TkField.vue'
import TkIcon from './TkIcon.vue'
import TkImageUpload from './TkImageUpload.vue'
import TkLocked from './TkLocked.vue'
import TkModal from './TkModal.vue'
import TkPageTitle from './TkPageTitle.vue'
import TkPill from './TkPill.vue'
import TkProgress from './TkProgress.vue'

const router = useRouter()
const open = ref(false)
const saving = ref(false)
const form = reactive({
  title: 'Pembagian Nasi Jumat',
  caterer: '',
  dateISO: '',
  quota: '',
  opensAt: '11:30',
  closesAt: '13:30',
  image: '',
})
const errors = reactive<Record<string, string>>({})

async function finish(p: JumatProgram) {
  const res = await finishJumat(p.id)
  if (!res.ok) {
    notify(res.message || 'Gagal menyelesaikan kegiatan.')
    return
  }
  notify('Kegiatan ditandai selesai.')
}

const isMosqueVerified = computed(() => tk.mosqueStatus === 'verified')
const active = computed(() => jumatPrograms.find((p) => p.status === 'Berjalan'))
const pct = (claimed: number, quota: number) => (quota ? Math.round((claimed / quota) * 100) : 0)

function openForm() {
  if (!isMosqueVerified.value) return
  Object.keys(errors).forEach((k) => delete errors[k])
  Object.assign(form, {
    title: 'Pembagian Nasi Jumat',
    caterer: '',
    dateISO: '',
    quota: '',
    opensAt: '11:30',
    closesAt: '13:30',
    image: '',
  })
  open.value = true
}

async function save() {
  Object.keys(errors).forEach((k) => delete errors[k])
  const quota = Number(form.quota)
  if (!form.title.trim()) errors.title = 'Nama kegiatan wajib diisi.'
  if (!form.dateISO) errors.dateISO = 'Tanggal wajib diisi.'
  if (!Number.isInteger(quota) || quota <= 0)
    errors.quota = 'Jumlah porsi harus bilangan bulat lebih dari 0.'
  if (form.closesAt <= form.opensAt) errors.closesAt = 'Jam tutup harus setelah jam buka.'
  if (Object.keys(errors).length || saving.value) return
  saving.value = true
  const res = await addJumat({
    title: form.title.trim(),
    caterer: form.caterer.trim(),
    dateISO: form.dateISO,
    quota,
    opensAt: form.opensAt,
    closesAt: form.closesAt,
    image: form.image || undefined,
  })
  saving.value = false
  if (!res.ok) {
    errors.title = res.message || 'Gagal membuat kegiatan.'
    return
  }
  open.value = false
  notify(`Kegiatan “${form.title.trim()}” dibuat. Buka Scanner untuk mencatat pengambilan.`)
}
</script>

<template>
  <TkPageTitle
    title="Jumat Berkah"
    subtitle="Kelola pembagian konsumsi Jumat secara terpisah dari kegiatan kajian."
  >
    <TkBtn icon="plus" :disabled="!isMosqueVerified" @click="openForm">Buat kegiatan</TkBtn>
  </TkPageTitle>
  <TkLocked
    v-if="!isMosqueVerified"
    text="Masjid harus terverifikasi KYC terlebih dahulu sebelum dapat membuat kegiatan Jumat Berkah."
    cta="Lihat status KYC"
  />
  <div class="cash-summary friday-summary">
    <TkCard
      ><span>Porsi disiapkan</span>
      <h2>{{ active ? `${active.quota} porsi` : '0 porsi' }}</h2>
      <p>{{ active ? fmtDate(active.dateISO) : 'Belum ada kegiatan berjalan' }}</p></TkCard
    >
    <TkCard
      ><span>Sudah dibagikan</span>
      <h2 class="positive">{{ active ? `${active.claimed} porsi` : '0 porsi' }}</h2>
      <p>{{ active ? `${pct(active.claimed, active.quota)}% tersalurkan` : '-' }}</p></TkCard
    >
    <TkCard
      ><span>Sisa tersedia</span>
      <h2>{{ active ? `${active.quota - active.claimed} porsi` : '0 porsi' }}</h2>
      <p>{{ active ? 'Pemindaian masih dibuka' : '-' }}</p></TkCard
    >
  </div>
  <TkCard v-for="p in jumatPrograms" :key="p.id" class="campaign">
    <div class="campaign-head">
      <div class="icon-round"><TkIcon name="utensils" /></div>
      <TkPill
        :tone="p.status === 'Berjalan' ? 'green' : 'gray'"
        :icon="p.status === 'Berjalan' ? 'check' : 'clock'"
        >{{ p.status }}</TkPill
      >
    </div>
    <img v-if="p.image" :src="p.image" :alt="`Foto ${p.title}`" class="campaign-banner" />
    <span>JUMAT BERKAH</span>
    <h2>{{ p.title }}</h2>
    <p>
      {{ p.caterer }} · {{ fmtDate(p.dateISO) }} · Klaim dibuka pukul
      {{ p.opensAt.replace(':', '.') }}–{{ p.closesAt.replace(':', '.') }} WIB.
    </p>
    <div class="amount-row">
      <b>{{ p.claimed }} dari {{ p.quota }} porsi</b><span>{{ pct(p.claimed, p.quota) }}%</span>
    </div>
    <TkProgress :value="pct(p.claimed, p.quota)" />
    <div class="campaign-foot">
      <span>Gunakan Scanner Lapangan untuk mencatat pengambilan.</span>
      <div class="button-row">
        <TkBtn v-if="p.status === 'Berjalan'" variant="outline" @click="finish(p)"
          >Selesaikan</TkBtn
        >
        <TkBtn v-if="p.status === 'Berjalan'" icon="scan" @click="router.push('/takmir/scan')"
          >Buka Scanner</TkBtn
        >
      </div>
    </div>
  </TkCard>
  <TkEmpty v-if="!jumatPrograms.length" mode="empty" @reset="openForm" />

  <TkModal
    :open="open"
    title="Buat kegiatan Jumat Berkah"
    description="Jamaah bisa mengklaim kupon setelah jam klaim dibuka."
    icon="utensils"
    @close="open = false"
  >
    <div class="form-grid single">
      <TkField label="Nama kegiatan" :error="errors.title"><input v-model="form.title" /></TkField>
      <TkField label="Mitra katering / sponsor"
        ><input v-model="form.caterer" placeholder="Contoh: Dapur Berkah"
      /></TkField>
      <TkField label="Tanggal" :error="errors.dateISO"
        ><input v-model="form.dateISO" type="date"
      /></TkField>
      <TkField label="Jumlah porsi" :error="errors.quota"
        ><input v-model="form.quota" inputmode="numeric" placeholder="Contoh: 250"
      /></TkField>
      <TkField label="Klaim dibuka (WIB)"><input v-model="form.opensAt" type="time" /></TkField>
      <TkField label="Klaim ditutup (WIB)" :error="errors.closesAt"
        ><input v-model="form.closesAt" type="time"
      /></TkField>
      <TkImageUpload
        v-model="form.image"
        label="Foto kegiatan (opsional)"
        hint="Tampil di halaman Jumat Berkah untuk Jamaah."
      />
    </div>
    <template #footer>
      <TkBtn variant="outline" @click="open = false">Batal</TkBtn>
      <TkBtn icon="check" @click="save">Buat kegiatan</TkBtn>
    </template>
  </TkModal>
</template>
