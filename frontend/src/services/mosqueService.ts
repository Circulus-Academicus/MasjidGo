import { apiClient } from '@/services/apiClient'
import type { ApiMosque } from '@/services/apiTypes'
import { mapApiMosque } from '@/services/mappers'
import { ok, type ServiceResult } from '@/services/shared'
import type { Mosque } from '@/types/jamaah'

/** Daftar masjid dari `GET /mosques`. */
export async function fetchMosques(coords?: {
  lat: number
  lng: number
}): Promise<ServiceResult<Mosque[]>> {
  const params = new URLSearchParams({ limit: '50' })

  if (coords) {
    params.set('lat', String(coords.lat))
    params.set('lng', String(coords.lng))
    params.set('radius_km', '50')
  }

  const result = await apiClient.get<ApiMosque[] | null>(`/mosques?${params.toString()}`)

  if (!result.ok) return result

  return ok((result.data ?? []).map(mapApiMosque))
}

/** Detail masjid berdasarkan ID dari `GET /mosques/:id`. */
export async function fetchMosqueById(id: string): Promise<ServiceResult<Mosque>> {
  const result = await apiClient.get<ApiMosque>(`/mosques/${id}`)

  if (!result.ok) return result

  return ok(mapApiMosque(result.data))
}
