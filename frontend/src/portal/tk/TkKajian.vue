<script setup lang="ts">
import { ref } from 'vue'
import TkIcon from './TkIcon.vue'
import TkCard from './TkCard.vue'
import TkBtn from './TkBtn.vue'
import TkTable from './TkTable.vue'
import TkPageTitle from './TkPageTitle.vue'

const view = ref<'list' | 'form'>('list')
const tab = ref<'detail' | 'peserta'>('detail')
const events = [
  {
    d: '24',
    m: 'MEI',
    t: 'Tafsir Ayat-Ayat Muamalah Kontemporer',
    p: 'Ustadz Dr. Abdullah Faqih · 19.30 WIB',
    q: '48 / 120 peserta',
    h: '0 hadir',
    open: true,
  },
  {
    d: '31',
    m: 'MEI',
    t: 'Pelatihan Pengurusan Jenazah',
    p: 'Ustadz Muhammad Ridwan · 08.00 WIB',
    q: '36 / 80 peserta',
  },
  {
    d: '12',
    m: 'APR',
    t: 'Pesantren Kilat Remaja Masjid',
    p: 'Selesai · 184 peserta hadir',
    muted: true,
  },
]
</script>
<template>
  <template v-if="view === 'form'">
    <TkPageTitle
      title="Buat Kajian"
      subtitle="Lengkapi informasi kajian dan data pendaftaran jamaah."
    >
      <TkBtn variant="ghost" @click="view = 'list'">Kembali</TkBtn>
    </TkPageTitle>
    <div class="subtabs">
      <button :class="{ active: tab === 'detail' }" @click="tab = 'detail'">Detail kajian</button>
      <button :class="{ active: tab === 'peserta' }" @click="tab = 'peserta'">
        Peserta <span>48</span>
      </button>
    </div>
    <TkCard v-if="tab === 'detail'">
      <div class="form-grid">
        <label class="wide"
          >Judul kajian<input value="Tafsir Ayat-Ayat Muamalah Kontemporer"
        /></label>
        <label>Pemateri<input value="Ustadz Dr. Abdullah Faqih" /></label>
        <label>Tanggal dan waktu<input value="24 Mei 2025, 19.30 WIB" /></label>
        <label>Kuota peserta<input placeholder="Masukkan jumlah peserta" /></label>
      </div>
      <div class="button-row"><TkBtn icon="check">Simpan kajian</TkBtn></div>
    </TkCard>
    <TkCard v-else class="table-card"><TkTable kind="participants" /></TkCard>
  </template>
  <template v-else>
    <TkPageTitle title="Kajian" subtitle="Kelola jadwal kajian, pemateri, dan peserta.">
      <TkBtn icon="plus" @click="view = 'form'">Buat kajian</TkBtn>
    </TkPageTitle>
    <div class="filter-row"><div class="search">Cari kajian...</div></div>
    <div class="event-list">
      <TkCard
        v-for="e in events"
        :key="e.t"
        :tabindex="e.open ? 0 : undefined"
        @click="view = 'form'"
      >
        <div :class="['event-date', { muted: e.muted }]">
          <b>{{ e.d }}</b
          ><span>{{ e.m }}</span>
        </div>
        <div class="event-info">
          <h2>{{ e.t }}</h2>
          <p>{{ e.p }}</p>
          <div v-if="e.q" class="event-meta">
            <span><TkIcon name="users" :size="16" /> {{ e.q }}</span>
            <span v-if="e.h"><TkIcon name="scan" :size="16" /> {{ e.h }}</span>
          </div>
        </div>
        <TkIcon name="chevron" />
      </TkCard>
    </div>
  </template>
</template>
