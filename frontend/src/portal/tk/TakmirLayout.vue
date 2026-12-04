<script setup lang="ts">
import '../assets/portal.css'
import '../assets/takmir.css'
import { computed, onBeforeUnmount, onMounted, ref, watch } from 'vue'
import { useRoute, useRouter } from 'vue-router'

import { useAuthStore } from '@/stores/auth'

import { usePortalIdentity } from '../identity'
import { loadTakmirPortal, tk, tkPages } from '../tkStore'
import TkEmpty from './TkEmpty.vue'
import TkIcon from './TkIcon.vue'
import TkPageTitle from './TkPageTitle.vue'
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
  (label === 'Lainnya' &&
    ['Jumat Berkah', 'Petugas', 'Panitia', 'Donasi', 'Pengaturan'].includes(current.value))

watch(
  () => route.path,
  () => {
    tk.uiState = 'ready'
    menuOpen.value = false
  },
)

/* ---- menu profil: pengaturan, halaman Jamaah, keluar ---- */
const menuOpen = ref(false)
const menuRef = ref<HTMLElement | null>(null)
const onDocClick = (e: MouseEvent) => {
  if (menuOpen.value && menuRef.value && !menuRef.value.contains(e.target as Node))
    menuOpen.value = false
}
const onKey = (e: KeyboardEvent) => e.key === 'Escape' && (menuOpen.value = false)
onMounted(() => {
  document.addEventListener('mousedown', onDocClick)
  window.addEventListener('keydown', onKey)
  void loadTakmirPortal()
})
onBeforeUnmount(() => {
  document.removeEventListener('mousedown', onDocClick)
  window.removeEventListener('keydown', onKey)
})
const toJamaah = () => {
  menuOpen.value = false
  router.push('/')
}
const logout = () => {
  menuOpen.value = false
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
          <button @click="toJamaah">Kembali ke Halaman Jamaah</button>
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
            <div ref="menuRef" class="profile-wrap">
              <button
                class="profile"
                aria-haspopup="menu"
                :aria-expanded="menuOpen"
                aria-label="Menu akun"
                @click="menuOpen = !menuOpen"
              >
                <div class="avatar">{{ me.initials.value }}</div>
                <div>
                  <b>{{ me.name.value }}</b
                  ><span>{{ me.takmirRole.value }}</span>
                </div>
                <TkIcon name="chevron" :size="15" />
              </button>
              <div v-if="menuOpen" class="profile-menu" role="menu" aria-label="Menu akun">
                <div class="profile-menu-head">
                  <b>{{ me.name.value }}</b
                  ><span>{{ me.email.value }}</span>
                </div>
                <button role="menuitem" @click="go('Pengaturan')">
                  <TkIcon name="settings" :size="17" /> Akun &amp; Pengaturan
                </button>
                <button role="menuitem" @click="toJamaah">
                  <TkIcon name="home" :size="17" /> Kembali ke Halaman Jamaah
                </button>
                <button role="menuitem" class="danger" @click="logout">
                  <TkIcon name="x" :size="17" /> Keluar
                </button>
              </div>
            </div>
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

      <div v-if="tk.toastMsg" class="toast" role="status" aria-live="polite">
        <TkIcon name="check" />
        <div>
          <b>Berhasil</b><span>{{ tk.toastMsg }}</span>
        </div>
      </div>
    </div>
  </div>
</template>
