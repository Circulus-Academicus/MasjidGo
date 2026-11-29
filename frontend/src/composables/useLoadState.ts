import { ref } from 'vue'

import type { ServiceResult } from '@/services/shared'
import type { LoadStatus } from '@/utils/loadStatus'

/**
 * Status muat untuk satu sumber data (dipakai store). Permintaan yang sedang
 * berjalan tidak dikirim dua kali, dan kegagalan tidak membuat data lama hilang.
 */
export function useLoadState() {
  const status = ref<LoadStatus>('idle')
  const error = ref('')

  let pending: Promise<void> | null = null

  /** Selalu memuat ulang (dipakai tombol "Coba lagi"). */
  function run<T>(
    task: () => Promise<ServiceResult<T>>,
    apply: (data: T) => void,
  ): Promise<void> {
    if (pending) return pending

    status.value = 'loading'
    error.value = ''

    pending = task()
      .then((result) => {
        if (result.ok) {
          apply(result.data)
          status.value = 'success'
        } else {
          error.value = result.message
          status.value = 'error'
        }
      })
      .catch(() => {
        error.value = 'Terjadi kesalahan yang tidak terduga. Coba lagi.'
        status.value = 'error'
      })
      .finally(() => {
        pending = null
      })

    return pending
  }

  /** Memuat hanya bila belum pernah dimuat atau sebelumnya gagal. */
  function ensure<T>(
    task: () => Promise<ServiceResult<T>>,
    apply: (data: T) => void,
  ): Promise<void> {
    if (status.value === 'idle' || status.value === 'error') return run(task, apply)

    return pending ?? Promise.resolve()
  }

  return { status, error, run, ensure }
}
