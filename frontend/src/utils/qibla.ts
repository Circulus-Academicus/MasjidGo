export interface CityPreset {
  id: string
  name: string
  lat: number
  lng: number
}

const KAABAH_LAT = 21.422487
const KAABAH_LNG = 39.826206
const EARTH_RADIUS_KM = 6371

export const DEFAULT_CITY: CityPreset = {
  id: 'surakarta',
  name: 'Surakarta',
  lat: -7.5666,
  lng: 110.8166,
}

export const CITY_PRESETS: CityPreset[] = [
  DEFAULT_CITY,
  { id: 'yogyakarta', name: 'Yogyakarta', lat: -7.7956, lng: 110.3695 },
  { id: 'jakarta', name: 'Jakarta', lat: -6.2088, lng: 106.8456 },
  { id: 'bandung', name: 'Bandung', lat: -6.9175, lng: 107.6191 },
  { id: 'surabaya', name: 'Surabaya', lat: -7.2575, lng: 112.7521 },
]

function toRad(deg: number): number {
  return (deg * Math.PI) / 180
}

function toDeg(rad: number): number {
  return (rad * 180) / Math.PI
}

export function calculateQiblaBearing(lat: number, lng: number): number {
  const lat1 = toRad(lat)
  const lat2 = toRad(KAABAH_LAT)
  const dLng = toRad(KAABAH_LNG - lng)

  const y = Math.sin(dLng) * Math.cos(lat2)
  const x =
    Math.cos(lat1) * Math.sin(lat2) -
    Math.sin(lat1) * Math.cos(lat2) * Math.cos(dLng)

  return (toDeg(Math.atan2(y, x)) + 360) % 360
}

export function calculateKaabahDistanceKm(lat: number, lng: number): number {
  const dLat = toRad(KAABAH_LAT - lat)
  const dLng = toRad(KAABAH_LNG - lng)
  const lat1 = toRad(lat)
  const lat2 = toRad(KAABAH_LAT)

  const a =
    Math.sin(dLat / 2) * Math.sin(dLat / 2) +
    Math.cos(lat1) * Math.cos(lat2) * Math.sin(dLng / 2) * Math.sin(dLng / 2)

  const c = 2 * Math.atan2(Math.sqrt(a), Math.sqrt(1 - a))
  return Math.round(EARTH_RADIUS_KM * c)
}

export interface OrientationReading {
  /** Khusus Safari iOS: arah kompas sebenarnya (derajat dari utara). */
  webkitCompassHeading?: number
  absolute?: boolean
  alpha?: number | null
}

/**
 * Arah hadap perangkat (derajat dari utara, 0-359) dari pembacaan sensor,
 * atau null bila pembacaan belum bisa dipakai (mis. sensor tidak absolut).
 */
export function headingFromOrientation(reading: OrientationReading): number | null {
  const { webkitCompassHeading, absolute, alpha } = reading

  if (typeof webkitCompassHeading === 'number' && Number.isFinite(webkitCompassHeading)) {
    return (webkitCompassHeading + 360) % 360
  }

  if (absolute && typeof alpha === 'number' && Number.isFinite(alpha)) {
    return (360 - alpha) % 360
  }

  return null
}
