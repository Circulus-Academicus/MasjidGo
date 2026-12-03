import { ref } from 'vue'
import { describe, expect, it } from 'vitest'

import { inDateRange, parseIdDate, usePagination } from '@/portal/lists'

describe('usePagination', () => {
  const items = Array.from({ length: 12 }, (_, i) => i + 1)

  it('membagi 12 data menjadi 3 halaman berisi 5, 5, dan 2', () => {
    const p = usePagination(() => items, 5)

    expect(p.pageCount.value).toBe(3)
    expect(p.rows.value).toEqual([1, 2, 3, 4, 5])
    expect([p.from.value, p.to.value, p.total.value]).toEqual([1, 5, 12])

    p.next()
    expect(p.rows.value).toEqual([6, 7, 8, 9, 10])
    p.next()
    expect(p.rows.value).toEqual([11, 12])
    expect([p.from.value, p.to.value]).toEqual([11, 12])
  })

  it('tidak melewati halaman pertama atau terakhir', () => {
    const p = usePagination(() => items, 5)

    p.prev()
    expect(p.page.value).toBe(1)

    p.next()
    p.next()
    p.next()
    expect(p.page.value).toBe(3)
  })

  it('kembali ke halaman yang valid saat data berkurang, dan reset() ke halaman 1', () => {
    const data = ref(items)
    const p = usePagination(() => data.value, 5)

    p.next()
    p.next()
    data.value = items.slice(0, 6)
    expect(p.page.value).toBe(2)

    p.reset()
    expect(p.page.value).toBe(1)
  })

  it('data kosong tetap punya 1 halaman dan rentang 0', () => {
    const p = usePagination(() => [], 5)

    expect(p.pageCount.value).toBe(1)
    expect([p.from.value, p.to.value, p.total.value]).toEqual([0, 0, 0])
  })
})

describe('tanggal', () => {
  it('membaca label tanggal Indonesia', () => {
    expect(parseIdDate('18 Jun 2025')).toBe(new Date(2025, 5, 18).getTime())
    expect(parseIdDate('9 Agu 2025, 09.14')).toBe(new Date(2025, 7, 9).getTime())
    expect(parseIdDate('bukan tanggal')).toBeNull()
  })

  it('menyaring rentang tanggal secara inklusif', () => {
    expect(inDateRange('18 Jun 2025', '', '')).toBe(true)
    expect(inDateRange('18 Jun 2025', '2025-06-18', '2025-06-18')).toBe(true)
    expect(inDateRange('17 Jun 2025', '2025-06-18', '')).toBe(false)
    expect(inDateRange('19 Jun 2025', '', '2025-06-18')).toBe(false)
  })
})
