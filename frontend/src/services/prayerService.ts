import { api } from './api'
import type { PrayerTimes, QiblaResponse, DzikirItem, HyperlocalFeed } from '@/types'

export interface DzikirResponse {
  slot: string
  items: DzikirItem[]
}

export const prayerService = {
  getPrayerTimes(lat: number, lng: number, date?: string): Promise<PrayerTimes> {
    return api.get<PrayerTimes>('/prayer-times', {
      params: { lat, lng, date },
    })
  },

  getQiblaDirection(lat: number, lng: number): Promise<QiblaResponse> {
    return api.get<QiblaResponse>('/qibla', {
      params: { lat, lng },
    })
  },

  getDzikir(slot: 'pagi' | 'petang' = 'pagi'): Promise<DzikirResponse> {
    return api.get<DzikirResponse>('/dzikir', {
      params: { slot },
    })
  },

  getFeed(lat: number, lng: number, radiusKm: number): Promise<HyperlocalFeed> {
    return api.get<HyperlocalFeed>('/feed', {
      params: { lat, lng, radius_km: radiusKm },
    })
  },
}
