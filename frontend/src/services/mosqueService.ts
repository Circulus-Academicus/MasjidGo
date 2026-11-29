import { mosques } from '@/mocks/mosques'
import { simulateRequest } from '@/services/shared'

/** Daftar masjid. SAAT INI dari data dummy; ganti dengan `fetch` ke API. */
export function fetchMosques() {
  return simulateRequest(() => mosques)
}
