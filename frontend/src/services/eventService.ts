import { authMosqueImage } from '@/mocks/mosques'
import { apiClient } from '@/services/apiClient'
import type { BackendMosque } from '@/services/mosqueService'
import { ok, type ServiceResult } from '@/services/shared'
import type { EntityId, JumatBerkahSeed, KajianSeed } from '@/types/jamaah'

export interface BackendVoucherCampaign {
  id: string
  mosque_id: string
  event_id?: string
  title: string
  sponsor_name?: string
  quota_total: number
  quota_claimed: number
  claim_opens_at: string
  status: 'scheduled' | 'open' | 'closed'
  mosque?: BackendMosque
}

export interface BackendEvent {
  id: string
  mosque_id: string
  title: string
  speaker: string
  starts_at: string
  quota: number
  status: 'draft' | 'published' | 'closed'
  moderation_status: string
  registered_count?: number
  mosque?: BackendMosque
  voucher_campaign?: BackendVoucherCampaign
}

function extractCity(address?: string): string {
  if (!address) return 'Indonesia'
  const parts = address
    .split(',')
    .map((p) => p.trim())
    .filter(Boolean)
  return parts.length > 1 ? (parts[parts.length - 1] ?? 'Indonesia') : 'Indonesia'
}

function formatWibTime(iso: string): string {
  const date = new Date(iso)
  if (Number.isNaN(date.getTime())) return '00:00 WIB'
  const hh = String(date.getHours()).padStart(2, '0')
  const mm = String(date.getMinutes()).padStart(2, '0')
  return `${hh}:${mm} WIB`
}

function toDateISO(iso: string): string {
  return iso.slice(0, 10)
}

export function mapBackendEvent(e: BackendEvent): KajianSeed {
  const mosqueName = e.mosque?.name ?? 'Masjid'
  const address = e.mosque?.address ?? 'Lokasi Masjid'

  return {
    id: e.id,
    title: e.title,
    summary: `Kajian bersama ${e.speaker} di ${mosqueName}.`,
    description: `Kajian bersama ${e.speaker} bertempat di ${mosqueName} (${address}).`,
    speaker: e.speaker,
    speakerRole: 'Pemateri',
    mosqueId: e.mosque_id,
    mosque: mosqueName,
    category: 'Kajian',
    dateISO: toDateISO(e.starts_at),
    time: formatWibTime(e.starts_at),
    location: address,
    city: extractCity(address),
    image: authMosqueImage,
    registered: e.registered_count ?? 0,
    quota: e.quota,
    isOnline: false,
    verified: e.mosque?.status === 'verified',
  }
}

export function mapBackendVoucherCampaign(
  v: BackendVoucherCampaign,
  fallbackMosque?: BackendMosque,
): JumatBerkahSeed {
  const mosque = v.mosque ?? fallbackMosque
  const mosqueName = mosque?.name ?? 'Masjid'
  const address = mosque?.address ?? 'Lokasi Masjid'

  return {
    id: v.id,
    title: v.title,
    summary: v.sponsor_name ? `Didukung oleh ${v.sponsor_name}` : 'Program berbagi Jumat Berkah',
    description: `Kupon Jumat Berkah di ${mosqueName}${v.sponsor_name ? ` bersama ${v.sponsor_name}` : ''}.`,
    mosqueId: v.mosque_id,
    mosque: mosqueName,
    menu: v.sponsor_name ? `Paket Jumat Berkah (${v.sponsor_name})` : 'Paket makanan Jumat Berkah',
    dateISO: toDateISO(v.claim_opens_at),
    time: formatWibTime(v.claim_opens_at),
    location: address,
    city: extractCity(address),
    image: authMosqueImage,
    claimed: v.quota_claimed,
    quota: v.quota_total,
    verified: mosque?.status === 'verified',
  }
}

export async function fetchEventSeeds(): Promise<
  ServiceResult<{ kajian: KajianSeed[]; jumatBerkah: JumatBerkahSeed[] }>
> {
  const [eventsRes, mosquesRes] = await Promise.all([
    apiClient.get<BackendEvent[]>('/events?status=published'),
    apiClient.get<BackendMosque[]>('/mosques?status=verified'),
  ])

  if (!eventsRes.ok) return eventsRes

  const events = Array.isArray(eventsRes.data) ? eventsRes.data : []
  const kajian = events.map(mapBackendEvent)

  const voucherMap = new Map<string, JumatBerkahSeed>()
  for (const e of events) {
    if (e.voucher_campaign) {
      voucherMap.set(e.voucher_campaign.id, mapBackendVoucherCampaign(e.voucher_campaign, e.mosque))
    }
  }

  // Ambil juga kampanye voucher per masjid terverifikasi (maks 10 masjid pertama agar ringan).
  if (mosquesRes.ok && Array.isArray(mosquesRes.data)) {
    const voucherResults = await Promise.all(
      mosquesRes.data.slice(0, 10).map(async (m) => ({
        mosque: m,
        res: await apiClient.get<BackendVoucherCampaign[]>(`/mosques/${m.id}/voucher-campaigns`),
      })),
    )

    for (const { mosque, res } of voucherResults) {
      if (res.ok && Array.isArray(res.data)) {
        for (const v of res.data) {
          if (!voucherMap.has(v.id)) {
            voucherMap.set(v.id, mapBackendVoucherCampaign(v, mosque))
          }
        }
      }
    }
  }

  return ok({ kajian, jumatBerkah: Array.from(voucherMap.values()) })
}

export async function rsvpEventRequest(eventId: EntityId): Promise<ServiceResult<{ id: string }>> {
  return apiClient.post<{ id: string }>(`/events/${eventId}/rsvp`)
}

export async function claimVoucherRequest(
  campaignId: EntityId,
): Promise<ServiceResult<{ claim_id: string; status: string; message: string }>> {
  return apiClient.post<{ claim_id: string; status: string; message: string }>(
    `/voucher-campaigns/${campaignId}/claim`,
  )
}
