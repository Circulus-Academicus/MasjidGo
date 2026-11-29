import { describe, expect, it } from 'vitest'

import {
  CITY_PRESETS,
  calculateKaabahDistanceKm,
  calculateQiblaBearing,
  headingFromOrientation,
} from '@/utils/qibla'

function city(id: string) {
  const found = CITY_PRESETS.find((preset) => preset.id === id)

  if (!found) throw new Error(`Kota ${id} tidak ada di CITY_PRESETS`)

  return found
}

describe('calculateQiblaBearing', () => {
  it('Jakarta sekitar 295° (barat laut)', () => {
    const { lat, lng } = city('jakarta')

    expect(calculateQiblaBearing(lat, lng)).toBeCloseTo(295.15, 1)
  })

  it('Surakarta sekitar 294,5°', () => {
    const { lat, lng } = city('surakarta')

    expect(calculateQiblaBearing(lat, lng)).toBeCloseTo(294.55, 1)
  })

  it('semua kota di Jawa mengarah barat-barat laut', () => {
    for (const { lat, lng } of CITY_PRESETS) {
      const bearing = calculateQiblaBearing(lat, lng)

      expect(bearing).toBeGreaterThan(290)
      expect(bearing).toBeLessThan(300)
    }
  })

  it('tepat di selatan Ka\u2019bah, arahnya utara (0°)', () => {
    expect(calculateQiblaBearing(-10, 39.826206)).toBeCloseTo(0, 5)
  })

  it('dari barat Ka\u2019bah, arahnya ke timur', () => {
    const bearing = calculateQiblaBearing(21.422487, 10)

    expect(bearing).toBeGreaterThan(80)
    expect(bearing).toBeLessThan(90)
  })

  it('hasil selalu di rentang 0-360', () => {
    for (const [lat, lng] of [[0, 0], [-33, 151], [51, -0.1], [35, 139]] as const) {
      const bearing = calculateQiblaBearing(lat, lng)

      expect(bearing).toBeGreaterThanOrEqual(0)
      expect(bearing).toBeLessThan(360)
    }
  })
})

describe('calculateKaabahDistanceKm', () => {
  it('jarak Jakarta dan Surakarta ke Ka\u2019bah', () => {
    expect(calculateKaabahDistanceKm(city('jakarta').lat, city('jakarta').lng)).toBe(7920)
    expect(calculateKaabahDistanceKm(city('surakarta').lat, city('surakarta').lng)).toBe(8381)
  })

  it('nol di titik Ka\u2019bah', () => {
    expect(calculateKaabahDistanceKm(21.422487, 39.826206)).toBe(0)
  })
})

describe('headingFromOrientation', () => {
  it('memakai webkitCompassHeading (Safari iOS) bila ada', () => {
    expect(headingFromOrientation({ webkitCompassHeading: 90 })).toBe(90)
    expect(headingFromOrientation({ webkitCompassHeading: -10 })).toBe(350)
    expect(headingFromOrientation({ webkitCompassHeading: 370 })).toBe(10)
  })

  it('mengubah alpha absolut menjadi arah kompas', () => {
    expect(headingFromOrientation({ absolute: true, alpha: 90 })).toBe(270)
    expect(headingFromOrientation({ absolute: true, alpha: 0 })).toBe(0)
  })

  it('mengabaikan alpha bila sensor tidak absolut', () => {
    expect(headingFromOrientation({ absolute: false, alpha: 90 })).toBeNull()
  })

  it('null bila pembacaan belum lengkap atau tidak valid', () => {
    expect(headingFromOrientation({})).toBeNull()
    expect(headingFromOrientation({ absolute: true, alpha: null })).toBeNull()
    expect(headingFromOrientation({ webkitCompassHeading: Number.NaN })).toBeNull()
  })
})
