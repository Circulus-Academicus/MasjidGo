import { describe, expect, it } from 'vitest'

import type { PrayerTime } from '@/types/jamaah'
import {
  clampPercent,
  formatCountdown,
  formatDistance,
  formatFileSize,
  formatNumber,
  formatRupiah,
  getInitials,
  getPrayerState,
  parsePrayerTime,
  progressPercent,
} from '@/utils/format'

const HOUR = 3_600_000

describe('formatRupiah & formatNumber', () => {
  it('memakai pemisah ribuan titik', () => {
    expect(formatRupiah(100_000)).toMatch(/^Rp\s?100\.000$/)
    expect(formatNumber(1_234_567)).toBe('1.234.567')
  })

  it('formatDistance memakai koma desimal', () => {
    expect(formatDistance(1234.56)).toBe('1.234,6 km')
  })
})

describe('clampPercent & progressPercent', () => {
  it('membatasi nilai ke 0-100', () => {
    expect(clampPercent(150)).toBe(100)
    expect(clampPercent(-5)).toBe(0)
    expect(clampPercent(42)).toBe(42)
  })

  it('menghitung persentase terkumpul', () => {
    expect(progressPercent(50, 200)).toBe(25)
    expect(progressPercent(300, 200)).toBe(100)
  })

  it('target nol atau negatif tidak menyebabkan pembagian nol', () => {
    expect(progressPercent(50, 0)).toBe(0)
    expect(progressPercent(50, -10)).toBe(0)
  })
})

describe('getInitials', () => {
  it('mengambil maksimal dua huruf awal', () => {
    expect(getInitials('Ahmad Fauzi Rahman')).toBe('AF')
    expect(getInitials('  budi  ')).toBe('B')
    expect(getInitials('')).toBe('')
  })
})

describe('formatCountdown', () => {
  it('memformat jam:menit:detik', () => {
    expect(formatCountdown(3_723_000)).toBe('01:02:03')
  })

  it('tidak pernah negatif', () => {
    expect(formatCountdown(-5000)).toBe('00:00:00')
  })
})

describe('formatFileSize', () => {
  it('memilih satuan yang sesuai', () => {
    expect(formatFileSize(500)).toBe('500 B')
    expect(formatFileSize(2048)).toBe('2 KB')
    expect(formatFileSize(5 * 1024 * 1024)).toBe('5.0 MB')
  })
})

describe('parsePrayerTime', () => {
  it('mengubah "HH:mm" menjadi Date pada hari yang sama', () => {
    const base = new Date(2026, 10, 26, 8, 15, 30)
    const result = parsePrayerTime('17:50', base)

    expect(result.getFullYear()).toBe(2026)
    expect(result.getMonth()).toBe(10)
    expect(result.getDate()).toBe(26)
    expect(result.getHours()).toBe(17)
    expect(result.getMinutes()).toBe(50)
    expect(result.getSeconds()).toBe(0)
  })
})

describe('getPrayerState', () => {
  const times: PrayerTime[] = [
    { name: 'Subuh', time: '04:30' },
    { name: 'Dzuhur', time: '11:45' },
    { name: 'Ashar', time: '15:00' },
    { name: 'Maghrib', time: '17:50' },
    { name: 'Isya', time: '19:00' },
  ]

  it('di antara dua waktu salat', () => {
    const state = getPrayerState(times, new Date(2026, 10, 26, 12, 0))

    expect(state.current?.name).toBe('Dzuhur')
    expect(state.next?.name).toBe('Ashar')
    expect(state.remainingMs).toBe(3 * HOUR)
  })

  it('sebelum Subuh: belum ada salat berjalan', () => {
    const state = getPrayerState(times, new Date(2026, 10, 26, 3, 0))

    expect(state.current).toBeNull()
    expect(state.next?.name).toBe('Subuh')
    expect(state.remainingMs).toBe(1.5 * HOUR)
  })

  it('setelah Isya: target pindah ke Subuh besok', () => {
    const state = getPrayerState(times, new Date(2026, 10, 26, 20, 0))

    expect(state.current?.name).toBe('Isya')
    expect(state.next?.name).toBe('Subuh')
    expect(state.remainingMs).toBe(8.5 * HOUR)
  })

  it('tepat pada waktu salat dihitung sebagai salat berjalan', () => {
    const state = getPrayerState(times, new Date(2026, 10, 26, 11, 45, 0))

    expect(state.current?.name).toBe('Dzuhur')
    expect(state.next?.name).toBe('Ashar')
  })

  it('jadwal kosong tidak error', () => {
    expect(getPrayerState([], new Date(2026, 10, 26, 12, 0))).toEqual({
      current: null,
      next: null,
      remainingMs: 0,
    })
  })
})
