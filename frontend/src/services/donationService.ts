import { api } from './api'
import type {
  Donation,
  DonationCampaign,
  CreateDonationResponse,
  DonationChannel,
} from '@/types'

export interface CreateDonationPayload {
  campaign_id: string
  amount: number
  channel: DonationChannel
  captcha_token?: string
  donor_name?: string
  notes?: string
}

export interface CreateDonationCampaignPayload {
  title: string
  target_amount: number
}

export const donationService = {
  createDonation(
    payload: CreateDonationPayload,
    idempotencyKey?: string
  ): Promise<CreateDonationResponse> {
    const key = idempotencyKey || `don_${Date.now()}_${Math.random().toString(36).substring(2, 9)}`
    return api.post<CreateDonationResponse>('/donations', payload, {
      headers: {
        'Idempotency-Key': key,
      },
    })
  },

  getDonation(id: string): Promise<Donation> {
    return api.get<Donation>(`/donations/${id}`)
  },

  getDonationByIdempotencyKey(key: string): Promise<Donation> {
    return api.get<Donation>(`/donations/by-key/${key}`)
  },

  getMyDonations(): Promise<Donation[]> {
    return api.get<Donation[]>('/me/donations')
  },

  // Campaigns
  listMosqueCampaigns(mosqueId: string): Promise<DonationCampaign[]> {
    return api.get<DonationCampaign[]>(`/mosques/${mosqueId}/donation-campaigns`)
  },

  createCampaign(
    mosqueId: string,
    payload: CreateDonationCampaignPayload
  ): Promise<DonationCampaign> {
    return api.post<DonationCampaign>(`/mosques/${mosqueId}/donation-campaigns`, payload)
  },
}
