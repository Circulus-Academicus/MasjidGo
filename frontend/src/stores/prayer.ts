import { ref, watch } from 'vue'
import { defineStore } from 'pinia'

import { useLoadState } from '@/composables/useLoadState'
import { fetchPrayerTimes } from '@/services/prayerService'
import { useLocationStore } from '@/stores/location'
import type { PrayerTime } from '@/types/jamaah'

/**
 * Jadwal salat harian dari `GET /prayer-times` berdasarkan koordinat lokasi aktif.
 * Panggil `ensureLoaded()` di halaman yang membutuhkannya.
 */
export const usePrayerStore = defineStore('prayer', () => {
  const location = useLocationStore()
  const times = ref<PrayerTime[]>([])
  const date = ref('')

  const { status, error, run, ensure } = useLoadState()

  function apply(data: { date: string; times: PrayerTime[] }) {
    date.value = data.date
    times.value = data.times
  }

  const load = () => run(() => fetchPrayerTimes(location.coords), apply)

  const ensureLoaded = () => {
    void location.init()
    return ensure(() => fetchPrayerTimes(location.coords), apply)
  }

  watch(
    () => `${location.coords.lat.toFixed(4)},${location.coords.lng.toFixed(4)}`,
    () => {
      if (status.value !== 'idle') {
        void load()
      }
    },
  )

  return { times, date, status, error, load, ensureLoaded }
})
