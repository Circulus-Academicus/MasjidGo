import { donations } from '@/mocks/donations'
import { simulateRequest } from '@/services/shared'

/** Program donasi. SAAT INI dari data dummy; ganti dengan `fetch` ke API. */
export function fetchDonations() {
  return simulateRequest(() => donations)
}
