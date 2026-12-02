import { computed, ref } from 'vue'
import { defineStore } from 'pinia'

import { useLoadState } from '@/composables/useLoadState'
import { fetchEventSeeds } from '@/services/eventService'
import type {
  EntityId,
  JumatBerkah,
  JumatBerkahSeed,
  Kajian,
  KajianSeed,
  TicketCategory,
} from '@/types/jamaah'
import { buildJumatBerkah, buildKajian } from '@/utils/event'

/**
 * Daftar kegiatan (kajian & Jumat Berkah) untuk dijelajahi. Dimuat lewat
 * `eventService`; panggil `ensureLoaded()` di halaman yang membutuhkannya.
 */
export const useEventStore = defineStore('events', () => {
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
  const ensureLoaded = () => ensure(fetchEventSeeds, apply)

  function joinedCount(category: TicketCategory, id: EntityId): number {
    return joinedKeys.value.filter((key) => key === `${category}:${id}`).length
  }

  const kajianList = computed<Kajian[]>(() => {
    const now = new Date()

    return kajianSeedList.value.map((seed) =>
      buildKajian(seed, joinedCount('Kajian', seed.id), now),
    )
  })

  const jumatBerkahList = computed<JumatBerkah[]>(() => {
    const now = new Date()

    return jumatSeedList.value.map((seed) =>
      buildJumatBerkah(seed, joinedCount('Jumat Berkah', seed.id), now),
    )
  })

  const upcomingKajian = computed(() =>
    kajianList.value
      .filter((kajian) => kajian.status !== 'Selesai')
      .sort((a, b) => a.dateISO.localeCompare(b.dateISO)),
  )

  const upcomingJumatBerkah = computed(() =>
    jumatBerkahList.value
      .filter((item) => item.status !== 'Selesai')
      .sort((a, b) => a.dateISO.localeCompare(b.dateISO)),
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
