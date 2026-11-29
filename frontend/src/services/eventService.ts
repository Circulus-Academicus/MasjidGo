import { jumatBerkahSeeds } from '@/mocks/jumatBerkah'
import { kajianSeeds } from '@/mocks/kajian'
import { simulateRequest } from '@/services/shared'

/** Daftar kajian dan Jumat Berkah. SAAT INI dari data dummy; ganti dengan `fetch` ke API. */
export function fetchEventSeeds() {
  return simulateRequest(() => ({ kajian: kajianSeeds, jumatBerkah: jumatBerkahSeeds }))
}
