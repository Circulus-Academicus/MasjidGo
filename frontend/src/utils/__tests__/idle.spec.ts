import { describe, expect, it } from 'vitest'

import { getIdlePhase, getSecondsLeft, readIdleConfig } from '@/utils/idle'

describe('readIdleConfig', () => {
  it('memakai default 15 menit dan peringatan 60 detik bila env kosong', () => {
    expect(readIdleConfig({})).toEqual({ timeoutMs: 900_000, warningMs: 60_000 })
    expect(
      readIdleConfig({ VITE_IDLE_TIMEOUT_SECONDS: '', VITE_IDLE_WARNING_SECONDS: '' }),
    ).toEqual({
      timeoutMs: 900_000,
      warningMs: 60_000,
    })
  })

  it('membaca nilai demo dari env', () => {
    expect(
      readIdleConfig({ VITE_IDLE_TIMEOUT_SECONDS: '30', VITE_IDLE_WARNING_SECONDS: '10' }),
    ).toEqual({ timeoutMs: 30_000, warningMs: 10_000 })
  })

  it('nilai tidak valid atau negatif kembali ke default', () => {
    expect(
      readIdleConfig({ VITE_IDLE_TIMEOUT_SECONDS: 'abc', VITE_IDLE_WARNING_SECONDS: '-5' }),
    ).toEqual({ timeoutMs: 900_000, warningMs: 60_000 })
  })

  it('durasi peringatan tidak boleh melebihi batas idle', () => {
    expect(
      readIdleConfig({ VITE_IDLE_TIMEOUT_SECONDS: '20', VITE_IDLE_WARNING_SECONDS: '60' }),
    ).toEqual({ timeoutMs: 20_000, warningMs: 20_000 })
  })
})

describe('getIdlePhase (demo 30 detik, peringatan 10 detik)', () => {
  const config = { timeoutMs: 30_000, warningMs: 10_000 }

  it('aktif sebelum detik ke-20', () => {
    expect(getIdlePhase(0, config)).toBe('active')
    expect(getIdlePhase(19_999, config)).toBe('active')
  })

  it('peringatan muncul tepat di detik ke-20', () => {
    expect(getIdlePhase(20_000, config)).toBe('warning')
    expect(getIdlePhase(29_999, config)).toBe('warning')
  })

  it('sesi berakhir tepat di detik ke-30', () => {
    expect(getIdlePhase(30_000, config)).toBe('expired')
    expect(getIdlePhase(120_000, config)).toBe('expired')
  })
})

describe('getSecondsLeft', () => {
  const config = { timeoutMs: 30_000, warningMs: 10_000 }

  it('menghitung mundur dan dibulatkan ke atas', () => {
    expect(getSecondsLeft(20_000, config)).toBe(10)
    expect(getSecondsLeft(20_001, config)).toBe(10)
    expect(getSecondsLeft(29_100, config)).toBe(1)
  })

  it('tidak pernah negatif', () => {
    expect(getSecondsLeft(45_000, config)).toBe(0)
  })
})
