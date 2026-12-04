import { computed, ref } from 'vue'
import { defineStore } from 'pinia'

import { useLoadState } from '@/composables/useLoadState'
import { fetchMosques } from '@/services/mosqueService'
import { useLocationStore } from '@/stores/location'
import type { EntityId, Mosque } from '@/types/jamaah'
import { calculateDistanceKm } from '@/utils/location'

/** Daftar masjid dengan jarak Haversine dari lokasi aktif. Panggil `ensureLoaded()` di halaman yang membutuhkannya. */
export const useMosqueStore = defineStore('mosques', () => {
  const location = useLocationStore()
  const rawList = ref<Mosque[]>([])

  const { status, error, run, ensure } = useLoadState()

  function apply(data: Mosque[]) {
    rawList.value = data
  }

  const list = computed<Mosque[]>(() => {
    const { lat, lng } = location.coords

    return rawList.value.map((mosque) => {
      if (typeof mosque.lat === 'number' && typeof mosque.lng === 'number') {
        return {
          ...mosque,
          distance: calculateDistanceKm(lat, lng, mosque.lat, mosque.lng),
        }
      }

      return mosque
    })
  })

  const load = () => run(() => fetchMosques(), apply)

  const ensureLoaded = () => {
    void location.init()
    return ensure(() => fetchMosques(), apply)
  }

  function getById(id: EntityId) {
    return list.value.find((mosque) => String(mosque.id) === String(id))
  }

  return { status, error, load, ensureLoaded, list, getById }
})
