import { authMosqueImage } from '@/mocks/mosques'
import { apiClient } from '@/services/apiClient'
import type { BackendMosque } from '@/services/mosqueService'
import { ok, type ServiceResult } from '@/services/shared'
import type { Donation, EntityId } from '@/types/jamaah'

export interface BackendDonationCampaign {
  id: string
  mosque_id: string
  title: string
  target_amount: number
  collected_amount: number
  status: 'active' | 'completed' | 'closed'
  mosque?: BackendMosque
}

export interface CreateDonationResponse {
  donation_id: string
  amount: number
  channel: 'qris' | 'ewallet'
  status: 'pending' | 'paid' | 'failed' | 'expired'
  qr_string?: string
  gateway_ref: string
}

export interface BackendDonation {
  id: string
  campaign_id: string
  amount: number
  channel: string
  status: 'pending' | 'paid' | 'failed' | 'expired'
  created_at: string
  paid_at?: string
  campaign?: BackendDonationCampaign
}

function mapCampaignToDonation(c: BackendDonationCampaign): Donation {
  return {
    id: c.id,
    mosqueId: c.mosque_id,
    title: c.title,
    organizer: c.mosque?.name ?? 'Masjid',
    description: `Program donasi resmi ${c.mosque?.name ?? 'masjid'}.`,
    image: authMosqueImage,
    collected: c.collected_amount,
    target: c.target_amount,
    donors: 0,
    daysLeft: 30,
  }
}

export async function fetchDonations(): Promise<ServiceResult<Donation[]>> {
  const res = await apiClient.get<BackendDonationCampaign[]>('/donation-campaigns')
  if (!res.ok) return res

  const list = Array.isArray(res.data) ? res.data : []
  return ok(list.map(mapCampaignToDonation))
}

export async function createDonationRequest(input: {
  campaignId: EntityId
  amount: number
}): Promise<ServiceResult<CreateDonationResponse>> {
  const idempotencyKey =
    typeof crypto !== 'undefined' && typeof crypto.randomUUID === 'function'
      ? crypto.randomUUID()
      : `don-${Date.now()}-${Math.random().toString(36).slice(2, 10)}`

  return apiClient.post<CreateDonationResponse>(
    '/donations',
    {
      campaign_id: String(input.campaignId),
      amount: input.amount,
      channel: 'qris',
    },
    { idempotencyKey },
  )
}

export async function fetchDonationStatus(
  donationId: string,
): Promise<ServiceResult<BackendDonation>> {
  return apiClient.get<BackendDonation>(`/donations/${donationId}`)
}

export async function fetchMyDonations(): Promise<ServiceResult<BackendDonation[]>> {
  return apiClient.get<BackendDonation[]>('/me/donations')
}
