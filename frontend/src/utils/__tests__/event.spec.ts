import { describe, expect, it } from 'vitest'

import { jumatBerkahSeeds } from '@/mocks/jumatBerkah'
import { kajianSeeds } from '@/mocks/kajian'
import { ticketSeeds } from '@/mocks/tickets'
import type { JumatBerkahSeed, KajianSeed, TicketSeed } from '@/types/jamaah'
import {
  buildJumatBerkah,
  buildKajian,
  buildTicket,
  getDayGroup,
  getJumatBerkahStatus,
  getKajianStatus,
  getTicketStatus,
  makeBookingCode,
} from '@/utils/event'

// Kamis, 26 November 2026.
const NOW = new Date(2026, 10, 26, 10, 0)

describe('getDayGroup', () => {
  it('mengelompokkan berdasarkan jarak hari', () => {
    expect(getDayGroup('2026-11-26', NOW)).toBe('hari-ini')
    expect(getDayGroup('2026-11-29', NOW)).toBe('minggu-ini')
    expect(getDayGroup('2026-12-02', NOW)).toBe('minggu-ini')
    expect(getDayGroup('2026-12-03', NOW)).toBe('terdekat')
  })
})

describe('getKajianStatus', () => {
  it('Pendaftaran Dibuka bila masih ada kursi', () => {
    expect(getKajianStatus('2026-11-27', 10, 12, NOW)).toBe('Pendaftaran Dibuka')
    expect(getKajianStatus('2026-11-26', 10, 12, NOW)).toBe('Pendaftaran Dibuka')
  })

  it('Kuota Penuh tepat saat peserta mencapai kuota', () => {
    expect(getKajianStatus('2026-11-27', 12, 12, NOW)).toBe('Kuota Penuh')
  })

  it('Selesai mengalahkan status penuh', () => {
    expect(getKajianStatus('2026-11-25', 12, 12, NOW)).toBe('Selesai')
  })
})

describe('getJumatBerkahStatus', () => {
  it('Kupon Tersedia, Kupon Habis, dan Selesai', () => {
    expect(getJumatBerkahStatus('2026-11-27', 99, 100, NOW)).toBe('Kupon Tersedia')
    expect(getJumatBerkahStatus('2026-11-27', 100, 100, NOW)).toBe('Kupon Habis')
    expect(getJumatBerkahStatus('2026-11-20', 100, 100, NOW)).toBe('Selesai')
  })
})

describe('getTicketStatus', () => {
  it('Akan Datang untuk hari ini dan seterusnya', () => {
    expect(getTicketStatus('2026-11-26', false, NOW)).toBe('Akan Datang')
    expect(getTicketStatus('2026-12-10', false, NOW)).toBe('Akan Datang')
  })

  it('Selesai setelah hari kegiatan lewat', () => {
    expect(getTicketStatus('2026-11-25', false, NOW)).toBe('Selesai')
  })

  it('Dibatalkan berlaku walau tanggalnya sudah lewat', () => {
    expect(getTicketStatus('2026-11-25', true, NOW)).toBe('Dibatalkan')
    expect(getTicketStatus('2026-12-10', true, NOW)).toBe('Dibatalkan')
  })
})

describe('makeBookingCode', () => {
  it('memakai format PREFIX-yymmdd-nnn', () => {
    expect(makeBookingCode('KJ', '2026-11-27', 4)).toBe('KJ-261127-004')
    expect(makeBookingCode('JB', '2027-01-02', 12)).toBe('JB-270102-012')
  })

  it('urutan di atas 999 tidak dipotong', () => {
    expect(makeBookingCode('KJ', '2026-11-27', 1234)).toBe('KJ-261127-1234')
  })
})

describe('buildKajian', () => {
  const seed = { ...(kajianSeeds[0] as KajianSeed), dateISO: '2026-11-30', registered: 10, quota: 12 }

  it('menurunkan tanggal tampilan, status, dan kelompok hari', () => {
    const kajian = buildKajian(seed, 0, NOW)

    expect(kajian.date).toBe('Senin, 30 November 2026')
    expect(kajian.status).toBe('Pendaftaran Dibuka')
    expect(kajian.dayGroup).toBe('minggu-ini')
    expect(kajian.registered).toBe(10)
  })

  it('tambahan peserta tidak melebihi kuota dan membuat status penuh', () => {
    const kajian = buildKajian(seed, 5, NOW)

    expect(kajian.registered).toBe(12)
    expect(kajian.status).toBe('Kuota Penuh')
  })
})

describe('buildJumatBerkah', () => {
  const seed = {
    ...(jumatBerkahSeeds[0] as JumatBerkahSeed),
    dateISO: '2026-11-27',
    claimed: 99,
    quota: 100,
  }

  it('kupon terakhir membuat status habis', () => {
    expect(buildJumatBerkah(seed, 0, NOW).status).toBe('Kupon Tersedia')
    expect(buildJumatBerkah(seed, 1, NOW).status).toBe('Kupon Habis')
    expect(buildJumatBerkah(seed, 5, NOW).claimed).toBe(100)
  })
})

describe('buildTicket', () => {
  const seed = { ...(ticketSeeds[0] as TicketSeed), dateISO: '2026-11-20', cancelled: false }

  it('tidak membawa properti cancelled ke tiket jadi', () => {
    expect('cancelled' in buildTicket(seed, NOW)).toBe(false)
  })

  it('status mengikuti tanggal dan pembatalan', () => {
    expect(buildTicket(seed, NOW).status).toBe('Selesai')
    expect(buildTicket({ ...seed, cancelled: true }, NOW).status).toBe('Dibatalkan')
    expect(buildTicket({ ...seed, dateISO: '2026-12-01' }, NOW).status).toBe('Akan Datang')
  })
})

describe('integritas data dummy', () => {
  it('id kegiatan dan tiket unik', () => {
    for (const list of [kajianSeeds, jumatBerkahSeeds, ticketSeeds]) {
      const ids = list.map((item) => item.id)

      expect(new Set(ids).size).toBe(ids.length)
    }
  })

  it('tanggal berformat ISO dan peserta tidak melebihi kuota', () => {
    for (const item of [...kajianSeeds, ...jumatBerkahSeeds]) {
      expect(item.dateISO).toMatch(/^\d{4}-\d{2}-\d{2}$/)
    }

    for (const kajian of kajianSeeds) expect(kajian.registered).toBeLessThanOrEqual(kajian.quota)
    for (const item of jumatBerkahSeeds) expect(item.claimed).toBeLessThanOrEqual(item.quota)
  })

  it('kode booking tiket unik', () => {
    const codes = ticketSeeds.map((ticket) => ticket.bookingCode)

    expect(new Set(codes).size).toBe(codes.length)
  })
})
