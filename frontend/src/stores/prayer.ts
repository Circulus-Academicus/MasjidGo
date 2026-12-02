import { ref } from 'vue'
import { defineStore } from 'pinia'

import { useLoadState } from '@/composables/useLoadState'
import { fetchPrayerTimes } from '@/services/prayerService'
import type { PrayerTime } from '@/types/jamaah'

/**
 * Jadwal salat harian dari `GET /prayer-times`. Panggil `ensureLoaded()` di
 * halaman yang membutuhkannya.
 */
export const usePrayerStore = defineStore('prayer', () => {
  const times = ref<PrayerTime[]>([])
  const date = ref('')

  const { status, error, run, ensure } = useLoadState()

  function apply(data: { date: string; times: PrayerTime[] }) {
    date.value = data.date
    times.value = data.times
  }

  const load = () => run(() => fetchPrayerTimes(), apply)
  const ensureLoaded = () => ensure(() => fetchPrayerTimes(), apply)

  return { times, date, status, error, load, ensureLoaded }
})
