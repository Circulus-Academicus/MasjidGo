import { ref } from 'vue'
import { defineStore } from 'pinia'

import { useAuthStore } from '@/stores/auth'
import {
  FALLBACK_JAKARTA,
  findNearestCity,
  reverseGeocodeCity,
  type IndonesiaCity,
} from '@/utils/location'

const LOCATION_STORAGE_KEY = 'masjidgo:location'

export type LocationSource = 'gps' | 'profile' | 'manual' | 'default'

export interface Coordinates {
  lat: number
  lng: number
}

interface StoredLocation {
  lat: number
  lng: number
  cityName: string
  cityId?: string | null
  source: 'gps' | 'manual'
}

function readStoredLocation(): StoredLocation | null {
  try {
    const raw = window.localStorage.getItem(LOCATION_STORAGE_KEY)
    if (!raw) return null

    const parsed = JSON.parse(raw) as Partial<StoredLocation>
    if (
      typeof parsed.lat === 'number' &&
      Number.isFinite(parsed.lat) &&
      typeof parsed.lng === 'number' &&
      Number.isFinite(parsed.lng) &&
      typeof parsed.cityName === 'string' &&
      parsed.cityName.trim().length > 0 &&
      (parsed.source === 'gps' || parsed.source === 'manual')
    ) {
      return {
        lat: parsed.lat,
        lng: parsed.lng,
        cityName: parsed.cityName,
        cityId: parsed.cityId ?? null,
        source: parsed.source,
      }
    }
  } catch {
    // Abaikan data localStorage yang rusak atau diblokir.
  }

  return null
}

function writeStoredLocation(data: StoredLocation) {
  try {
    window.localStorage.setItem(LOCATION_STORAGE_KEY, JSON.stringify(data))
  } catch {
    // Abaikan jika penyimpanan diblokir.
  }
}

function getBrowserPosition(timeoutMs = 7000): Promise<GeolocationPosition> {
  return new Promise((resolve, reject) => {
    if (typeof navigator === 'undefined' || !navigator.geolocation) {
      reject(new Error('Geolokasi tidak didukung browser ini.'))
      return
    }

    navigator.geolocation.getCurrentPosition(resolve, reject, {
      enableHighAccuracy: false,
      timeout: timeoutMs,
      maximumAge: 5 * 60 * 1000,
    })
  })
}

/**
 * Lokasi aktif pengguna untuk jadwal salat dan jarak masjid terdekat.
 * Prioritas: pilihan manual / GPS browser -> koordinat profil database ->
 * lokasi tersimpan di localStorage -> default Jakarta.
 */
export const useLocationStore = defineStore('location', () => {
  const auth = useAuthStore()

  const stored = readStoredLocation()
  const profileLat = auth.profile.lastLat
  const profileLng = auth.profile.lastLng
  const hasProfileCoords =
    typeof profileLat === 'number' &&
    Number.isFinite(profileLat) &&
    typeof profileLng === 'number' &&
    Number.isFinite(profileLng)

  const initialCoords: Coordinates = stored
    ? { lat: stored.lat, lng: stored.lng }
    : hasProfileCoords
      ? { lat: profileLat, lng: profileLng }
      : { lat: FALLBACK_JAKARTA.lat, lng: FALLBACK_JAKARTA.lng }

  const initialCityName = stored
    ? stored.cityName
    : hasProfileCoords
      ? findNearestCity(profileLat, profileLng).city.name
      : FALLBACK_JAKARTA.name

  const initialSource: LocationSource = stored
    ? stored.source
    : hasProfileCoords
      ? 'profile'
      : 'default'

  const coords = ref<Coordinates>(initialCoords)
  const cityName = ref<string>(initialCityName)
  const selectedCityId = ref<string | null>(
    stored?.cityId ?? (initialSource === 'default' ? FALLBACK_JAKARTA.id : null),
  )
  const source = ref<LocationSource>(initialSource)
  const isLocating = ref(false)
  const isPickerOpen = ref(false)

  let hasInitialized = false
  let initPromise: Promise<void> | null = null

  async function applyGpsCoordinates(lat: number, lng: number) {
    coords.value = { lat, lng }
    source.value = 'gps'
    selectedCityId.value = null

    const resolvedName = await reverseGeocodeCity(lat, lng)
    cityName.value = resolvedName

    writeStoredLocation({
      lat,
      lng,
      cityName: resolvedName,
      cityId: null,
      source: 'gps',
    })

    if (auth.isLoggedIn) {
      void auth.updateCoordinates(lat, lng)
    }
  }

  async function applyProfileFallback(): Promise<boolean> {
    await auth.ensureHydrated()
    const lat = auth.profile.lastLat
    const lng = auth.profile.lastLng

    if (
      typeof lat === 'number' &&
      Number.isFinite(lat) &&
      typeof lng === 'number' &&
      Number.isFinite(lng)
    ) {
      coords.value = { lat, lng }
      source.value = 'profile'
      selectedCityId.value = null
      cityName.value = await reverseGeocodeCity(lat, lng)
      return true
    }

    return false
  }

  async function runInit(): Promise<void> {
    // Hormati pilihan kota manual yang sudah disimpan pengguna.
    if (stored?.source === 'manual') {
      return
    }

    isLocating.value = true
    try {
      const position = await getBrowserPosition()
      await applyGpsCoordinates(position.coords.latitude, position.coords.longitude)
    } catch {
      // Geolocation ditolak/timeout: gunakan koordinat profil DB atau localStorage sebelum default Jakarta.
      if (!stored) {
        const appliedProfile = await applyProfileFallback()
        if (!appliedProfile) {
          coords.value = { lat: FALLBACK_JAKARTA.lat, lng: FALLBACK_JAKARTA.lng }
          cityName.value = FALLBACK_JAKARTA.name
          selectedCityId.value = FALLBACK_JAKARTA.id
          source.value = 'default'
        }
      }
    } finally {
      isLocating.value = false
    }
  }

  function init(): Promise<void> {
    if (hasInitialized) return initPromise ?? Promise.resolve()
    hasInitialized = true
    initPromise = runInit()
    return initPromise
  }

  async function detectCurrentLocation(): Promise<{ ok: boolean; message: string }> {
    isLocating.value = true
    try {
      const position = await getBrowserPosition(8000)
      await applyGpsCoordinates(position.coords.latitude, position.coords.longitude)
      isPickerOpen.value = false
      return { ok: true, message: `Lokasi diperbarui ke ${cityName.value}.` }
    } catch {
      return {
        ok: false,
        message: 'Tidak dapat mengakses lokasi GPS. Silakan pilih kota secara manual.',
      }
    } finally {
      isLocating.value = false
    }
  }

  function selectCity(city: IndonesiaCity) {
    coords.value = { lat: city.lat, lng: city.lng }
    cityName.value = city.name
    selectedCityId.value = city.id
    source.value = 'manual'

    writeStoredLocation({
      lat: city.lat,
      lng: city.lng,
      cityName: city.name,
      cityId: city.id,
      source: 'manual',
    })

    if (auth.isLoggedIn) {
      void auth.updateCoordinates(city.lat, city.lng)
    }

    isPickerOpen.value = false
  }

  function openPicker() {
    isPickerOpen.value = true
  }

  function closePicker() {
    isPickerOpen.value = false
  }

  return {
    coords,
    cityName,
    selectedCityId,
    source,
    isLocating,
    isPickerOpen,
    init,
    detectCurrentLocation,
    selectCity,
    openPicker,
    closePicker,
  }
})
