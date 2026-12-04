<script setup lang="ts">
import { useRouter } from 'vue-router'

import { useAuthStore } from '@/stores/auth'

import { tk, tkPages } from '../tkStore'
import TkCard from './TkCard.vue'
import TkIcon from './TkIcon.vue'
import TkPageTitle from './TkPageTitle.vue'
import type { IconName } from './icons'

const router = useRouter()
const auth = useAuthStore()
const go = (label: string) => {
  const target = tkPages[label]
  if (target) router.push(target)
}
const items: [string, IconName, string][] = [
  ['Jumat Berkah', 'utensils', 'Program & kupon makanan Jumat'],
  ['Donasi', 'heart', 'Kelola kampanye donasi'],
  ['Petugas', 'users', 'Kelola jadwal petugas sholat'],
  ['Panitia', 'user', 'Akses pengurus masjid'],
  ['Pengaturan', 'settings', 'Kelola akun & pengaturan'],
]
const states = [
  ['ready', 'Normal'],
  ['loading', 'Memuat'],
  ['empty', 'Kosong'],
  ['error', 'Error'],
] as const
const logout = () => {
  auth.logout()
  router.push('/masuk')
}
</script>

<template>
  <TkPageTitle title="Lainnya" subtitle="Kelola operasional, tim, dan pengaturan portal." />
  <div class="more-grid">
    <TkCard
      v-for="it in items"
      :key="it[0]"
      tabindex="0"
      @click="go(it[0])"
      @keydown.enter="go(it[0])"
    >
      <div class="icon-round"><TkIcon :name="it[1]" /></div>
      <div>
        <b>{{ it[0] }}</b
        ><span>{{ it[2] }}</span>
      </div>
      <TkIcon name="chevron" />
    </TkCard>
  </div>

  <div class="section-heading">
    <div>
      <h2>Akun</h2>
      <p>Pindah halaman atau keluar dari akun</p>
    </div>
  </div>
  <div class="more-grid">
    <TkCard tabindex="0" @click="router.push('/')" @keydown.enter="router.push('/')">
      <div class="icon-round"><TkIcon name="home" /></div>
      <div>
        <b>Kembali ke Halaman Jamaah</b><span>Beranda, jelajahi masjid, tiket, donasi</span>
      </div>
      <TkIcon name="chevron" />
    </TkCard>
    <TkCard class="danger-card" tabindex="0" @click="logout" @keydown.enter="logout">
      <div class="icon-round danger"><TkIcon name="x" /></div>
      <div><b>Keluar</b><span>Akhiri sesi dan kembali ke halaman masuk</span></div>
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
