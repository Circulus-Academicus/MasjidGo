import { defineStore } from 'pinia'
import { ref } from 'vue'

export interface CityOption {
  name: string
  lat: number
  lng: number
}

export const POPULAR_CITIES: CityOption[] = [
  { name: 'Jakarta Pusat', lat: -6.2088, lng: 106.8456 },
  { name: 'Bandung', lat: -6.9175, lng: 107.6191 },
  { name: 'Surabaya', lat: -7.2575, lng: 112.7521 },
  { name: 'Yogyakarta', lat: -7.7956, lng: 110.3695 },
  { name: 'Semarang', lat: -6.9667, lng: 110.4167 },
  { name: 'Medan', lat: 3.5952, lng: 98.6722 },
  { name: 'Makassar', lat: -5.1477, lng: 119.4327 },
]

export const useLocationStore = defineStore('location', () => {
  const lat = ref<number>(-6.2088)
  const lng = ref<number>(106.8456)
  const cityName = ref<string>('Jakarta Pusat')
  const radiusKm = ref<number>(5) // default 5 km
  const isDetecting = ref(false)

  function setCity(city: CityOption) {
    cityName.value = city.name
    lat.value = city.lat
    lng.value = city.lng
  }

  function setRadius(radius: number) {
    radiusKm.value = radius
  }

  function detectDeviceLocation(): Promise<{ lat: number; lng: number }> {
    return new Promise((resolve, reject) => {
      if (!navigator.geolocation) {
        reject(new Error('Geolocation tidak didukung pada peramban ini'))
        return
      }
      isDetecting.value = true
      navigator.geolocation.getCurrentPosition(
        (pos) => {
          lat.value = pos.coords.latitude
          lng.value = pos.coords.longitude
          cityName.value = 'Lokasi Saat Ini'
          isDetecting.value = false
          resolve({ lat: lat.value, lng: lng.value })
        },
        (err) => {
          isDetecting.value = false
          reject(err)
        },
        { enableHighAccuracy: true, timeout: 8000 }
      )
    })
  }

  return {
    lat,
    lng,
    cityName,
    radiusKm,
    isDetecting,
    setCity,
    setRadius,
    detectDeviceLocation,
  }
})
