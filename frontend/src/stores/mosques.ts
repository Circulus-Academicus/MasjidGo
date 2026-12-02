import { ref } from 'vue'
import { defineStore } from 'pinia'

import { useLoadState } from '@/composables/useLoadState'
import { fetchMosques } from '@/services/mosqueService'
import type { EntityId, Mosque } from '@/types/jamaah'

/** Daftar masjid. Panggil `ensureLoaded()` di halaman yang membutuhkannya. */
export const useMosqueStore = defineStore('mosques', () => {
  const list = ref<Mosque[]>([])

  const { status, error, run, ensure } = useLoadState()

  function apply(data: Mosque[]) {
    list.value = data
  }

  const load = () => run(fetchMosques, apply)
  const ensureLoaded = () => ensure(fetchMosques, apply)

  function getById(id: EntityId) {
    return list.value.find((mosque) => String(mosque.id) === String(id))
  }

  return { status, error, load, ensureLoaded, list, getById }
})
