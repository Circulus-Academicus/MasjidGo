<script setup lang="ts">
import '../assets/portal.css'
import '../assets/admin.css'
import { onBeforeUnmount, onMounted, ref } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import {
  ArrowLeft,
  Bell,
  CheckCircle2,
  ChevronDown,
  Clock3,
  IdCard,
  LockKeyhole,
  LogOut,
  Mail,
  ShieldCheck,
} from '@lucide/vue'
import AppLogo from './AppLogo.vue'
import SearchBox from './SearchBox.vue'
import ContentState from './ContentState.vue'
import GlobalOverlays from './GlobalOverlays.vue'
import { menu } from '../data'
import { useAuthStore } from '@/stores/auth'

import { usePortalIdentity } from '../identity'
import { ui } from '../store'

const route = useRoute()
const router = useRouter()
const auth = useAuthStore()
const me = usePortalIdentity()
const states = [
  ['data', 'Data'],
  ['loading', 'Memuat'],
  ['empty', 'Kosong'],
  ['error', 'Error'],
] as const
const isActive = (path: string) => route.path === path || route.path.startsWith(path + '/')
const goJamaah = () => {
  profileOpen.value = false
  router.push('/')
}
const logout = () => {
  profileOpen.value = false
  auth.logout()
  router.push('/masuk')
}

// menu profil admin
const profileOpen = ref(false)
const profileRef = ref<HTMLElement | null>(null)
const onDocClick = (e: MouseEvent) => {
  if (profileOpen.value && profileRef.value && !profileRef.value.contains(e.target as Node))
    profileOpen.value = false
}
const onKey = (e: KeyboardEvent) => e.key === 'Escape' && (profileOpen.value = false)
onMounted(() => {
  document.addEventListener('mousedown', onDocClick)
  window.addEventListener('keydown', onKey)
})
onBeforeUnmount(() => {
  document.removeEventListener('mousedown', onDocClick)
  window.removeEventListener('keydown', onKey)
})
</script>

<template>
  <div class="adm" style="min-width: 1280px">
    <div class="app-shell">
      <aside class="sidebar">
        <div class="sidebar-logo"><AppLogo /></div>
        <nav>
          <span class="nav-label">MENU UTAMA</span>
          <button
            v-for="m in menu"
            :key="m.path"
            :class="{ active: isActive(m.path) }"
            @click="router.push(m.path)"
          >
            <component :is="m.icon" :size="19" />
            <span>{{ m.label }}</span>
            <b v-if="m.path === '/kyc'">12</b>
          </button>
        </nav>
        <div class="sidebar-bottom">
          <div class="system-ok">
            <span><CheckCircle2 :size="15" /></span>
            <div><strong>Semua sistem normal</strong><small>Diperbarui 1 menit lalu</small></div>
          </div>
          <button class="sidebar-jamaah" @click="goJamaah">
            <ArrowLeft :size="18" /> Kembali ke Jamaah
          </button>
          <button @click="logout"><LogOut :size="18" /> Keluar</button>
          <small><LockKeyhole :size="12" /> Dilindungi enkripsi end-to-end</small>
        </div>
      </aside>

      <div class="app-main">
        <header class="topbar">
          <SearchBox placeholder="Cari masjid atau transaksi..." />
          <div class="topbar-right">
            <div
              class="state-switch"
              title="Hanya untuk demo: pratinjau tampilan Memuat, Kosong, dan Error"
            >
              <span class="state-label">Pratinjau:</span>
              <button
                v-for="s in states"
                :key="s[0]"
                :class="{ active: ui.viewState === s[0] }"
                @click="ui.viewState = s[0]"
              >
                {{ s[1] }}
              </button>
            </div>
            <button class="notification" aria-label="Notifikasi">
              <Bell :size="20" /><span />
            </button>
            <div ref="profileRef" class="profile-wrap">
              <button
                class="avatar"
                aria-haspopup="menu"
                :aria-expanded="profileOpen"
                @click="profileOpen = !profileOpen"
              >
                <i>{{ me.initials.value }}</i>
                <div>
                  <strong>{{ me.name.value }}</strong
                  ><span>Admin Pusat</span>
                </div>
                <ChevronDown :size="15" :class="{ 'chev-open': profileOpen }" />
              </button>
              <div v-if="profileOpen" class="profile-menu" role="menu" aria-label="Profil admin">
                <div class="profile-head">
                  <i>{{ me.initials.value }}</i>
                  <div>
                    <strong>{{ me.name.value }}</strong
                    ><span class="profile-role"><ShieldCheck :size="12" /> Admin Pusat</span>
                  </div>
                </div>
                <dl class="profile-list">
                  <div>
                    <dt><Mail :size="13" /> Email</dt>
                    <dd>{{ me.email.value }}</dd>
                  </div>
                  <div>
                    <dt><IdCard :size="13" /> ID Admin</dt>
                    <dd class="mono">ADM-0001</dd>
                  </div>
                  <div>
                    <dt><Clock3 :size="13" /> Login terakhir</dt>
                    <dd>18 Jun 2025, 08.12 WIB</dd>
                  </div>
                  <div>
                    <dt><LockKeyhole :size="13" /> Hak akses</dt>
                    <dd>Verifikasi KYC, Moderasi, Masjid, Webhook</dd>
                  </div>
                </dl>
                <button class="profile-jamaah" role="menuitem" @click="goJamaah">
                  <ArrowLeft :size="16" /> Kembali ke Jamaah
                </button>
                <button class="profile-logout" role="menuitem" @click="logout">
                  <LogOut :size="16" /> Keluar
                </button>
              </div>
            </div>
          </div>
        </header>
        <main class="content">
          <ContentState :state="ui.viewState" @retry="ui.viewState = 'data'">
            <router-view />
          </ContentState>
        </main>
      </div>
      <GlobalOverlays />
    </div>
  </div>
</template>
