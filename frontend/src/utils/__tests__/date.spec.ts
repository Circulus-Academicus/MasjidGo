import { describe, expect, it } from 'vitest'

import {
  addDays,
  diffInDays,
  formatEventDate,
  formatSubmittedDate,
  fridayISO,
  parseISODate,
  toISODate,
} from '@/utils/date'

describe('parseISODate & toISODate', () => {
  it('parseISODate menghasilkan tengah malam waktu lokal', () => {
    const date = parseISODate('2026-11-27')

    expect(date.getFullYear()).toBe(2026)
    expect(date.getMonth()).toBe(10)
    expect(date.getDate()).toBe(27)
    expect(date.getHours()).toBe(0)
  })

  it('toISODate memakai angka dua digit', () => {
    expect(toISODate(new Date(2026, 0, 5))).toBe('2026-01-05')
  })

  it('bolak-balik tidak mengubah tanggal', () => {
    expect(toISODate(parseISODate('2027-02-09'))).toBe('2027-02-09')
  })
})

describe('addDays', () => {
  it('melewati pergantian bulan dan tahun', () => {
    expect(addDays(5, new Date(2026, 11, 28))).toBe('2027-01-02')
    expect(addDays(-1, new Date(2026, 2, 1))).toBe('2026-02-28')
  })

  it('memperhitungkan tahun kabisat', () => {
    expect(addDays(1, new Date(2028, 1, 28))).toBe('2028-02-29')
  })
})

describe('diffInDays', () => {
  it('menghitung selisih hari kalender', () => {
    expect(diffInDays('2026-11-27', new Date(2026, 10, 26))).toBe(1)
    expect(diffInDays('2026-11-25', new Date(2026, 10, 26))).toBe(-1)
  })

  it('tidak terpengaruh jam saat ini', () => {
    expect(diffInDays('2026-11-27', new Date(2026, 10, 26, 23, 59))).toBe(1)
    expect(diffInDays('2026-11-26', new Date(2026, 10, 26, 0, 1))).toBe(0)
  })
})

describe('fridayISO', () => {
  it('Jumat terdekat dari hari Kamis', () => {
    expect(fridayISO(0, new Date(2026, 10, 26))).toBe('2026-11-27')
  })

  it('hari ini bila sudah Jumat', () => {
    expect(fridayISO(0, new Date(2026, 10, 27))).toBe('2026-11-27')
  })

  it('dari hari Sabtu menuju Jumat pekan depan', () => {
    expect(fridayISO(0, new Date(2026, 10, 28))).toBe('2026-12-04')
  })

  it('bisa digeser per pekan', () => {
    expect(fridayISO(1, new Date(2026, 10, 26))).toBe('2026-12-04')
    expect(fridayISO(2, new Date(2026, 10, 26))).toBe('2026-12-11')
  })
})

describe('format tanggal', () => {
  it('formatEventDate memuat nama hari dan bulan Indonesia', () => {
    expect(formatEventDate('2026-11-27')).toBe('Jumat, 27 November 2026')
  })

  it('formatSubmittedDate hanya tanggal', () => {
    expect(formatSubmittedDate('2026-11-26T10:00:00')).toBe('26 November 2026')
  })
})
