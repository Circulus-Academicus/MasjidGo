<script setup lang="ts">
import { computed } from 'vue'
import { RouterLink } from 'vue-router'

import AppIcon from '@/components/ui/AppIcon.vue'
import type { IconName } from '@/components/ui/icons'
import { usePortalAccess } from '@/portal/access'

export type SettingKey = 'edit' | 'sandi' | 'notifikasi' | 'bantuan'

defineEmits<{
  select: [key: SettingKey]
  logout: []
}>()

const access = usePortalAccess()

const portalLinks = computed(() => {
  const result: { to: string; label: string; description: string; icon: IconName }[] = []

  if (access.value.admin) {
    result.push({
      to: '/admin/dashboard',
      label: 'Dashboard Admin',
      description: 'Kelola verifikasi KYC, masjid, dan moderasi platform',
      icon: 'compass',
    })
  }

  if (access.value.takmir) {
    result.push({
      to: '/takmir/ringkasan',
      label: 'Dashboard Takmir',
      description: 'Kelola masjid, kajian, Jumat Berkah, dan kas takmir',
      icon: 'home',
    })
  }

  return result
})

const menuItems: { key: SettingKey; label: string; description: string; icon: IconName }[] = [
  { key: 'edit', label: 'Edit profil', description: 'Perbarui nama, kontak, dan lokasi', icon: 'user' },
  { key: 'sandi', label: 'Ganti kata sandi', description: 'Perbarui kata sandi akunmu', icon: 'lock' },
  { key: 'notifikasi', label: 'Pengaturan notifikasi', description: 'Atur pengingat kajian dan tiket', icon: 'bell' },
  { key: 'bantuan', label: 'Bantuan & dukungan', description: 'Panduan penggunaan dan kontak admin', icon: 'help' },
]
</script>

<template>
  <div class="space-y-5">
    <section v-if="portalLinks.length" class="card overflow-hidden border-primary-muted">
      <div class="border-b border-border bg-primary-soft/55 px-5 py-3.5">
        <p class="text-[11px] font-bold tracking-[0.14em] text-primary-dark uppercase">
          Portal pengelolaan
        </p>
      </div>

      <RouterLink
        v-for="(link, idx) in portalLinks"
        :key="link.to"
        :to="link.to"
        class="group flex w-full items-center gap-3 px-5 py-4 text-left transition hover:bg-primary-soft/40"
        :class="{ 'border-b border-border': idx < portalLinks.length - 1 }"
      >
        <span
          class="flex h-9 w-9 shrink-0 items-center justify-center rounded-lg bg-primary-dark text-white transition group-hover:bg-primary-hover"
        >
          <AppIcon :name="link.icon" :size="17" />
        </span>
        <span class="min-w-0 flex-1">
          <span class="block text-sm font-bold text-text group-hover:text-primary-dark">
            {{ link.label }}
          </span>
          <span class="block truncate text-xs text-text-muted">
            {{ link.description }}
          </span>
        </span>
        <AppIcon
          name="chevronRight"
          :size="16"
          class="text-text-muted transition group-hover:translate-x-0.5 group-hover:text-primary-dark"
        />
      </RouterLink>
    </section>

    <section class="card overflow-hidden">
      <div class="border-b border-border bg-primary-soft/40 px-5 py-3.5">
        <p class="text-[11px] font-bold tracking-[0.14em] text-primary-dark uppercase">
          Aktivitas saya
        </p>
      </div>

      <RouterLink
        to="/profil/donasi"
        class="group flex w-full items-center gap-3 border-b border-border px-5 py-4 text-left transition hover:bg-primary-soft/40"
      >
        <span
          class="flex h-9 w-9 shrink-0 items-center justify-center rounded-lg bg-secondary-soft text-secondary transition group-hover:bg-secondary group-hover:text-white"
        >
          <AppIcon name="wallet" :size="17" />
        </span>
        <span class="min-w-0 flex-1">
          <span class="block text-sm font-semibold text-text group-hover:text-primary-dark">
            Riwayat donasi
          </span>
          <span class="block truncate text-xs text-text-muted">
            Status pembayaran dan program yang kamu dukung
          </span>
        </span>
        <AppIcon
          name="chevronRight"
          :size="16"
          class="text-text-muted transition group-hover:translate-x-0.5 group-hover:text-primary-dark"
        />
      </RouterLink>

      <RouterLink
        to="/profil/tiket"
        class="group flex w-full items-center gap-3 px-5 py-4 text-left transition hover:bg-primary-soft/40"
      >
        <span
          class="flex h-9 w-9 shrink-0 items-center justify-center rounded-lg bg-primary-soft text-primary-dark transition group-hover:bg-primary-dark group-hover:text-white"
        >
          <AppIcon name="ticket" :size="17" />
        </span>
        <span class="min-w-0 flex-1">
          <span class="block text-sm font-semibold text-text group-hover:text-primary-dark">
            Tiket saya
          </span>
          <span class="block truncate text-xs text-text-muted">
            E-tiket kajian dan kupon Jumat Berkah
          </span>
        </span>
        <AppIcon
          name="chevronRight"
          :size="16"
          class="text-text-muted transition group-hover:translate-x-0.5 group-hover:text-primary-dark"
        />
      </RouterLink>
    </section>

    <section class="card overflow-hidden">
      <div class="border-b border-border bg-primary-soft/40 px-5 py-3.5">
        <p class="text-[11px] font-bold tracking-[0.14em] text-primary-dark uppercase">
          Pengaturan akun
        </p>
      </div>

      <ul class="divide-y divide-border">
        <li v-for="item in menuItems" :key="item.key">
          <button
            type="button"
            class="group flex w-full items-center gap-3 px-5 py-4 text-left transition hover:bg-primary-soft/40"
            @click="$emit('select', item.key)"
          >
            <span
              class="flex h-9 w-9 shrink-0 items-center justify-center rounded-lg bg-primary-soft text-primary-dark transition group-hover:bg-primary-dark group-hover:text-white"
            >
              <AppIcon :name="item.icon" :size="17" />
            </span>
            <span class="min-w-0 flex-1">
              <span class="block text-sm font-semibold text-text group-hover:text-primary-dark">
                {{ item.label }}
              </span>
              <span class="block truncate text-xs text-text-muted">{{ item.description }}</span>
            </span>
            <AppIcon
              name="chevronRight"
              :size="16"
              class="text-text-muted transition group-hover:translate-x-0.5 group-hover:text-primary-dark"
            />
          </button>
        </li>

        <!-- "Tentang" sudah punya halaman sendiri (AboutView), jadi tidak memakai popup. -->
        <li>
          <RouterLink
            to="/about"
            class="group flex w-full items-center gap-3 px-5 py-4 text-left transition hover:bg-primary-soft/40"
          >
            <span
              class="flex h-9 w-9 shrink-0 items-center justify-center rounded-lg bg-primary-soft text-primary-dark transition group-hover:bg-primary-dark group-hover:text-white"
            >
              <AppIcon name="info" :size="17" />
            </span>
            <span class="min-w-0 flex-1">
              <span class="block text-sm font-semibold text-text group-hover:text-primary-dark">
                Tentang MasjidGo
              </span>
              <span class="block truncate text-xs text-text-muted">Informasi tentang aplikasi</span>
            </span>
            <AppIcon
              name="chevronRight"
              :size="16"
              class="text-text-muted transition group-hover:translate-x-0.5 group-hover:text-primary-dark"
            />
          </RouterLink>
        </li>
      </ul>
    </section>

    <div
      class="flex flex-wrap items-center justify-between gap-3 rounded-xl border border-border bg-surface px-5 py-4"
    >
      <p class="text-xs font-medium text-text-muted">
        MasjidGo v0.1 · <span class="font-semibold text-primary-dark">Portal Jamaah</span>
      </p>
      <button
        type="button"
        class="btn btn-ghost btn-sm text-danger hover:bg-danger-soft"
        @click="$emit('logout')"
      >
        <AppIcon name="logout" :size="15" />
        Keluar
      </button>
    </div>
  </div>
</template>