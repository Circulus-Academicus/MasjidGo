import { defineStore } from 'pinia'
import { ref } from 'vue'
import type { NotificationItem } from '@/types'
import { notificationService } from '@/services/notificationService'

export const useNotificationStore = defineStore('notifications', () => {
  const notifications = ref<NotificationItem[]>([])
  const unreadCount = ref<number>(0)
  const loading = ref(false)

  async function fetchNotifications() {
    try {
      loading.value = true
      const res = await notificationService.getNotifications()
      notifications.value = Array.isArray(res?.notifications) ? res.notifications : []
      unreadCount.value = res.unread_count || 0
    } catch {
      // Fallback empty
      notifications.value = []
      unreadCount.value = 0
    } finally {
      loading.value = false
    }
  }

  async function markAsRead(id: string) {
    try {
      await notificationService.markAsRead(id)
      const item = notifications.value.find((n) => n.id === id)
      if (item && !item.read_at) {
        item.read_at = new Date().toISOString()
        unreadCount.value = Math.max(0, unreadCount.value - 1)
      }
    } catch (e) {
      console.error(e)
    }
  }

  async function markAllAsRead() {
    try {
      await notificationService.markAllAsRead()
      const now = new Date().toISOString()
      notifications.value.forEach((n) => {
        n.read_at = now
      })
      unreadCount.value = 0
    } catch (e) {
      console.error(e)
    }
  }

  return {
    notifications,
    unreadCount,
    loading,
    fetchNotifications,
    markAsRead,
    markAllAsRead,
  }
})
