<script setup lang="ts">
import { computed } from 'vue'
import { RouterLink } from 'vue-router'

import AppIcon from '@/components/ui/AppIcon.vue'
import type { IconName } from '@/components/ui/icons'
import { usePortalAccess } from '@/portal/access'
import { getInitials } from '@/utils/format'

defineProps<{
  open: boolean
  name: string
  email: string
  avatarUrl?: string
}>()

defineEmits<{
  logout: []
}>()

const links: { to: string; label: string; icon: IconName }[] = [
  { to: '/profil', label: 'Profil saya', icon: 'user' },
  { to: '/profil/tiket', label: 'Tiket saya', icon: 'ticket' },
  { to: '/profil/donasi', label: 'Riwayat donasi', icon: 'wallet' },
  { to: '/donasi', label: 'Program donasi', icon: 'heart' },
]

// Tautan portal hanya muncul untuk akun yang punya peran (admin / takmir).
const access = usePortalAccess()
const portalLinks = computed(() => {
  const result: { to: string; label: string; icon: IconName }[] = []

  if (access.value.admin) result.push({ to: '/admin/dashboard', label: 'Dashboard Admin', icon: 'compass' })
  if (access.value.takmir) result.push({ to: '/takmir/ringkasan', label: 'Dashboard Takmir', icon: 'home' })

  return result
})
</script>

<template>
  <Transition
    enter-active-class="transition duration-150 ease-out"
    enter-from-class="translate-y-1 opacity-0"
    enter-to-class="translate-y-0 opacity-100"
    leave-active-class="transition duration-100 ease-in"
    leave-from-class="opacity-100"
    leave-to-class="translate-y-1 opacity-0"
  >
    <div
      v-if="open"
      class="absolute top-[calc(100%+0.75rem)] right-0 w-64 overflow-hidden rounded-xl border border-primary-muted/70 bg-surface shadow-pop"
    >
      <div class="flex items-center gap-3 border-b border-border bg-primary-soft/45 px-4 py-3">
        <span
          class="flex h-10 w-10 shrink-0 items-center justify-center overflow-hidden rounded-full bg-primary-dark text-sm font-bold text-white"
        >
          <img
            v-if="avatarUrl"
            :src="avatarUrl"
            :alt="`Foto profil ${name}`"
            class="h-full w-full object-cover"
          />
          <template v-else>{{ getInitials(name) }}</template>
        </span>

        <div class="min-w-0">
          <p class="truncate text-sm font-bold text-text">{{ name }}</p>
          <p class="truncate text-xs text-text-muted">{{ email }}</p>
        </div>
      </div>

      <div class="p-1.5">
        <RouterLink
          v-for="link in links"
          :key="link.to"
          :to="link.to"
          class="flex items-center gap-2.5 rounded-lg px-3 py-2 text-sm font-medium text-text-secondary transition hover:bg-primary-soft/50 hover:text-primary-dark"
        >
          <AppIcon :name="link.icon" :size="17" />
          {{ link.label }}
        </RouterLink>
      </div>

      <div v-if="portalLinks.length" class="border-t border-border p-1.5">
        <RouterLink
          v-for="link in portalLinks"
          :key="link.to"
          :to="link.to"
          class="flex items-center gap-2.5 rounded-lg px-3 py-2 text-sm font-bold text-primary-dark transition hover:bg-primary-soft/50"
        >
          <AppIcon :name="link.icon" :size="17" />
          {{ link.label }}
        </RouterLink>
      </div>

      <div class="border-t border-border p-1.5">
        <button
          type="button"
          class="flex w-full items-center gap-2.5 rounded-lg px-3 py-2 text-sm font-medium text-danger transition hover:bg-danger-soft"
          @click="$emit('logout')"
        >
          <AppIcon name="logout" :size="17" />
          Keluar
        </button>
      </div>
    </div>
  </Transition>
</template>
