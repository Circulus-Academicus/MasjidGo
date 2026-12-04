<script setup lang="ts">
import { computed, watch } from 'vue'
import { RouterLink, useRouter } from 'vue-router'

import AppIcon from '@/components/ui/AppIcon.vue'
import HeaderNotificationsDropdown from '@/components/layout/HeaderNotificationsDropdown.vue'
import HeaderProfileDropdown from '@/components/layout/HeaderProfileDropdown.vue'
import { useDropdownMenu } from '@/composables/useDropdownMenu'
import { useToast } from '@/composables/useToast'
import { useAuthStore } from '@/stores/auth'
import { useNotificationStore } from '@/stores/notifications'
import { getInitials } from '@/utils/format'

type MenuName = 'notifications' | 'profile'

const router = useRouter()
const { show } = useToast()
const auth = useAuthStore()
const notifications = useNotificationStore()

const { containerRef, openMenu, toggle, close } = useDropdownMenu<MenuName>()

const unreadCount = computed(() => notifications.unreadCount)
const initials = computed(() => getInitials(auth.profile.name))

watch(
  () => auth.isLoggedIn,
  (isLoggedIn) => {
    if (isLoggedIn) void notifications.load()
    else notifications.reset()
  },
  { immediate: true },
)

function handleLogout() {
  close()
  auth.logout()
  notifications.reset()
  show('Kamu sudah keluar dari akun.', 'info')
  router.push('/')
}
</script>

<template>
  <div ref="containerRef" class="relative ml-auto flex items-center gap-1 sm:gap-1.5">
    <template v-if="auth.isLoggedIn">
      <button
        type="button"
        class="btn btn-ghost btn-icon relative hover:text-primary-dark"
        :aria-expanded="openMenu === 'notifications'"
        aria-haspopup="true"
        aria-label="Notifikasi"
        @click="toggle('notifications')"
      >
        <AppIcon name="bell" :size="20" />

        <span
          v-if="unreadCount"
          class="absolute top-2 right-2 flex h-4 min-w-4 items-center justify-center rounded-full bg-secondary px-1 text-[10px] font-bold text-white ring-2 ring-surface"
        >
          {{ unreadCount }}
        </span>
      </button>

      <span class="mx-0.5 hidden h-8 w-px bg-border sm:block" />

      <button
        type="button"
        class="flex items-center gap-2 rounded-full p-1 pr-1 transition hover:bg-primary-soft/60 sm:pr-2.5"
        :aria-expanded="openMenu === 'profile'"
        aria-haspopup="true"
        aria-label="Menu profil"
        @click="toggle('profile')"
      >
        <span
          class="flex h-9 w-9 items-center justify-center overflow-hidden rounded-full bg-primary-soft text-sm font-bold text-primary-dark ring-1 ring-primary-muted"
        >
          <img
            v-if="auth.profile.avatarUrl"
            :src="auth.profile.avatarUrl"
            :alt="`Foto profil ${auth.profile.name}`"
            class="h-full w-full object-cover"
          />
          <template v-else>{{ initials }}</template>
        </span>

        <span class="hidden text-left leading-tight sm:block">
          <span class="block max-w-32 truncate text-sm font-semibold text-text">
            {{ auth.profile.name }}
          </span>
          <span class="block text-[11px] text-text-muted">Jamaah</span>
        </span>

        <AppIcon
          name="chevronDown"
          :size="14"
          class="hidden text-text-muted transition sm:block"
          :class="openMenu === 'profile' && 'rotate-180 text-primary-dark'"
        />
      </button>

      <HeaderNotificationsDropdown
        :open="openMenu === 'notifications'"
        :items="notifications.items"
        :unread-count="unreadCount"
        @select="notifications.markRead"
        @mark-all="notifications.markAllRead"
      />

      <HeaderProfileDropdown
        :open="openMenu === 'profile'"
        :name="auth.profile.name"
        :email="auth.profile.email"
        :avatar-url="auth.profile.avatarUrl"
        @logout="handleLogout"
      />
    </template>

    <template v-else>
      <RouterLink to="/masuk" class="btn btn-ghost btn-md">Masuk</RouterLink>
      <RouterLink
        to="/daftar"
        class="btn btn-primary btn-md hidden bg-primary-dark hover:bg-primary-hover sm:inline-flex"
      >
        Daftar
      </RouterLink>
    </template>
  </div>
</template>
