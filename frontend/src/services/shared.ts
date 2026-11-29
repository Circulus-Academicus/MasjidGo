/**
 * Bentuk hasil bersama untuk semua service. SAAT INI service masih dummy:
 * saat API tersedia, petakan galat server ke `{ ok: false, message }`.
 */
export type ServiceResult<T> = { ok: true; data: T } | { ok: false; message: string }

const LATENCY_MS = 450

export function wait(): Promise<void> {
  return new Promise((resolve) => setTimeout(resolve, LATENCY_MS))
}

export function ok<T>(data: T): ServiceResult<T> {
  return { ok: true, data }
}

export function fail<T>(message: string): ServiceResult<T> {
  return { ok: false, message }
}

const SIMULATION_KEY = 'masjidgo:simulasi'

type Simulation = 'error' | 'lambat'

/**
 * Hanya saat pengembangan: untuk menguji tampilan galat/loading tanpa backend,
 * buka halaman dengan `?simulasi=error` atau `?simulasi=lambat`, atau jalankan di konsol
 * `localStorage.setItem('masjidgo:simulasi', 'error')` (hapus kuncinya untuk berhenti).
 */
function getSimulation(): Simulation | null {
  if (!import.meta.env.DEV || typeof window === 'undefined') return null

  let value: string | null = new URLSearchParams(window.location.search).get('simulasi')

  if (!value) {
    try {
      value = window.localStorage.getItem(SIMULATION_KEY)
    } catch {
      value = null
    }
  }

  return value === 'error' || value === 'lambat' ? value : null
}

/** Meniru permintaan ke server: jeda singkat, lalu data (atau galat saat disimulasikan). */
export async function simulateRequest<T>(produce: () => T): Promise<ServiceResult<T>> {
  const simulation = getSimulation()

  await new Promise<void>((resolve) =>
    setTimeout(resolve, simulation === 'lambat' ? 3000 : LATENCY_MS),
  )

  if (simulation === 'error') {
    return fail('Gagal memuat data. Periksa koneksimu lalu coba lagi.')
  }

  return ok(produce())
}
