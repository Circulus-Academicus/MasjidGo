import { computed, ref } from 'vue'
import { defineStore } from 'pinia'

import { useLoadState } from '@/composables/useLoadState'
import { fetchEventSeeds } from '@/services/eventService'
import { useLocationStore } from '@/stores/location'
import { useMosqueStore } from '@/stores/mosques'
import type {
  EntityId,
  JumatBerkah,
  JumatBerkahSeed,
  Kajian,
  KajianSeed,
  TicketCategory,
} from '@/types/jamaah'
import { buildJumatBerkah, buildKajian } from '@/utils/event'
import { calculateDistanceKm } from '@/utils/location'

/**
 * Daftar kegiatan (kajian & Jumat Berkah) untuk dijelajahi. Dimuat lewat
 * `eventService`; panggil `ensureLoaded()` di halaman yang membutuhkannya.
 */
export const useEventStore = defineStore('events', () => {
  const location = useLocationStore()
  const mosques = useMosqueStore()
  const kajianSeedList = ref<KajianSeed[]>([])
  const jumatSeedList = ref<JumatBerkahSeed[]>([])

  /** Kegiatan yang diikuti pengguna pada sesi ini, kuncinya `Kajian:1`. */
  const joinedKeys = ref<string[]>([])

  const { status, error, run, ensure } = useLoadState()

  function apply(data: { kajian: KajianSeed[]; jumatBerkah: JumatBerkahSeed[] }) {
    kajianSeedList.value = data.kajian
    jumatSeedList.value = data.jumatBerkah
  }

  const load = () => run(fetchEventSeeds, apply)
  const ensureLoaded = () => {
    void location.init()
    return ensure(fetchEventSeeds, apply)
  }

  function joinedCount(category: TicketCategory, id: EntityId): number {
    return joinedKeys.value.filter((key) => key === `${category}:${id}`).length
  }

  function resolveDistance(seed: { mosqueId: EntityId; lat?: number; lng?: number }): number | undefined {
    const mosqueFallback =
      typeof seed.lat === 'number' && typeof seed.lng === 'number'
        ? null
        : mosques.getById(seed.mosqueId)
    const targetLat = typeof seed.lat === 'number' ? seed.lat : mosqueFallback?.lat
    const targetLng = typeof seed.lng === 'number' ? seed.lng : mosqueFallback?.lng

    if (typeof targetLat !== 'number' || typeof targetLng !== 'number') {
      return undefined
    }

    return calculateDistanceKm(location.coords.lat, location.coords.lng, targetLat, targetLng)
  }

  const kajianList = computed<Kajian[]>(() => {
    const now = new Date()

    return kajianSeedList.value.map((seed) => {
      const built = buildKajian(seed, joinedCount('Kajian', seed.id), now)
      return {
        ...built,
        distance: resolveDistance(seed),
      }
    })
  })

  const jumatBerkahList = computed<JumatBerkah[]>(() => {
    const now = new Date()

    return jumatSeedList.value.map((seed) => {
      const built = buildJumatBerkah(seed, joinedCount('Jumat Berkah', seed.id), now)
      return {
        ...built,
        distance: resolveDistance(seed),
      }
    })
  })

  function sortByNearestThenDate<T extends { distance?: number; dateISO: string }>(a: T, b: T): number {
    const distA = typeof a.distance === 'number' ? a.distance : Number.POSITIVE_INFINITY
    const distB = typeof b.distance === 'number' ? b.distance : Number.POSITIVE_INFINITY
    if (distA !== distB) return distA - distB
    return a.dateISO.localeCompare(b.dateISO)
  }

  const upcomingKajian = computed(() =>
    kajianList.value
      .filter((kajian) => kajian.status !== 'Selesai')
      .sort(sortByNearestThenDate),
  )

  const upcomingJumatBerkah = computed(() =>
    jumatBerkahList.value
      .filter((item) => item.status !== 'Selesai')
      .sort(sortByNearestThenDate),
  )

  function getKajianById(id: EntityId) {
    return kajianList.value.find((kajian) => String(kajian.id) === String(id))
  }

  function getJumatBerkahById(id: EntityId) {
    return jumatBerkahList.value.find((item) => String(item.id) === String(id))
  }

  function markJoined(category: TicketCategory, id: EntityId) {
    joinedKeys.value.push(`${category}:${id}`)
  }

  return {
    status,
    error,
    load,
    ensureLoaded,
    kajianList,
    jumatBerkahList,
    upcomingKajian,
    upcomingJumatBerkah,
    getKajianById,
    getJumatBerkahById,
    markJoined,
  }
})
