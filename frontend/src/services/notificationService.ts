import { api } from './api'
import type { NotificationItem } from '@/types'

export interface NotificationResponse {
  notifications: NotificationItem[]
  unread_count: number
}

export const notificationService = {
  getNotifications(): Promise<NotificationResponse> {
    return api.get<NotificationResponse>('/me/notifications')
  },

  markAsRead(id: string): Promise<{ message?: string }> {
    return api.patch<{ message?: string }>(`/me/notifications/${id}/read`)
  },

  markAllAsRead(): Promise<{ message?: string }> {
    return api.post<{ message?: string }>('/me/notifications/read-all')
  },
}
