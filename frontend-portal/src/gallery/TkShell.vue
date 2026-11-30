<script setup lang="ts">
import TkIcon from "../tk/TkIcon.vue";
import type { IconName } from "../tk/icons";
defineProps<{ current: string; scan?: boolean }>();
const nav: [string, IconName][] = [
  ["Ringkasan", "home"], ["Kajian", "calendar"], ["Jumat Berkah", "heart"], ["Scan", "scan"],
  ["Kas & Laporan", "wallet"], ["Petugas", "users"], ["Panitia", "user"], ["Donasi", "heart"], ["Pengaturan", "settings"],
];
const mobileNav: [string, IconName][] = [["Ringkasan", "home"], ["Kajian", "calendar"], ["Scan", "scan"], ["Kas & Laporan", "wallet"], ["Lainnya", "more"]];
const more = ["Petugas", "Panitia", "Donasi", "Pengaturan"];
</script>
<template>
  <div class="tk">
    <div :class="['app', { 'scan-page': scan }]">
      <aside class="sidebar">
        <div class="logo"><div class="logo-mark"><TkIcon name="mosque" :size="25" /><i /></div><div><strong>MasjidGo</strong><span>Portal Takmir</span></div></div>
        <nav><button v-for="n in nav" :key="n[0]" :class="{ active: current === n[0] }"><TkIcon :name="n[1]" /><span>{{ n[0] }}</span></button></nav>
        <div class="sidebar-help"><TkIcon name="heart" /><b>Butuh bantuan?</b><span>Tim MasjidGo siap membantu.</span><button>Keluar</button></div>
      </aside>
      <div class="app-main">
        <header class="topbar">
          <div class="mobile-logo"><div class="logo"><div class="logo-mark"><TkIcon name="mosque" :size="25" /><i /></div></div></div>
          <button class="mosque-select"><div class="mini-mosque"><TkIcon name="mosque" :size="18" /></div><div><span>Masjid aktif</span><b>Masjid Agung Surakarta</b></div><TkIcon name="chevron" :size="16" /></button>
          <div class="header-actions">
            <button class="notification"><TkIcon name="bell" /><i /></button>
            <button class="profile"><div class="avatar">AR</div><div><b>Arif Rahman</b><span>Owner</span></div><TkIcon name="chevron" :size="15" /></button>
          </div>
        </header>
        <slot v-if="scan" />
        <main v-else><slot /></main>
      </div>
      <nav class="bottom-nav">
        <button v-for="n in mobileNav" :key="n[0]" :class="[{ active: current === n[0] || (n[0] === 'Lainnya' && more.includes(current)) }, { 'scan-tab': n[0] === 'Scan' }]">
          <span><TkIcon :name="n[1]" :size="n[0] === 'Scan' ? 26 : 21" /></span><b>{{ n[0] }}</b>
        </button>
      </nav>
    </div>
  </div>
</template>
