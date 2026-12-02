import { apiClient } from '@/services/apiClient'
import type { ApiPrayerTimes } from '@/services/apiTypes'
import { ok, type ServiceResult } from '@/services/shared'
import type { PrayerTime } from '@/types/jamaah'

export type PrayerSchedule = {
  /** Tanggal jadwal (YYYY-MM-DD) menurut backend. */
  date: string
  times: PrayerTime[]
}

/** Urutan salat fardhu yang ditampilkan pada kartu jadwal. */
const PRAYER_ORDER: Array<{ key: keyof ApiPrayerTimes['prayer_times']; name: string }> = [
  { key: 'subuh', name: 'Subuh' },
  { key: 'dzuhur', name: 'Dzuhur' },
  { key: 'ashar', name: 'Ashar' },
  { key: 'maghrib', name: 'Maghrib' },
  { key: 'isya', name: 'Isya' },
]

/** Jadwal salat dari `GET /prayer-times` (default koordinat Jakarta). */
export async function fetchPrayerTimes(coords?: {
  lat: number
  lng: number
}): Promise<ServiceResult<PrayerSchedule>> {
  const params = new URLSearchParams()

  if (coords) {
    params.set('lat', String(coords.lat))
    params.set('lng', String(coords.lng))
  }

  const query = params.toString()
  const result = await apiClient.get<ApiPrayerTimes>(
    `/prayer-times${query ? `?${query}` : ''}`,
  )

  if (!result.ok) return result

  const times = PRAYER_ORDER.flatMap(({ key, name }) => {
    const time = result.data.prayer_times[key]

    return time ? [{ name, time }] : []
  })

  return ok({ date: result.data.date, times })
}
