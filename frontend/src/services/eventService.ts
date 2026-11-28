import { api } from './api'
import type {
  EventItem,
  EventRegistration,
  DynamicQRResponse,
  EventStatus,
  ModerationStatus,
  VoucherCampaign,
} from '@/types'

export interface EventFilterParams {
  mosque_id?: string
  status?: EventStatus
  moderation_status?: ModerationStatus
  limit?: number
  cursor?: string
}

export interface CreateEventPayload {
  title: string
  speaker: string
  starts_at: string
  quota: number
  status?: EventStatus
}

export interface UpdateEventPayload {
  title?: string
  speaker?: string
  starts_at?: string
  quota?: number
  status?: EventStatus
}

export interface CreateVoucherCampaignPayload {
  sponsor_name?: string
  quota_total: number
  claim_opens_at?: string
}

export const eventService = {
  listEvents(params?: EventFilterParams): Promise<EventItem[]> {
    return api.get<EventItem[]>('/events', {
      params: params as Record<string, string | number | boolean | undefined>,
    })
  },

  getEvent(id: string): Promise<EventItem> {
    return api.get<EventItem>(`/events/${id}`)
  },

  // Jamaah actions
  registerEvent(eventId: string): Promise<EventRegistration> {
    return api.post<EventRegistration>(`/events/${eventId}/registrations`)
  },

  cancelRegistration(eventId: string): Promise<{ message?: string }> {
    return api.delete<{ message?: string }>(`/events/${eventId}/registrations`)
  },

  getMyTickets(): Promise<EventRegistration[]> {
    return api.get<EventRegistration[]>('/me/tickets')
  },

  getTicketQR(registrationId: string): Promise<DynamicQRResponse> {
    return api.get<DynamicQRResponse>(`/registrations/${registrationId}/qr`)
  },

  // Takmir actions
  createEvent(mosqueId: string, payload: CreateEventPayload): Promise<EventItem> {
    return api.post<EventItem>(`/mosques/${mosqueId}/events`, payload)
  },

  updateEvent(mosqueId: string, eventId: string, payload: UpdateEventPayload): Promise<EventItem> {
    return api.patch<EventItem>(`/mosques/${mosqueId}/events/${eventId}`, payload)
  },

  createVoucherCampaign(
    mosqueId: string,
    eventId: string,
    payload: CreateVoucherCampaignPayload
  ): Promise<VoucherCampaign> {
    return api.post<VoucherCampaign>(
      `/mosques/${mosqueId}/events/${eventId}/voucher-campaign`,
      payload
    )
  },
}
