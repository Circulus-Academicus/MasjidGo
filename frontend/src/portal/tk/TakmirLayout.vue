<script setup lang="ts">
import '../assets/portal.css'
import '../assets/takmir.css'
import { computed, onBeforeUnmount, onMounted, watch } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import TkIcon from './TkIcon.vue'
import TkBtn from './TkBtn.vue'
import TkPageTitle from './TkPageTitle.vue'
import TkEmpty from './TkEmpty.vue'
import { tk, tkPages } from '../tkStore'
import { useAuthStore } from '@/stores/auth'

import { usePortalIdentity } from '../identity'
import type { IconName } from './icons'

const route = useRoute()
const router = useRouter()
const auth = useAuthStore()
const me = usePortalIdentity()
const nav: [string, IconName][] = [
  ['Ringkasan', 'home'],
  ['Kajian', 'calendar'],
  ['Jumat Berkah', 'heart'],
  ['Scan', 'scan'],
  ['Kas & Laporan', 'wallet'],
  ['Petugas', 'users'],
  ['Panitia', 'user'],
  ['Donasi', 'heart'],
  ['Pengaturan', 'settings'],
]
const mobileNav: [string, IconName][] = [
  ['Ringkasan', 'home'],
  ['Kajian', 'calendar'],
  ['Scan', 'scan'],
  ['Kas & Laporan', 'wallet'],
  ['Lainnya', 'more'],
]
const current = computed(
  () => Object.keys(tkPages).find((k) => tkPages[k] === route.path) ?? 'Ringkasan',
)
const isScan = computed(() => current.value === 'Scan')
const title = computed(() => (current.value === 'KYC' ? 'Daftar Masjid & KYC' : current.value))
const go = (label: string) => {
  const target = tkPages[label]
  if (target) router.push(target)
}
const isActive = (label: string) =>
  current.value === label ||
  (label === 'Lainnya' && ['Petugas', 'Panitia', 'Donasi', 'Pengaturan'].includes(current.value))

watch(
  () => route.path,
  () => (tk.uiState = 'ready'),
)
const closeDialog = () => (tk.correctOpen = false)
const confirm = () => {
  tk.correctOpen = false
  tk.toast = true
  setTimeout(() => (tk.toast = false), 2600)
}
const onKey = (e: KeyboardEvent) => e.key === 'Escape' && tk.correctOpen && closeDialog()
onMounted(() => window.addEventListener('keydown', onKey))
onBeforeUnmount(() => window.removeEventListener('keydown', onKey))
const logout = () => {
  auth.logout()
  router.push('/masuk')
}
</script>

<template>
  <div class="tk">
    <div :class="['app', { 'scan-page': isScan }]">
      <aside class="sidebar">
        <div class="logo">
          <div class="logo-mark"><TkIcon name="mosque" :size="25" /><i /></div>
          <div><strong>MasjidGo</strong><span>Portal Takmir</span></div>
        </div>
        <nav aria-label="Menu utama">
          <button
            v-for="n in nav"
            :key="n[0]"
            :class="{ active: current === n[0] }"
            @click="go(n[0])"
          >
            <TkIcon :name="n[1]" /><span>{{ n[0] }}</span>
          </button>
        </nav>
        <div class="sidebar-help">
          <TkIcon name="heart" /><b>Butuh bantuan?</b><span>Tim MasjidGo siap membantu.</span>
          <button @click="logout">Keluar</button>
        </div>
      </aside>

      <div class="app-main">
        <div v-if="tk.offline" class="offline-ribbon" role="status">
          <TkIcon name="wifi" :size="17" /><b>Offline</b
          ><span>Scan dan transaksi uang dinonaktifkan sampai koneksi kembali.</span>
        </div>
        <header class="topbar">
          <div class="mobile-logo">
            <div class="logo">
              <div class="logo-mark"><TkIcon name="mosque" :size="25" /><i /></div>
            </div>
          </div>
          <button class="mosque-select" aria-label="Pilih masjid aktif">
            <div class="mini-mosque"><TkIcon name="mosque" :size="18" /></div>
            <div>
              <span>Masjid aktif</span><b>{{ me.mosqueName.value }}</b>
            </div>
            <TkIcon name="chevron" :size="16" />
          </button>
          <div class="header-actions">
            <button class="notification" aria-label="Notifikasi">
              <TkIcon name="bell" /><i />
            </button>
            <button class="profile" aria-label="Buka informasi akun" @click="go('Pengaturan')">
              <div class="avatar">{{ me.initials.value }}</div>
              <div>
                <b>{{ me.name.value }}</b
                ><span>{{ me.takmirRole.value }}</span>
              </div>
              <TkIcon name="chevron" :size="15" />
            </button>
          </div>
        </header>

        <router-view v-if="isScan" />
        <main v-else>
          <router-view v-if="tk.uiState === 'ready'" />
          <template v-else>
            <TkPageTitle
              :title="title"
              subtitle="Kelola kebutuhan operasional masjid dengan mudah."
            />
            <TkEmpty :mode="tk.uiState" @reset="tk.uiState = 'ready'" />
          </template>
        </main>
      </div>

      <nav class="bottom-nav" aria-label="Menu bawah">
        <button
          v-for="n in mobileNav"
          :key="n[0]"
          :class="[{ active: isActive(n[0]) }, { 'scan-tab': n[0] === 'Scan' }]"
          @click="go(n[0])"
        >
          <span><TkIcon :name="n[1]" :size="n[0] === 'Scan' ? 26 : 21" /></span><b>{{ n[0] }}</b>
        </button>
      </nav>

      <div v-if="tk.correctOpen" class="modal-backdrop" @mousedown="closeDialog">
        <div
          class="dialog"
          role="dialog"
          aria-modal="true"
          aria-label="Koreksi transaksi"
          @mousedown.stop
        >
          <div class="dialog-icon"><TkIcon name="alert" /></div>
          <h2>Koreksi transaksi ini?</h2>
          <p>
            Entri asal tidak akan dihapus. Sistem membuat entri pembalik berlabel “Koreksi” agar
            jejak kas tetap utuh.
          </p>
          <label
            >Catatan koreksi (wajib)<textarea
              v-model="tk.correctNote"
              placeholder="Contoh: Nominal pada nota tidak sesuai"
            />
          </label>
          <div class="button-row">
            <TkBtn variant="outline" @click="closeDialog">Batal</TkBtn>
            <TkBtn variant="danger" :disabled="!tk.correctNote.trim()" @click="confirm"
              >Buat koreksi</TkBtn
            >
          </div>
        </div>
      </div>
      <div v-if="tk.toast" class="toast" role="status" aria-live="polite">
        <TkIcon name="check" />
        <div>
          <b>Koreksi berhasil dibuat</b><span>Entri pembalik telah ditambahkan ke Buku Kas.</span>
        </div>
      </div>
    </div>
  </div>
</template>