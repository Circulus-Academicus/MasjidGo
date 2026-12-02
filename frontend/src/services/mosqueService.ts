import { authMosqueImage } from '@/mocks/mosques'
import { apiClient } from '@/services/apiClient'
import { ok, type ServiceResult } from '@/services/shared'
import type { EntityId, Mosque } from '@/types/jamaah'

export interface BackendMosque {
  id: string
  name: string
  slug: string
  address: string
  lat: number
  lng: number
  status: 'pending' | 'verified' | 'suspended'
  qris_ref?: string
  created_at: string
  distance_meters?: number
}

function extractCity(address: string): string {
  const parts = address
    .split(',')
    .map((p) => p.trim())
    .filter(Boolean)
  return parts.length > 1 ? (parts[parts.length - 1] ?? 'Indonesia') : 'Indonesia'
}

export function mapBackendMosque(m: BackendMosque): Mosque {
  const distanceKm =
    typeof m.distance_meters === 'number'
      ? Number((m.distance_meters / 1000).toFixed(1))
      : 0

  return {
    id: m.id,
    name: m.name,
    address: m.address,
    city: extractCity(m.address),
    distance: distanceKm,
    facility: m.status === 'verified' ? 'Masjid Terverifikasi' : 'Masjid',
    facilities: ['Tempat Wudhu', 'Area Shalat', 'Kajian Rutin'],
    image: authMosqueImage,
    description: m.address,
    fullDescription: `${m.name} beralamat di ${m.address}.`,
    verified: m.status === 'verified',
    lat: m.lat,
    lng: m.lng,
    qrisRef: m.qris_ref,
  }
}

export async function fetchMosques(): Promise<ServiceResult<Mosque[]>> {
  const res = await apiClient.get<BackendMosque[]>('/mosques?status=verified')
  if (!res.ok) return res

  const list = Array.isArray(res.data) ? res.data : []
  return ok(list.map(mapBackendMosque))
}

export async function fetchMosqueById(id: EntityId): Promise<ServiceResult<Mosque>> {
  const res = await apiClient.get<BackendMosque>(`/mosques/${id}`)
  if (!res.ok) return res

  return ok(mapBackendMosque(res.data))
}
