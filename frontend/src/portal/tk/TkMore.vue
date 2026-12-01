<script setup lang="ts">
import { useRouter } from 'vue-router'
import TkIcon from './TkIcon.vue'
import TkCard from './TkCard.vue'
import TkPageTitle from './TkPageTitle.vue'
import { tk, tkPages } from '../tkStore'
import type { IconName } from './icons'

const router = useRouter()
const items: [string, IconName][] = [
  ['Petugas', 'users'],
  ['Panitia', 'user'],
  ['Donasi', 'heart'],
  ['Pengaturan', 'settings'],
]
const states = [
  ['ready', 'Normal'],
  ['loading', 'Memuat'],
  ['empty', 'Kosong'],
  ['error', 'Error'],
] as const
const goPage = (key: string) => {
  const target = tkPages[key]
  if (target) router.push(target)
}
</script>
<template>
  <TkPageTitle title="Lainnya" subtitle="Kelola operasional, tim, dan pengaturan portal." />
  <div class="more-grid">
    <TkCard
      v-for="it in items"
      :key="it[0]"
      tabindex="0"
      @click="goPage(it[0])"
      @keydown.enter="goPage(it[0])"
    >
      <div class="icon-round"><TkIcon :name="it[1]" /></div>
      <div>
        <b>{{ it[0] }}</b
        ><span>{{
          it[0] === 'Panitia' ? 'Akses pengurus masjid' : 'Kelola ' + it[0].toLowerCase()
        }}</span>
      </div>
      <TkIcon name="chevron" />
    </TkCard>
  </div>
  <TkCard>
    <div class="section-heading">
      <div>
        <h2>Pratinjau state sistem</h2>
        <p>Hanya untuk demo: tampilan Normal, Memuat, Kosong, dan Error</p>
      </div>
    </div>
    <div class="state-tabs wrap">
      <button
        v-for="s in states"
        :key="s[0]"
        :class="{ active: tk.uiState === s[0] }"
        @click="tk.uiState = s[0]"
      >
        {{ s[1] }}
      </button>
    </div>
    <div class="switch-row">
      <div class="icon-round pale"><TkIcon name="wifi" /></div>
      <div><b>Mode Offline</b><span>Scan dan aksi uang dinonaktifkan dengan aman</span></div>
      <button
        :class="['switch', { on: tk.offline }]"
        role="switch"
        :aria-checked="tk.offline"
        aria-label="Mode offline"
        @click="tk.offline = !tk.offline"
      >
        <i />
      </button>
    </div>
  </TkCard>
</template>