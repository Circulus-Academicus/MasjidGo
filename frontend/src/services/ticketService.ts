import { apiClient } from '@/services/apiClient'
import type {
  ApiDynamicQr,
  ApiEventRegistration,
  ApiVoucherClaim,
} from '@/services/apiTypes'
import {
  mapEventRegistrationToTicketSeed,
  mapVoucherClaimToTicketSeed,
} from '@/services/mappers'
import { fail, ok, type ServiceResult } from '@/services/shared'
import type { Ticket, TicketSeed } from '@/types/jamaah'

/** Tiket = pendaftaran kegiatan + klaim kupon voucher milik pengguna. */
export async function fetchTicketSeeds(): Promise<ServiceResult<TicketSeed[]>> {
  const [registrations, claims] = await Promise.all([
    apiClient.get<ApiEventRegistration[] | null>('/me/tickets'),
    apiClient.get<ApiVoucherClaim[] | null>('/me/vouchers'),
  ])

  if (!registrations.ok && !claims.ok) return fail(registrations.message)

  const seeds: TicketSeed[] = []

  if (registrations.ok) {
    for (const registration of registrations.data ?? []) {
      const seed = mapEventRegistrationToTicketSeed(registration)
      if (seed) seeds.push(seed)
    }
  }

  if (claims.ok) {
    for (const claim of claims.data ?? []) {
      const seed = mapVoucherClaimToTicketSeed(claim)
      if (seed) seeds.push(seed)
    }
  }

  seeds.sort((a, b) => b.dateISO.localeCompare(a.dateISO))

  return ok(seeds)
}

/** Membuat pendaftaran kegiatan. */
export async function createEventRegistration(
  eventId: string,
): Promise<ServiceResult<ApiEventRegistration>> {
  return apiClient.post<ApiEventRegistration>(`/events/${eventId}/registrations`, undefined)
}

/** Membatalkan pendaftaran kegiatan. */
export async function cancelEventRegistration(eventId: string): Promise<ServiceResult<null>> {
  const result = await apiClient.delete<unknown>(`/events/${eventId}/registrations`)
  return result.ok ? ok(null) : result
}

export type VoucherClaimResult = {
  claimId: string
  status: string
  message: string
}

/** Mengklaim voucher Jumat Berkah. */
export async function claimVoucher(
  campaignId: string,
): Promise<ServiceResult<VoucherClaimResult>> {
  const result = await apiClient.post<{
    claim_id: string
    status: string
    message: string
  }>(`/vouchers/campaigns/${campaignId}/claims`)

  if (!result.ok) return result

  return ok({
    claimId: result.data.claim_id,
    status: result.data.status,
    message: result.data.message,
  })
}

/** Token QR dinamis; backend memutarnya tiap 30 detik. */
export async function fetchTicketQr(ticket: Ticket): Promise<ServiceResult<ApiDynamicQr>> {
  const isVoucher = ticket.source === 'voucher' || ticket.category === 'Jumat Berkah'

  const path = isVoucher
    ? `/vouchers/claims/${ticket.id}/qr`
    : `/registrations/${ticket.id}/qr`

  return apiClient.get<ApiDynamicQr>(path)
}
