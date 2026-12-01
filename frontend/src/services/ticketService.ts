import { apiClient, getStoredAccessToken } from '@/services/apiClient'
import type { BackendEvent, BackendVoucherCampaign } from '@/services/eventService'
import { ok, type ServiceResult } from '@/services/shared'
import type { EntityId, TicketCategory, TicketSeed } from '@/types/jamaah'

interface BackendEventRegistration {
  id: string
  event_id: string
  user_id: string
  status: 'registered' | 'checked_in' | 'canceled'
  event?: BackendEvent
  user?: { name: string; email?: string }
}

interface BackendVoucherClaim {
  id: string
  campaign_id: string
  user_id: string
  status: 'claimed' | 'redeemed' | 'expired'
  campaign?: BackendVoucherCampaign
  user?: { name: string; email?: string }
}

export interface DynamicQRData {
  token: string
  window: number
  expires_in_sec: number
  refresh_interval: number
}

function formatWibTime(iso?: string): string {
  if (!iso) return '00:00 WIB'
  const date = new Date(iso)
  if (Number.isNaN(date.getTime())) return '00:00 WIB'
  const hh = String(date.getHours()).padStart(2, '0')
  const mm = String(date.getMinutes()).padStart(2, '0')
  return `${hh}:${mm} WIB`
}

function shortBookingCode(prefix: string, id: string): string {
  return `${prefix}-${id.replace(/-/g, '').slice(-6).toUpperCase()}`
}

function mapRegistrationToTicket(r: BackendEventRegistration): TicketSeed {
  const mosqueName = r.event?.mosque?.name ?? 'Masjid'
  const address = r.event?.mosque?.address ?? 'Lokasi Masjid'
  const dateISO = (r.event?.starts_at ?? new Date().toISOString()).slice(0, 10)

  return {
    id: r.id,
    title: r.event?.title ?? 'Kajian Masjid',
    subtitle: 'Kajian',
    mosque: mosqueName,
    dateISO,
    time: formatWibTime(r.event?.starts_at),
    bookingCode: shortBookingCode('KJ', r.id),
    category: 'Kajian',
    eventId: r.event_id,
    location: address,
    description: r.event?.speaker
      ? `Kajian bersama ${r.event.speaker} di ${mosqueName}.`
      : `Kegiatan kajian di ${mosqueName}.`,
    cancelled: r.status === 'canceled',
    attendee: r.user ? { name: r.user.name, email: r.user.email } : undefined,
  }
}

function mapVoucherClaimToTicket(v: BackendVoucherClaim): TicketSeed {
  const mosqueName = v.campaign?.mosque?.name ?? 'Masjid'
  const address = v.campaign?.mosque?.address ?? 'Lokasi Masjid'
  const dateISO = (v.campaign?.claim_opens_at ?? new Date().toISOString()).slice(0, 10)

  return {
    id: v.id,
    title: v.campaign?.title ?? 'Jumat Berkah',
    subtitle: 'Sedekah Makanan Jamaah',
    mosque: mosqueName,
    dateISO,
    time: formatWibTime(v.campaign?.claim_opens_at),
    bookingCode: shortBookingCode('JB', v.id),
    category: 'Jumat Berkah',
    eventId: v.campaign_id,
    location: address,
    description: v.campaign?.sponsor_name
      ? `Kupon Jumat Berkah didukung oleh ${v.campaign.sponsor_name}.`
      : `Kupon Jumat Berkah di ${mosqueName}.`,
    cancelled: v.status === 'expired',
    attendee: v.user ? { name: v.user.name, email: v.user.email } : undefined,
  }
}

export async function fetchTicketSeeds(): Promise<ServiceResult<TicketSeed[]>> {
  if (!getStoredAccessToken()) {
    return ok([])
  }

  const [ticketsRes, vouchersRes] = await Promise.all([
    apiClient.get<BackendEventRegistration[]>('/me/tickets'),
    apiClient.get<BackendVoucherClaim[]>('/me/vouchers'),
  ])

  if (!ticketsRes.ok && !vouchersRes.ok) {
    return ticketsRes
  }

  const eventTickets =
    ticketsRes.ok && Array.isArray(ticketsRes.data)
      ? ticketsRes.data.map(mapRegistrationToTicket)
      : []
  const voucherTickets =
    vouchersRes.ok && Array.isArray(vouchersRes.data)
      ? vouchersRes.data.map(mapVoucherClaimToTicket)
      : []

  return ok([...eventTickets, ...voucherTickets])
}

export async function fetchTicketDynamicQR(
  category: TicketCategory,
  ticketId: EntityId,
): Promise<ServiceResult<DynamicQRData>> {
  const endpoint =
    category === 'Kajian' ? `/registrations/${ticketId}/qr` : `/vouchers/claims/${ticketId}/qr`
  return apiClient.get<DynamicQRData>(endpoint)
}
