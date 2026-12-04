<script setup lang="ts">
import { computed } from 'vue'
import { useRouter } from 'vue-router'

import { usePortalIdentity } from '../identity'
import {
  campaigns,
  events,
  jumatPrograms,
  ledger,
  ledgerSummary,
  roster,
  swaps,
  tk,
  tkPages,
} from '../tkStore'
import { fmtDate, rupiah } from './format'
import TkCard from './TkCard.vue'
import TkEmpty from './TkEmpty.vue'
import TkIcon from './TkIcon.vue'
import TkPageTitle from './TkPageTitle.vue'
import TkPill from './TkPill.vue'
import TkProgress from './TkProgress.vue'
import type { IconName } from './icons'

const router = useRouter()
const me = usePortalIdentity()
const go = (p: string) => {
  const target = tkPages[p]
  if (target) router.push(target)
}

const campaign = computed(() => campaigns.find((c) => c.status === 'Aktif'))
const nextEvent = computed(
  () =>
    [...events]
      .filter((e) => e.status === 'Terbit')
      .sort((a, b) => a.dateISO.localeCompare(b.dateISO))[0],
)
const duty = computed(() => roster[0])
const khotib = computed(() => duty.value?.slots.find((s) => s.role === 'Khotib')?.name)
const pct = computed(() =>
  campaign.value && campaign.value.target > 0
    ? Math.min(100, Math.round((campaign.value.collected / campaign.value.target) * 100))
    : 0,
)
const recentLedger = computed(() => ledger.slice(0, 4))

const cards = computed<
  { title: string; value: string; sub: string; icon: IconName; page: string; progress?: number }[]
>(() => [
  {
    title: 'Kas bulan ini',
    value: rupiah(ledgerSummary.value.balance),
    sub: `Surplus ${rupiah(ledgerSummary.value.surplus)} periode ini`,
    icon: 'wallet',
    page: 'Kas & Laporan',
  },
  campaign.value
    ? {
        title: 'Kampanye aktif',
        value: rupiah(campaign.value.collected),
        sub: `${pct.value}% dari target ${rupiah(campaign.value.target)}`,
        icon: 'heart',
        page: 'Donasi',
        progress: pct.value,
      }
    : {
        title: 'Kampanye aktif',
        value: 'Belum ada',
        sub: 'Buat kampanye di menu Donasi',
        icon: 'heart',
        page: 'Donasi',
      },
  nextEvent.value
    ? {
        title: 'Kajian berikutnya',
        value: nextEvent.value.title,
        sub: `${fmtDate(nextEvent.value.dateISO)} · ${nextEvent.value.time.replace(':', '.')} WIB`,
        icon: 'calendar',
        page: 'Kajian',
      }
    : {
        title: 'Kajian berikutnya',
        value: 'Belum ada',
        sub: 'Buat kajian di menu Kajian',
        icon: 'calendar',
        page: 'Kajian',
      },
  {
    title: 'Petugas Jumat',
    value: khotib.value ?? 'Slot kosong',
    sub: `Khotib · ${duty.value?.date ?? '-'}`,
    icon: 'users',
    page: 'Petugas',
  },
])

const tasks = computed(() => (tk.kycStatus === 'approved' ? 0 : 1) + swaps.length)
const taskText = computed(() =>
  [
    tk.kycStatus === 'approved' ? '' : 'Verifikasi KYC',
    swaps.length ? `${swaps.length} permintaan tukar jadwal` : '',
  ]
    .filter(Boolean)
    .join(' dan '),
)
const openTask = () => go(tk.kycStatus === 'approved' ? 'Petugas' : 'KYC')
const activeJumat = computed(
  () => jumatPrograms.find((j) => j.status === 'Berjalan') ?? jumatPrograms[0],
)
const jumatSub = computed(() =>
  activeJumat.value
    ? `${activeJumat.value.title} · ${activeJumat.value.claimed}/${activeJumat.value.quota} kupon diklaim`
    : 'Kelola program & kupon makanan Jumat Berkah',
)
</script>

<template>
  <TkPageTitle
    :title="`Assalamu’alaikum, ${me.firstName.value}`"
    :subtitle="`Berikut aktivitas ${me.mosqueName.value} hari ini.`"
  />
  <div
    v-if="tasks"
    class="task-banner"
    role="button"
    tabindex="0"
    @click="openTask"
    @keydown.enter="openTask"
  >
    <div class="icon-round orange"><TkIcon name="clock" /></div>
    <div>
      <b>{{ tasks }} tugas perlu ditindaklanjuti</b><span>{{ taskText }}</span>
    </div>
    <TkIcon name="chevron" />
  </div>
  <TkCard
    class="quick-action-card"
    role="button"
    tabindex="0"
    @click="go('Jumat Berkah')"
    @keydown.enter="go('Jumat Berkah')"
  >
    <div class="icon-round"><TkIcon name="utensils" /></div>
    <div class="quick-action-body">
      <span class="eyebrow">Pintasan Cepat</span>
      <b>Jumat Berkah</b>
      <span>{{ jumatSub }}</span>
    </div>
    <span class="quick-action-cta">Kelola <TkIcon name="arrow" :size="16" /></span>
  </TkCard>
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
      <TkProgress v-if="c.progress !== undefined" :value="c.progress" />
      <p>{{ c.sub }}</p>
    </TkCard>
  </div>
  <div class="section-heading">
    <div>
      <h2>Aktivitas terbaru</h2>
      <p>Pembaruan operasional masjid</p>
    </div>
    <button @click="go('Kas & Laporan')">Lihat semua</button>
  </div>
  <TkCard v-if="recentLedger.length" class="activity-list">
    <div v-for="item in recentLedger" :key="item.id" class="activity">
      <div class="icon-round pale">
        <TkIcon :name="item.kind === 'Online' ? 'heart' : 'wallet'" />
      </div>
      <div>
        <b>{{ item.title }}</b
        ><span>{{ item.note }} · {{ fmtDate(item.date) }}</span>
      </div>
      <strong :class="item.sign === 1 ? 'positive' : ''">
        {{ item.sign === 1 ? '+' : '-' }} {{ rupiah(item.amount) }}
      </strong>
    </div>
  </TkCard>
  <TkEmpty v-else mode="empty" @reset="go('Kas & Laporan')" />
</template>
