import { computed, ref } from 'vue'
import { defineStore } from 'pinia'

import {
  fetchNotifications,
  markAllNotificationsRead,
  markNotificationRead,
} from '@/services/notificationService'
import type { AppNotification } from '@/types/notification'

/** Notifikasi in-app; dimuat sekali lalu diperbarui saat pengguna menandai dibaca. */
export const useNotificationStore = defineStore('notifications', () => {
  const items = ref<AppNotification[]>([])
  const unreadCount = ref(0)
  const isLoading = ref(false)
  const hasLoaded = ref(false)

  const hasUnread = computed(() => unreadCount.value > 0)

  async function load(force = false) {
    if (isLoading.value) return
    if (hasLoaded.value && !force) return

    isLoading.value = true
    const result = await fetchNotifications()
    isLoading.value = false

    if (!result.ok) return

    items.value = result.data.items
    unreadCount.value = result.data.unreadCount
    hasLoaded.value = true
  }

  function reset() {
    items.value = []
    unreadCount.value = 0
    hasLoaded.value = false
  }

  async function markRead(id: string) {
    const target = items.value.find((item) => item.id === id)
    if (!target || !target.unread) return

    target.unread = false
    unreadCount.value = Math.max(unreadCount.value - 1, 0)

    const result = await markNotificationRead(id)
    if (!result.ok) void load(true)
  }

  async function markAllRead() {
    if (!unreadCount.value) return

    items.value = items.value.map((item) => ({ ...item, unread: false }))
    unreadCount.value = 0

    const result = await markAllNotificationsRead()
    if (!result.ok) void load(true)
  }

  return { items, unreadCount, isLoading, hasLoaded, hasUnread, load, reset, markRead, markAllRead }
})
