export interface IndonesiaCity {
  id: string
  name: string
  province: string
  lat: number
  lng: number
  /** Kata kunci tambahan untuk pencarian (mis. "Solo" untuk Surakarta). */
  keywords?: string[]
}

const EARTH_RADIUS_KM = 6371

export const FALLBACK_JAKARTA: IndonesiaCity = {
  id: 'jakarta',
  name: 'Jakarta',
  province: 'DKI Jakarta',
  lat: -6.2088,
  lng: 106.8456,
  keywords: ['dki', 'jakarta pusat'],
}

export const INDONESIAN_CITIES: IndonesiaCity[] = [
  FALLBACK_JAKARTA,
  {
    id: 'surakarta',
    name: 'Surakarta (Solo)',
    province: 'Jawa Tengah',
    lat: -7.5666,
    lng: 110.8166,
    keywords: ['solo', 'surakarta'],
  },
  {
    id: 'sukoharjo',
    name: 'Sukoharjo',
    province: 'Jawa Tengah',
    lat: -7.6815,
    lng: 110.8318,
  },
  {
    id: 'karanganyar',
    name: 'Karanganyar',
    province: 'Jawa Tengah',
    lat: -7.5964,
    lng: 110.9508,
  },
  {
    id: 'wonogiri',
    name: 'Wonogiri',
    province: 'Jawa Tengah',
    lat: -7.8142,
    lng: 110.9242,
  },
  {
    id: 'boyolali',
    name: 'Boyolali',
    province: 'Jawa Tengah',
    lat: -7.5319,
    lng: 110.5957,
  },
  {
    id: 'klaten',
    name: 'Klaten',
    province: 'Jawa Tengah',
    lat: -7.7058,
    lng: 110.6064,
  },
  {
    id: 'sragen',
    name: 'Sragen',
    province: 'Jawa Tengah',
    lat: -7.4275,
    lng: 111.0222,
  },
  {
    id: 'semarang',
    name: 'Semarang',
    province: 'Jawa Tengah',
    lat: -6.9667,
    lng: 110.4167,
  },
  {
    id: 'yogyakarta',
    name: 'Yogyakarta',
    province: 'DI Yogyakarta',
    lat: -7.7956,
    lng: 110.3695,
    keywords: ['jogja', 'jogjakarta'],
  },
  {
    id: 'sleman',
    name: 'Sleman',
    province: 'DI Yogyakarta',
    lat: -7.7156,
    lng: 110.3556,
  },
  {
    id: 'bantul',
    name: 'Bantul',
    province: 'DI Yogyakarta',
    lat: -7.8881,
    lng: 110.3289,
  },
  {
    id: 'magelang',
    name: 'Magelang',
    province: 'Jawa Tengah',
    lat: -7.4797,
    lng: 110.2177,
  },
  {
    id: 'purwokerto',
    name: 'Purwokerto',
    province: 'Jawa Tengah',
    lat: -7.4214,
    lng: 109.2344,
    keywords: ['banyumas'],
  },
  {
    id: 'tegal',
    name: 'Tegal',
    province: 'Jawa Tengah',
    lat: -6.8694,
    lng: 109.1402,
  },
  {
    id: 'pekalongan',
    name: 'Pekalongan',
    province: 'Jawa Tengah',
    lat: -6.8898,
    lng: 109.6746,
  },
  {
    id: 'bandung',
    name: 'Bandung',
    province: 'Jawa Barat',
    lat: -6.9175,
    lng: 107.6191,
  },
  {
    id: 'bogor',
    name: 'Bogor',
    province: 'Jawa Barat',
    lat: -6.5971,
    lng: 106.806,
  },
  {
    id: 'depok',
    name: 'Depok',
    province: 'Jawa Barat',
    lat: -6.4025,
    lng: 106.7942,
  },
  {
    id: 'tangerang',
    name: 'Tangerang',
    province: 'Banten',
    lat: -6.1783,
    lng: 106.6319,
  },
  {
    id: 'bekasi',
    name: 'Bekasi',
    province: 'Jawa Barat',
    lat: -6.2383,
    lng: 106.9756,
  },
  {
    id: 'cirebon',
    name: 'Cirebon',
    province: 'Jawa Barat',
    lat: -6.7063,
    lng: 108.557,
  },
  {
    id: 'surabaya',
    name: 'Surabaya',
    province: 'Jawa Timur',
    lat: -7.2575,
    lng: 112.7521,
  },
  {
    id: 'malang',
    name: 'Malang',
    province: 'Jawa Timur',
    lat: -7.9666,
    lng: 112.6326,
  },
  {
    id: 'sidoarjo',
    name: 'Sidoarjo',
    province: 'Jawa Timur',
    lat: -7.4478,
    lng: 112.7183,
  },
  {
    id: 'kediri',
    name: 'Kediri',
    province: 'Jawa Timur',
    lat: -7.848,
    lng: 112.0178,
  },
  {
    id: 'madiun',
    name: 'Madiun',
    province: 'Jawa Timur',
    lat: -7.6298,
    lng: 111.5239,
  },
  {
    id: 'denpasar',
    name: 'Denpasar',
    province: 'Bali',
    lat: -8.6705,
    lng: 115.2126,
    keywords: ['bali'],
  },
  {
    id: 'bandar-lampung',
    name: 'Bandar Lampung',
    province: 'Lampung',
    lat: -5.4292,
    lng: 105.261,
  },
  {
    id: 'palembang',
    name: 'Palembang',
    province: 'Sumatera Selatan',
    lat: -2.9761,
    lng: 104.7754,
  },
  {
    id: 'pekanbaru',
    name: 'Pekanbaru',
    province: 'Riau',
    lat: 0.5071,
    lng: 101.4478,
  },
  {
    id: 'padang',
    name: 'Padang',
    province: 'Sumatera Barat',
    lat: -0.9471,
    lng: 100.4172,
  },
  {
    id: 'medan',
    name: 'Medan',
    province: 'Sumatera Utara',
    lat: 3.5952,
    lng: 98.6722,
  },
  {
    id: 'banda-aceh',
    name: 'Banda Aceh',
    province: 'Aceh',
    lat: 5.5483,
    lng: 95.3238,
  },
  {
    id: 'pontianak',
    name: 'Pontianak',
    province: 'Kalimantan Barat',
    lat: -0.0263,
    lng: 109.3425,
  },
  {
    id: 'banjarmasin',
    name: 'Banjarmasin',
    province: 'Kalimantan Selatan',
    lat: -3.3186,
    lng: 114.5944,
  },
  {
    id: 'balikpapan',
    name: 'Balikpapan',
    province: 'Kalimantan Timur',
    lat: -1.2379,
    lng: 116.8529,
  },
  {
    id: 'samarinda',
    name: 'Samarinda',
    province: 'Kalimantan Timur',
    lat: -0.5022,
    lng: 117.1536,
  },
  {
    id: 'makassar',
    name: 'Makassar',
    province: 'Sulawesi Selatan',
    lat: -5.1477,
    lng: 119.4327,
  },
  {
    id: 'manado',
    name: 'Manado',
    province: 'Sulawesi Utara',
    lat: 1.4748,
    lng: 124.8421,
  },
  {
    id: 'mataram',
    name: 'Mataram',
    province: 'Nusa Tenggara Barat',
    lat: -8.5833,
    lng: 116.1167,
    keywords: ['lombok'],
  },
  {
    id: 'kupang',
    name: 'Kupang',
    province: 'Nusa Tenggara Timur',
    lat: -10.1772,
    lng: 123.607,
  },
  {
    id: 'ambon',
    name: 'Ambon',
    province: 'Maluku',
    lat: -3.6954,
    lng: 128.1814,
  },
  {
    id: 'jayapura',
    name: 'Jayapura',
    province: 'Papua',
    lat: -2.5916,
    lng: 140.669,
  },
]

function toRad(deg: number): number {
  return (deg * Math.PI) / 180
}

/** Hitung jarak garis lurus (km) antara dua koordinat menggunakan rumus Haversine. */
export function calculateDistanceKm(
  lat1: number,
  lng1: number,
  lat2: number,
  lng2: number,
): number {
  const dLat = toRad(lat2 - lat1)
  const dLng = toRad(lng2 - lng1)
  const rLat1 = toRad(lat1)
  const rLat2 = toRad(lat2)

  const a =
    Math.sin(dLat / 2) * Math.sin(dLat / 2) +
    Math.cos(rLat1) * Math.cos(rLat2) * Math.sin(dLng / 2) * Math.sin(dLng / 2)

  const c = 2 * Math.atan2(Math.sqrt(a), Math.sqrt(1 - a))
  return Math.round(EARTH_RADIUS_KM * c * 10) / 10
}

/** Cari kota Indonesia terdekat dari koordinat yang diberikan. */
export function findNearestCity(
  lat: number,
  lng: number,
): { city: IndonesiaCity; distanceKm: number } {
  let nearest = FALLBACK_JAKARTA
  let minDistance = calculateDistanceKm(lat, lng, nearest.lat, nearest.lng)

  for (const city of INDONESIAN_CITIES) {
    const distance = calculateDistanceKm(lat, lng, city.lat, city.lng)
    if (distance < minDistance) {
      minDistance = distance
      nearest = city
    }
  }

  return { city: nearest, distanceKm: minDistance }
}

function cleanCityLabel(raw: string): string {
  return raw
    .replace(/^(Kota|Kabupaten|Kab\.?)\s+/i, '')
    .trim()
}

/**
 * Reverse geocoding koordinat menjadi nama kota/kabupaten.
 * Menggunakan API BigDataCloud gratis, lalu Nominatim, dan fallback ke pemetaan kota terdekat.
 */
export async function reverseGeocodeCity(lat: number, lng: number): Promise<string> {
  const controller = new AbortController()
  const timer = setTimeout(() => controller.abort(), 4500)

  try {
    const response = await fetch(
      `https://api.bigdatacloud.net/data/reverse-geocode-client?latitude=${encodeURIComponent(lat)}&longitude=${encodeURIComponent(lng)}&localityLanguage=id`,
      { signal: controller.signal },
    )

    if (response.ok) {
      const data = (await response.json()) as {
        city?: string
        locality?: string
        principalSubdivision?: string
      }

      const candidate = data.city || data.locality || data.principalSubdivision
      if (candidate && candidate.trim()) {
        return cleanCityLabel(candidate)
      }
    }
  } catch {
    // Abaikan dan lanjut ke fallback berikutnya.
  } finally {
    clearTimeout(timer)
  }

  const nearest = findNearestCity(lat, lng)
  if (nearest.distanceKm <= 80) {
    return nearest.city.name
  }

  return `${lat.toFixed(2)}°, ${lng.toFixed(2)}°`
}
