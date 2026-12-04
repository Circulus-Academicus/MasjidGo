import { apiClient } from '@/services/apiClient'
import type {
  ApiCreateDonationResponse,
  ApiDonation,
  ApiDonationCampaign,
} from '@/services/apiTypes'
import { mapDonationCampaign } from '@/services/mappers'
import { fail, ok, type ServiceResult } from '@/services/shared'
import type { Donation, EntityId } from '@/types/jamaah'

/** Program donasi publik dari GET /donation-campaigns. */
export async function fetchDonations(): Promise<ServiceResult<Donation[]>> {
  const result = await apiClient.get<ApiDonationCampaign[] | null>(
    '/donation-campaigns?limit=100',
  )

  if (!result.ok) return result

  return ok((result.data ?? []).map(mapDonationCampaign))
}

/** Donasi milik pengguna dari GET /me/donations. */
export async function fetchUserDonations(): Promise<ServiceResult<ApiDonation[]>> {
  const result = await apiClient.get<ApiDonation[] | null>('/me/donations')

  if (!result.ok) return result

  return ok(result.data ?? [])
}

/** Alias untuk kompatibilitas dengan pemanggil dari versi main. */
export async function fetchMyDonations(): Promise<ServiceResult<ApiDonation[]>> {
  return fetchUserDonations()
}

function makeIdempotencyKey(): string {
  if (typeof crypto !== 'undefined' && typeof crypto.randomUUID === 'function') {
    return crypto.randomUUID()
  }

  return `${Date.now()}-${Math.random().toString(36).slice(2, 12)}`
}

export type DonationCheckout = {
  donationId: string
  amount: number
  status: string
  qrString?: string
  gatewayRef: string
}

/**
 * Membuat donasi QRIS.
 * Header Idempotency-Key wajib menurut backend.
 * Token CAPTCHA dikirim melalui header dan body.
 */
export async function createDonation(input: {
  campaignId: string
  amount: number
  captchaToken?: string
}): Promise<ServiceResult<DonationCheckout>> {
  if (input.amount < 1000) {
    return fail('Nominal donasi minimal Rp1.000.')
  }

  const idempotencyKey = makeIdempotencyKey()

  const result = await apiClient.post<ApiCreateDonationResponse>(
    '/donations',
    {
      campaign_id: input.campaignId,
      amount: input.amount,
      channel: 'qris',
      captcha_token: input.captchaToken || undefined,
    },
    {
      idempotencyKey,
      captchaToken: input.captchaToken,
      skipRefresh: true,
    },
  )

  if (!result.ok) return result

  return ok({
    donationId: result.data.donation_id,
    amount: result.data.amount,
    status: result.data.status,
    qrString: result.data.qr_string ?? undefined,
    gatewayRef: result.data.gateway_ref,
  })
}

/** Membuat permintaan donasi untuk alur pembayaran QRIS terbaru. */
export async function createDonationRequest(input: {
  campaignId: EntityId
  amount: number
}): Promise<ServiceResult<ApiCreateDonationResponse>> {
  if (input.amount < 1000) {
    return fail('Nominal donasi minimal Rp1.000.')
  }

  const idempotencyKey = makeIdempotencyKey()

  return apiClient.post<ApiCreateDonationResponse>(
    '/donations',
    {
      campaign_id: String(input.campaignId),
      amount: input.amount,
      channel: 'qris',
    },
    { idempotencyKey },
  )
}

/** Memeriksa status pembayaran donasi. */
export async function fetchDonationStatus(
  donationId: string,
): Promise<ServiceResult<ApiDonation>> {
  return apiClient.get<ApiDonation>(
    `/donations/${encodeURIComponent(donationId)}`,
  )
}

/** Mensimulasikan pembayaran QRIS pada mode test/development. */
export async function simulateDonation(
  donationId: string,
): Promise<ServiceResult<ApiDonation>> {
  return apiClient.post<ApiDonation>(
    `/donations/${encodeURIComponent(donationId)}/simulate`,
  )
}
