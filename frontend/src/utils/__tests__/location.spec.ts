import { afterEach, describe, expect, it, vi } from 'vitest'

import {
  calculateDistanceKm,
  findNearestCity,
  INDONESIAN_CITIES,
  reverseGeocodeCity,
} from '@/utils/location'

describe('location utilities', () => {
  afterEach(() => {
    vi.unstubAllGlobals()
  })

  it('menyertakan daftar kota utama Indonesia yang dibutuhkan', () => {
    const ids = new Set(INDONESIAN_CITIES.map((city) => city.id))
    for (const requiredId of [
      'jakarta',
      'surakarta',
      'wonogiri',
      'sukoharjo',
      'karanganyar',
      'semarang',
      'yogyakarta',
      'bandung',
      'surabaya',
    ]) {
      expect(ids.has(requiredId)).toBe(true)
    }
  })

  it('menghitung jarak Haversine dengan akurat', () => {
    expect(calculateDistanceKm(-7.5666, 110.8166, -7.5666, 110.8166)).toBe(0)

    const jakartaToSolo = calculateDistanceKm(-6.2088, 106.8456, -7.5666, 110.8166)
    expect(jakartaToSolo).toBeGreaterThan(450)
    expect(jakartaToSolo).toBeLessThan(480)

    const soloToSukoharjo = calculateDistanceKm(-7.5666, 110.8166, -7.6815, 110.8318)
    expect(soloToSukoharjo).toBeGreaterThan(10)
    expect(soloToSukoharjo).toBeLessThan(16)
  })

  it('menemukan kota terdekat dari koordinat', () => {
    const nearSolo = findNearestCity(-7.57, 110.82)
    expect(nearSolo.city.id).toBe('surakarta')

    const nearWonogiri = findNearestCity(-7.81, 110.92)
    expect(nearWonogiri.city.id).toBe('wonogiri')
  })

  it('reverseGeocodeCity membersihkan prefiks Kota/Kabupaten dari API', async () => {
    vi.stubGlobal(
      'fetch',
      vi.fn().mockResolvedValue({
        ok: true,
        json: async () => ({ city: 'Kota Surakarta' }),
      }),
    )

    const name = await reverseGeocodeCity(-7.5666, 110.8166)
    expect(name).toBe('Surakarta')
  })

  it('reverseGeocodeCity jatuh ke kota terdekat saat API gagal', async () => {
    vi.stubGlobal('fetch', vi.fn().mockRejectedValue(new Error('network error')))

    const name = await reverseGeocodeCity(-7.68, 110.83)
    expect(name).toBe('Sukoharjo')
  })
})
