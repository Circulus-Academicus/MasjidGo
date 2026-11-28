import { api } from './api'
import type { MosqueVerification, EventItem, WebhookEvent } from '@/types'

export const adminService = {
  listKycQueue(status?: string): Promise<MosqueVerification[]> {
    return api.get<MosqueVerification[]>('/admin/kyc-queue', {
      params: { status },
    })
  },

  approveMosque(mosqueId: string): Promise<{ message: string }> {
    return api.post<{ message: string }>(`/admin/mosques/${mosqueId}/verify`)
  },

  rejectVerification(
    verificationId: string,
    reviewNote?: string
  ): Promise<{ message: string }> {
    return api.post<{ message: string }>(`/admin/verifications/${verificationId}/reject`, {
      review_note: reviewNote,
    })
  },

  // Event Moderation
  listEventsForModeration(): Promise<EventItem[]> {
    return api.get<EventItem[]>('/admin/moderation/events')
  },

  flagEvent(id: string): Promise<{ message: string }> {
    return api.post<{ message: string }>(`/admin/moderation/events/${id}/flag`)
  },

  removeEvent(id: string): Promise<{ message: string }> {
    return api.post<{ message: string }>(`/admin/moderation/events/${id}/remove`)
  },

  restoreEvent(id: string): Promise<{ message: string }> {
    return api.post<{ message: string }>(`/admin/moderation/events/${id}/restore`)
  },

  // Mosque status
  suspendMosque(mosqueId: string): Promise<{ message: string }> {
    return api.post<{ message: string }>(`/admin/mosques/${mosqueId}/suspend`)
  },

  // Webhooks
  listWebhooks(params?: { provider?: string; status?: string }): Promise<WebhookEvent[]> {
    return api.get<WebhookEvent[]>('/admin/webhooks', {
      params: params as Record<string, string | number | boolean | undefined>,
    })
  },

  replayWebhook(id: string): Promise<{ message: string }> {
    return api.post<{ message: string }>(`/admin/webhooks/${id}/replay`)
  },
}
