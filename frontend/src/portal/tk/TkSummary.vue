<script setup lang="ts">
import { useRouter } from 'vue-router'

import { usePortalIdentity } from '../identity'
import TkIcon from './TkIcon.vue'
import TkCard from './TkCard.vue'
import TkPill from './TkPill.vue'
import TkProgress from './TkProgress.vue'
import TkPageTitle from './TkPageTitle.vue'
import { tkPages } from '../tkStore'
import type { IconName } from './icons'

const router = useRouter()
const me = usePortalIdentity()
const go = (p: string) => {
  const target = tkPages[p]
  if (target) router.push(target)
}
const cards: {
  title: string
  value: string
  sub: string
  icon: IconName
  page: string
  progress?: number
}[] = [
  {
    title: 'Kas bulan ini',
    value: 'Rp 18.750.000',
    sub: '+12% dari bulan lalu',
    icon: 'wallet',
    page: 'Kas & Laporan',
  },
  {
    title: 'Kampanye aktif',
    value: 'Rp 32.500.000',
    sub: '65% dari target Rp 50.000.000',
    icon: 'heart',
    page: 'Donasi',
    progress: 65,
  },
  {
    title: 'Kajian berikutnya',
    value: 'Kajian Muamalah',
    sub: 'Sabtu, 24 Mei · 19.30 WIB',
    icon: 'calendar',
    page: 'Kajian',
  },
  {
    title: 'Petugas Jumat',
    value: 'Ustadz Ahmad Zaini',
    sub: 'Khotib · Jumat, 23 Mei',
    icon: 'users',
    page: 'Petugas',
  },
]
</script>
<template>
  <TkPageTitle
    :title="`Assalamu’alaikum, ${me.firstName.value}`"
    :subtitle="`Berikut aktivitas ${me.mosqueName.value} hari ini.`"
  />
  <div class="task-banner" role="button" tabindex="0" @click="go('KYC')" @keydown.enter="go('KYC')">
    <div class="icon-round orange"><TkIcon name="clock" /></div>
    <div>
      <b>2 tugas perlu ditindaklanjuti</b><span>Verifikasi KYC dan 1 permintaan tukar jadwal</span>
    </div>
    <TkIcon name="chevron" />
  </div>
  <div class="metric-grid">
    <TkCard
      v-for="c in cards"
      :key="c.title"
      tabindex="0"
      @click="go(c.page)"
      @keydown.enter="go(c.page)"
    >
      <div class="card-top">
        <div class="icon-round"><TkIcon :name="c.icon" /></div>
        <TkIcon name="arrow" :size="18" />
      </div>
      <span class="eyebrow">{{ c.title }}</span>
      <h2 class="metric">{{ c.value }}</h2>
      <TkProgress v-if="c.progress" :value="c.progress" />
      <p>{{ c.sub }}</p>
    </TkCard>
  </div>
  <div class="section-heading">
    <div>
      <h2>Aktivitas terbaru</h2>
      <p>Pembaruan operasional masjid</p>
    </div>
    <button>Lihat semua</button>
  </div>
  <TkCard class="activity-list">
    <div class="activity">
      <div class="icon-round pale"><TkIcon name="heart" /></div>
      <div><b>Donasi online diterima</b><span>Hamba Allah · 10 menit lalu</span></div>
      <strong>+ Rp 250.000</strong>
    </div>
    <div class="activity">
      <div class="icon-round pale"><TkIcon name="calendar" /></div>
      <div><b>3 peserta baru terdaftar</b><span>Kajian Muamalah · 45 menit lalu</span></div>
      <TkPill tone="green" icon="check">Terdaftar</TkPill>
    </div>
  </TkCard>
</template>