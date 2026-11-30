<script setup lang="ts">
import { Bell, CheckCircle2, ChevronDown, LockKeyhole, LogOut } from "@lucide/vue";
import AppLogo from "../components/AppLogo.vue";
import SearchBox from "../components/SearchBox.vue";
import { menu } from "../data";
defineProps<{ active: string }>();
</script>
<template>
  <div class="adm" style="min-width: 1280px">
    <div class="app-shell">
      <aside class="sidebar">
        <div class="sidebar-logo"><AppLogo /></div>
        <nav>
          <span class="nav-label">MENU UTAMA</span>
          <button v-for="m in menu" :key="m.path" :class="{ active: m.path === active }">
            <component :is="m.icon" :size="19" /><span>{{ m.label }}</span><b v-if="m.path === '/admin/kyc'">12</b>
          </button>
        </nav>
        <div class="sidebar-bottom">
          <div class="system-ok"><span><CheckCircle2 :size="15" /></span><div><strong>Semua sistem normal</strong><small>Diperbarui 1 menit lalu</small></div></div>
          <button><LogOut :size="18" /> Keluar</button>
          <small><LockKeyhole :size="12" /> Dilindungi enkripsi end-to-end</small>
        </div>
      </aside>
      <div class="app-main">
        <header class="topbar">
          <SearchBox placeholder="Cari masjid atau transaksi..." />
          <div class="topbar-right">
            <button class="notification" aria-label="Notifikasi"><Bell :size="20" /><span /></button>
            <div class="profile-wrap">
              <button class="avatar"><i>FR</i><div><strong>Fajar Ramadhan</strong><span>Super Admin</span></div><ChevronDown :size="15" /></button>
            </div>
          </div>
        </header>
        <main class="content"><slot /></main>
      </div>
    </div>
  </div>
</template>
