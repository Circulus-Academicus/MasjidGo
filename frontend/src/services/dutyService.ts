import { api } from './api'
import type { DutyRoster, DutySwap, DutyType, PrayerType, SwapStatus } from '@/types'

export interface DutyRosterPayloadItem {
  user_id: string
  duty: DutyType
  prayer: PrayerType
  duty_date: string
}

export const dutyService = {
  listDutyRosters(
    mosqueId: string,
    params?: { start_date?: string; end_date?: string }
  ): Promise<DutyRoster[]> {
    return api.get<DutyRoster[]>(`/mosques/${mosqueId}/duty-rosters`, {
      params: params as Record<string, string | number | boolean | undefined>,
    })
  },

  setDutyRosters(mosqueId: string, rosters: DutyRosterPayloadItem[]): Promise<DutyRoster[]> {
    return api.put<DutyRoster[]>(`/mosques/${mosqueId}/duty-rosters`, { rosters })
  },

  requestSwap(rosterId: string, toUserId: string): Promise<DutySwap> {
    return api.post<DutySwap>(`/duty-rosters/${rosterId}/swaps`, {
      to_user_id: toUserId,
    })
  },

  processSwapDecision(swapId: string, status: SwapStatus): Promise<DutySwap> {
    return api.patch<DutySwap>(`/duty-swaps/${swapId}`, { status })
  },
}
