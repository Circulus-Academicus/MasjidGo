import { apiClient } from '@/services/apiClient'
import type { ApiNotificationList } from '@/services/apiTypes'
import { mapNotification } from '@/services/mappers'
import { ok, type ServiceResult } from '@/services/shared'
import type { AppNotification } from '@/types/notification'

export type NotificationFeed = {
  items: AppNotification[]
  unreadCount: number
}

/** Notifikasi in-app milik pengguna dari `GET /me/notifications`. */
export async function fetchNotifications(limit = 20): Promise<ServiceResult<NotificationFeed>> {
  const result = await apiClient.get<ApiNotificationList>(`/me/notifications?limit=${limit}`)

  if (!result.ok) return result

  const items = (result.data.notifications ?? []).map(mapNotification)

  return ok({
    items,
    unreadCount: result.data.unread_count ?? items.filter((item) => item.unread).length,
  })
}

export async function markNotificationRead(id: string): Promise<ServiceResult<null>> {
  const result = await apiClient.patch<unknown>(`/me/notifications/${id}/read`, {})
  return result.ok ? ok(null) : result
}

export async function markAllNotificationsRead(): Promise<ServiceResult<null>> {
  const result = await apiClient.post<unknown>('/me/notifications/read-all', {})
  return result.ok ? ok(null) : result
}
