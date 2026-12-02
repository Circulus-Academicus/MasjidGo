import { computed, ref, watch } from 'vue'
import { defineStore } from 'pinia'

import {
  fetchMosqueApplication,
  submitMosqueApplication,
} from '@/services/mosqueApplicationService'
import type { ServiceResult } from '@/services/shared'
import { useAuthStore } from '@/stores/auth'
import type { MosqueApplication, MosqueApplicationInput } from '@/types/mosqueApplication'

const STORAGE_PREFIX = 'masjidgo:mosque-application:'

function isApplication(value: unknown): value is MosqueApplication {
  if (typeof value !== 'object' || value === null) return false

  const candidate = value as Record<string, unknown>

  return (
    typeof candidate.id === 'string' &&
    typeof candidate.mosqueName === 'string' &&
    typeof candidate.status === 'string' &&
    typeof candidate.submittedAt === 'string'
  )
}

function load(key: string): MosqueApplication | null {
  try {
    const raw = window.localStorage.getItem(key)

    if (!raw) return null

    const parsed: unknown = JSON.parse(raw)

    return isApplication(parsed) ? parsed : null
  } catch {
    return null
  }
}

/**
 * Pengajuan pendaftaran masjid milik jamaah yang sedang masuk. Data diambil
 * dari `GET /me/mosques`; localStorage hanya dipakai sebagai cache tampilan.
 */
export const useMosqueApplicationStore = defineStore('mosqueApplication', () => {
  const auth = useAuthStore()

  const application = ref<MosqueApplication | null>(null)

  const storageKey = computed(() =>
    auth.isLoggedIn ? `${STORAGE_PREFIX}${auth.profile.email.toLowerCase()}` : null,
  )

  function persist() {
    const key = storageKey.value

    if (!key) return

    try {
      if (application.value) {
        window.localStorage.setItem(key, JSON.stringify(application.value))
      } else {
        window.localStorage.removeItem(key)
      }
    } catch {
      // Penyimpanan penuh atau diblokir: status tetap tampil selama halaman terbuka.
    }
  }

  async function refresh(): Promise<void> {
    if (!auth.isLoggedIn) return

    const result = await fetchMosqueApplication()

    if (!result.ok) return

    application.value = result.data
    persist()
  }

  // Muat ulang saat akun berganti (masuk/keluar).
  watch(
    storageKey,
    (key) => {
      application.value = key ? load(key) : null

      if (key) void refresh()
    },
    { immediate: true },
  )

  /** Boleh mengajukan bila belum pernah mengajukan atau pengajuan sebelumnya ditolak. */
  const canApply = computed(
    () => application.value === null || application.value.status === 'Ditolak',
  )

  async function submit(
    input: MosqueApplicationInput,
  ): Promise<ServiceResult<MosqueApplication>> {
    const result = await submitMosqueApplication(input)

    if (result.ok) {
      application.value = result.data
      persist()
      await auth.refreshProfile()
    }

    return result
  }

  return { application, canApply, refresh, submit }
})
