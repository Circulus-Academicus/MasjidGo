import { computed, ref } from 'vue'

export const PAGE_SIZE = 5

/**
 * Pembagian halaman untuk tabel admin. `source` adalah daftar yang sudah difilter.
 * Halaman otomatis dikembalikan ke rentang yang valid saat jumlah data berkurang;
 * panggil `reset()` saat filter/pencarian diubah supaya kembali ke halaman 1.
 */
export function usePagination<T>(source: () => readonly T[], size = PAGE_SIZE) {
  const requested = ref(1)
  const total = computed(() => source().length)
  const pageCount = computed(() => Math.max(1, Math.ceil(total.value / size)))
  const page = computed(() => Math.min(requested.value, pageCount.value))
  const rows = computed(() => source().slice((page.value - 1) * size, page.value * size))
  const from = computed(() => (total.value ? (page.value - 1) * size + 1 : 0))
  const to = computed(() => Math.min(page.value * size, total.value))

  return {
    page,
    pageCount,
    rows,
    total,
    from,
    to,
    prev: () => (requested.value = Math.max(1, page.value - 1)),
    next: () => (requested.value = Math.min(pageCount.value, page.value + 1)),
    reset: () => (requested.value = 1),
  }
}

const MONTHS = ['Jan', 'Feb', 'Mar', 'Apr', 'Mei', 'Jun', 'Jul', 'Agu', 'Sep', 'Okt', 'Nov', 'Des']

/** Mengubah label seperti "18 Jun 2025" atau "18 Jun 2025, 09.14" menjadi cap waktu (awal hari). */
export function parseIdDate(label: string): number | null {
  const m = /^(\d{1,2})\s+([A-Za-z]{3})\s+(\d{4})/.exec(label)
  if (!m) return null

  const month = MONTHS.indexOf(m[2] as string)
  if (month < 0) return null

  return new Date(Number(m[3]), month, Number(m[1])).getTime()
}

/** `from` dan `to` berformat YYYY-MM-DD (nilai input tanggal); keduanya boleh kosong. */
export function inDateRange(label: string, from: string, to: string): boolean {
  if (!from && !to) return true

  const time = parseIdDate(label)
  if (time === null) return true

  if (from && time < new Date(`${from}T00:00:00`).getTime()) return false
  if (to && time > new Date(`${to}T00:00:00`).getTime()) return false

  return true
}
