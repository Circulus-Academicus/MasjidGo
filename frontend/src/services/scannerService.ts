import { api } from './api'

export interface CheckinResult {
  registration_id: string
  event_id: string
  user_name: string
  status: string
  message: string
}

export interface RedeemResult {
  claim_id: string
  campaign_id: string
  user_name: string
  status: string
  message: string
}

export const scannerService = {
  checkin(token: string): Promise<CheckinResult> {
    return api.post<CheckinResult>('/scan/checkin', { token })
  },

  redeem(token: string): Promise<RedeemResult> {
    return api.post<RedeemResult>('/scan/redeem', { token })
  },
}
