import { apiClient } from '@/services/apiClient'
import type { ApiEvent, ApiMosque, ApiVoucherCampaign } from '@/services/apiTypes'
import {
  mapApiEventToKajianSeed,
  mapApiVoucherCampaignToJumatSeed,
} from '@/services/mappers'
import { ok, type ServiceResult } from '@/services/shared'
import type { JumatBerkahSeed, KajianSeed } from '@/types/jamaah'

export type EventSeeds = {
  kajian: KajianSeed[]
  jumatBerkah: JumatBerkahSeed[]
}

async function fetchCampaignsForMosque(mosqueId: string): Promise<ApiVoucherCampaign[]> {
  const result = await apiClient.get<ApiVoucherCampaign[] | null>(
    `/mosques/${mosqueId}/voucher-campaigns`,
  )

  return result.ok ? (result.data ?? []) : []
}

/**
 * Menggabungkan kajian (`/events`) dan Jumat Berkah (`/mosques/:id/voucher-campaigns`).
 * Backend belum menyediakan daftar kampanye voucher global, jadi kampanye diambil
 * per masjid. Kegiatan yang sudah punya kampanye voucher tampil sebagai Jumat Berkah.
 */
export async function fetchEventSeeds(): Promise<ServiceResult<EventSeeds>> {
  const eventsResult = await apiClient.get<ApiEvent[] | null>(
    '/events?status=published&limit=50',
  )

  if (!eventsResult.ok) return eventsResult

  const events = eventsResult.data ?? []
  const mosquesResult = await apiClient.get<ApiMosque[] | null>('/mosques?limit=50')
  const mosques = mosquesResult.ok ? (mosquesResult.data ?? []) : []

  const campaignsById = new Map<string, ApiVoucherCampaign>()
  const eventsById = new Map(events.map((event) => [event.id, event] as const))

  for (const event of events) {
    if (event.voucher_campaign) {
      campaignsById.set(event.voucher_campaign.id, {
        ...event.voucher_campaign,
        event,
        mosque: event.voucher_campaign.mosque ?? event.mosque,
      })
    }
  }

  const campaignLists = await Promise.allSettled(
    mosques.map((mosque) => fetchCampaignsForMosque(mosque.id)),
  )

  for (const settled of campaignLists) {
    if (settled.status !== 'fulfilled') continue

    for (const campaign of settled.value) {
      const existing = campaignsById.get(campaign.id)
      const event =
        campaign.event ??
        existing?.event ??
        (campaign.event_id ? eventsById.get(campaign.event_id) : undefined) ??
        null

      campaignsById.set(campaign.id, {
        ...existing,
        ...campaign,
        event,
        mosque:
          campaign.mosque ??
          existing?.mosque ??
          (event?.mosque as ApiMosque | undefined) ??
          mosques.find((mosque) => mosque.id === campaign.mosque_id) ??
          null,
      })
    }
  }

  const voucherEventIds = new Set<string>()
  for (const campaign of campaignsById.values()) {
    if (campaign.event_id) voucherEventIds.add(campaign.event_id)
    if (campaign.event?.id) voucherEventIds.add(campaign.event.id)
  }

  const kajian = events
    .filter((event) => !event.voucher_campaign && !voucherEventIds.has(event.id))
    .map(mapApiEventToKajianSeed)

  const jumatBerkah = [...campaignsById.values()].map(mapApiVoucherCampaignToJumatSeed)

  return ok({ kajian, jumatBerkah })
}
