<script setup lang="ts">
import { computed, reactive, ref } from 'vue'

import {
  deleteEvent,
  events,
  loadEventParticipants,
  notify,
  participants,
  saveEvent,
  tk,
  type EventItem,
  type EventStatus,
} from '../tkStore'
import { fmtDate } from './format'
import TkBtn from './TkBtn.vue'
import TkCard from './TkCard.vue'
import TkEmpty from './TkEmpty.vue'
import TkField from './TkField.vue'
import TkIcon from './TkIcon.vue'
import TkImageUpload from './TkImageUpload.vue'
import TkLocked from './TkLocked.vue'
import TkPageTitle from './TkPageTitle.vue'
import TkPill from './TkPill.vue'

const MONTHS = ['JAN', 'FEB', 'MAR', 'APR', 'MEI', 'JUN', 'JUL', 'AGU', 'SEP', 'OKT', 'NOV', 'DES']
const view = ref<'list' | 'form'>('list')
const tab = ref<'detail' | 'peserta'>('detail')
const query = ref('')
const editingId = ref<string | undefined>()
const draft = reactive({
  title: '',
  speaker: '',
  dateISO: '',
  time: '19:30',
  quota: '',
  status: 'Draf' as EventStatus,
  image: '',
})
const errors = reactive<Record<string, string>>({})

const filtered = computed(() => {
  const q = query.value.trim().toLowerCase()
  return events.filter((e) => `${e.title} ${e.speaker}`.toLowerCase().includes(q))
})
const guests = computed(() => (editingId.value ? (participants[editingId.value] ?? []) : []))
const monthOf = (iso: string) => MONTHS[Number(iso.split('-')[1]) - 1] ?? ''
const dayOf = (iso: string) => String(Number(iso.split('-')[2] ?? ''))
const tone = (s: EventStatus) => (s === 'Terbit' ? 'green' : s === 'Draf' ? 'orange' : 'gray')

const isMosqueVerified = computed(() => tk.mosqueStatus === 'verified')

function openForm(e?: EventItem) {
  if (!e && !isMosqueVerified.value) return
  Object.keys(errors).forEach((k) => delete errors[k])
  editingId.value = e?.id
  if (e?.id) {
    void loadEventParticipants(e.id)
  }
  Object.assign(
    draft,
    e
      ? {
          title: e.title,
          speaker: e.speaker,
          dateISO: e.dateISO,
          time: e.time,
          quota: e.quota ? String(e.quota) : '',
          status: e.status,
          image: e.image ?? '',
        }
      : {
          title: '',
          speaker: '',
          dateISO: '',
          time: '19:30',
          quota: '',
          status: 'Draf',
          image: '',
        },
  )
  tab.value = 'detail'
  view.value = 'form'
}

const saving = ref(false)
async function save() {
  Object.keys(errors).forEach((k) => delete errors[k])
  const quota = draft.quota.trim() === '' ? null : Number(draft.quota)
  if (!draft.title.trim()) errors.title = 'Judul kajian wajib diisi.'
  if (!draft.speaker.trim()) errors.speaker = 'Nama pemateri wajib diisi.'
  if (!draft.dateISO) errors.dateISO = 'Tanggal wajib diisi.'
  if (quota !== null && (!Number.isInteger(quota) || quota <= 0))
    errors.quota = 'Kuota harus bilangan bulat lebih dari 0.'
  if (draft.status === 'Terbit' && quota === null)
    errors.quota = 'Kajian yang diterbitkan harus punya kuota.'
  if (Object.keys(errors).length || saving.value) return
  saving.value = true
  const res = await saveEvent(
    {
      title: draft.title.trim(),
      speaker: draft.speaker.trim(),
      dateISO: draft.dateISO,
      time: draft.time,
      quota,
      status: draft.status,
      image: draft.image || undefined,
    },
    editingId.value,
  )
  saving.value = false
  if (!res.ok || !res.event) {
    errors.title = res.message || 'Gagal menyimpan kajian.'
    return
  }
  notify(`Kajian “${res.event.title}” disimpan (${res.event.status}).`)
  view.value = 'list'
}

async function removeCurrent() {
  if (!editingId.value || saving.value) return
  saving.value = true
  const res = await deleteEvent(editingId.value)
  saving.value = false
  if (!res.ok) {
    notify(res.message || 'Gagal menghapus kajian.')
    return
  }
  notify('Kajian berhasil dihapus.')
  view.value = 'list'
}
</script>

<template>
  <template v-if="view === 'form'">
    <TkPageTitle
      :title="editingId ? 'Ubah Kajian' : 'Buat Kajian'"
      subtitle="Lengkapi informasi kajian dan data pendaftaran jamaah."
    >
      <TkBtn variant="ghost" @click="view = 'list'">Kembali ke daftar</TkBtn>
    </TkPageTitle>
    <div class="subtabs">
      <button :class="{ active: tab === 'detail' }" @click="tab = 'detail'">Detail kajian</button>
      <button
        :class="{ active: tab === 'peserta' }"
        :disabled="!editingId"
        :title="editingId ? '' : 'Simpan kajian dulu untuk melihat peserta'"
        @click="tab = 'peserta'"
      >
        Peserta <span>{{ guests.length }}</span>
      </button>
    </div>
    <TkCard v-if="tab === 'detail'">
      <div class="form-grid">
        <TkField label="Judul kajian" wide :error="errors.title"
          ><input v-model="draft.title" placeholder="Contoh: Tafsir Ayat-Ayat Muamalah"
        /></TkField>
        <TkField label="Pemateri" :error="errors.speaker"
          ><input v-model="draft.speaker" placeholder="Nama pemateri"
        /></TkField>
        <TkField label="Status"
          ><select v-model="draft.status">
            <option>Draf</option>
            <option>Terbit</option>
            <option>Ditutup</option>
          </select></TkField
        >
        <TkField label="Tanggal" :error="errors.dateISO"
          ><input v-model="draft.dateISO" type="date"
        /></TkField>
        <TkField label="Jam (WIB)"><input v-model="draft.time" type="time" /></TkField>
        <TkField
          label="Kuota peserta"
          :error="errors.quota"
          hint="Boleh kosong untuk Draf. Wajib diisi sebelum diterbitkan."
          ><input v-model="draft.quota" inputmode="numeric" placeholder="Contoh: 120"
        /></TkField>
        <TkImageUpload
          v-model="draft.image"
          label="Poster kajian (opsional)"
          hint="Tampil di daftar kajian dan halaman Jamaah."
          style="grid-column: 1 / -1"
        />
      </div>
      <div class="button-row">
        <TkBtn variant="outline" @click="view = 'list'">Batal</TkBtn>
        <TkBtn v-if="editingId" variant="danger" :disabled="saving" @click="removeCurrent"
          >Hapus kajian</TkBtn
        >
        <TkBtn icon="check" :disabled="saving" @click="save">Simpan kajian</TkBtn>
      </div>
    </TkCard>
    <TkCard v-else class="table-card">
      <div v-if="!guests.length" class="empty-inline">
        Belum ada peserta terdaftar untuk kajian ini.
      </div>
      <div v-for="g in guests" :key="g.id" class="member-row">
        <div class="avatar">{{ g.name.slice(0, 2).toUpperCase() }}</div>
        <div>
          <b>{{ g.name }}</b
          ><span>{{ g.phone }}</span>
        </div>
        <TkPill :tone="g.attended ? 'green' : 'gray'" :icon="g.attended ? 'check' : 'clock'">{{
          g.attended ? 'Hadir' : 'Terdaftar'
        }}</TkPill>
      </div>
    </TkCard>
  </template>

  <template v-else>
    <TkPageTitle title="Kajian" subtitle="Kelola jadwal kajian, pemateri, dan peserta.">
      <TkBtn icon="plus" :disabled="!isMosqueVerified" @click="openForm()">Buat kajian</TkBtn>
    </TkPageTitle>
    <TkLocked
      v-if="!isMosqueVerified"
      text="Masjid harus terverifikasi KYC terlebih dahulu sebelum dapat membuat atau menerbitkan kajian."
      cta="Lihat status KYC"
    />
    <div class="filter-row">
      <label class="search"
        ><input
          v-model="query"
          type="search"
          placeholder="Cari judul atau pemateri..."
          aria-label="Cari kajian"
      /></label>
    </div>
    <div class="event-list">
      <TkCard
        v-for="e in filtered"
        :key="e.id"
        tabindex="0"
        @click="openForm(e)"
        @keydown.enter="openForm(e)"
      >
        <div :class="['event-date', { muted: e.status === 'Ditutup' }]">
          <b>{{ dayOf(e.dateISO) }}</b
          ><span>{{ monthOf(e.dateISO) }}</span>
        </div>
        <img v-if="e.image" :src="e.image" :alt="`Poster ${e.title}`" class="event-thumb" />
        <div class="event-info">
          <h2>{{ e.title }}</h2>
          <p>{{ e.speaker }} · {{ e.time.replace(':', '.') }} WIB · {{ fmtDate(e.dateISO) }}</p>
          <div class="event-meta">
            <TkPill :tone="tone(e.status)">{{ e.status }}</TkPill>
            <span
              ><TkIcon name="users" :size="16" /> {{ e.registered
              }}{{ e.quota ? ` / ${e.quota}` : '' }} peserta</span
            >
            <span v-if="e.attended"><TkIcon name="scan" :size="16" /> {{ e.attended }} hadir</span>
          </div>
        </div>
        <TkIcon name="chevron" />
      </TkCard>
      <TkEmpty v-if="!events.length" mode="empty" @reset="openForm()" />
      <TkCard v-else-if="!filtered.length" class="empty-inline">
        Tidak ada kajian yang cocok dengan “{{ query }}”.
        <TkBtn variant="outline" @click="query = ''">Hapus pencarian</TkBtn>
      </TkCard>
    </div>
  </template>
</template>
