import { api } from './api'
import type { VoucherCampaign, VoucherClaim, DynamicQRResponse, ClaimResponse } from '@/types'

export interface CreateVoucherCampaignPayload {
  title: string
  event_id?: string | null
  quota?: number
  quota_total?: number
  sponsor_name?: string
  claim_opens_at?: string
  claim_open_at?: string
}

export const voucherService = {
  listCampaigns(mosqueId: string): Promise<VoucherCampaign[]> {
    return api.get<VoucherCampaign[]>(`/mosques/${mosqueId}/voucher-campaigns`)
  },

  createCampaign(
    mosqueId: string,
    payload: CreateVoucherCampaignPayload
  ): Promise<VoucherCampaign> {
    return api.post<VoucherCampaign>(
      `/mosques/${mosqueId}/voucher-campaigns`,
      payload
    )
  },

  claimVoucher(campaignId: string): Promise<ClaimResponse> {
    return api.post<ClaimResponse>('/vouchers/claim', { campaign_id: campaignId })
  },

  getMyVouchers(): Promise<VoucherClaim[]> {
    return api.get<VoucherClaim[]>('/me/vouchers')
  },

  getVoucherQR(claimId: string): Promise<DynamicQRResponse> {
    return api.get<DynamicQRResponse>(`/vouchers/claims/${claimId}/qr`)
  },
}
