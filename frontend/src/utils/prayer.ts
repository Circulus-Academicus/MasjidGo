import { Coordinates, CalculationMethod, PrayerTimes, Qibla, Prayer } from 'adhan'

export interface PrayerTimeItem {
  key: string
  name: string
  time: string // HH:mm
  dateObj: Date
  isPassed: boolean
}

export interface DayPrayerSchedule {
  date: string // YYYY-MM-DD
  dayLabel: string
  prayers: PrayerTimeItem[]
}

export interface NextPrayerInfo {
  name: string
  time: string
  remainingSeconds: number
  targetDate: Date
}

function formatHHMM(d: Date): string {
  const h = d.getHours().toString().padStart(2, '0')
  const m = d.getMinutes().toString().padStart(2, '0')
  return `${h}:${m}`
}

export function calculateDailyPrayerTimes(
  lat: number,
  lng: number,
  date: Date = new Date()
): DayPrayerSchedule {
  const coords = new Coordinates(lat, lng)
  const params = CalculationMethod.Singapore()
  // Adjust for Indonesian Kemenag: Fajr 20 deg, Isha 18 deg
  params.fajrAngle = 20
  params.ishaAngle = 18

  const pt = new PrayerTimes(coords, date, params)
  const now = new Date()

  const prayers: PrayerTimeItem[] = [
    { key: 'fajr', name: 'Subuh', time: formatHHMM(pt.fajr), dateObj: pt.fajr, isPassed: now > pt.fajr },
    { key: 'sunrise', name: 'Terbit', time: formatHHMM(pt.sunrise), dateObj: pt.sunrise, isPassed: now > pt.sunrise },
    { key: 'dhuhr', name: 'Dzuhur', time: formatHHMM(pt.dhuhr), dateObj: pt.dhuhr, isPassed: now > pt.dhuhr },
    { key: 'asr', name: 'Ashar', time: formatHHMM(pt.asr), dateObj: pt.asr, isPassed: now > pt.asr },
    { key: 'maghrib', name: 'Maghrib', time: formatHHMM(pt.maghrib), dateObj: pt.maghrib, isPassed: now > pt.maghrib },
    { key: 'isha', name: 'Isya', time: formatHHMM(pt.isha), dateObj: pt.isha, isPassed: now > pt.isha },
  ]

  const dateStr = date.toISOString().split('T')[0] || ''
  const dayLabel = new Intl.DateTimeFormat('id-ID', {
    weekday: 'long',
    day: 'numeric',
    month: 'short',
  }).format(date)

  return {
    date: dateStr,
    dayLabel,
    prayers,
  }
}

export function calculateWeeklyPrayerTimes(
  lat: number,
  lng: number,
  startDate: Date = new Date()
): DayPrayerSchedule[] {
  const result: DayPrayerSchedule[] = []
  for (let i = 0; i < 7; i++) {
    const d = new Date(startDate)
    d.setDate(d.getDate() + i)
    result.push(calculateDailyPrayerTimes(lat, lng, d))
  }
  return result
}

export function calculateNextPrayer(lat: number, lng: number): NextPrayerInfo {
  const coords = new Coordinates(lat, lng)
  const params = CalculationMethod.Singapore()
  params.fajrAngle = 20
  params.ishaAngle = 18

  const now = new Date()
  const ptToday = new PrayerTimes(coords, now, params)
  const nextPrayer = ptToday.nextPrayer()

  let targetDate: Date
  let name = ''

  if (nextPrayer === Prayer.Fajr) {
    name = 'Subuh'
    targetDate = ptToday.fajr
  } else if (nextPrayer === Prayer.Sunrise) {
    name = 'Terbit'
    targetDate = ptToday.sunrise
  } else if (nextPrayer === Prayer.Dhuhr) {
    name = 'Dzuhur'
    targetDate = ptToday.dhuhr
  } else if (nextPrayer === Prayer.Asr) {
    name = 'Ashar'
    targetDate = ptToday.asr
  } else if (nextPrayer === Prayer.Maghrib) {
    name = 'Maghrib'
    targetDate = ptToday.maghrib
  } else if (nextPrayer === Prayer.Isha) {
    name = 'Isya'
    targetDate = ptToday.isha
  } else {
    // Tomorrow Fajr
    const tomorrow = new Date(now)
    tomorrow.setDate(tomorrow.getDate() + 1)
    const ptTomorrow = new PrayerTimes(coords, tomorrow, params)
    name = 'Subuh'
    targetDate = ptTomorrow.fajr
  }

  const remainingSeconds = Math.max(0, Math.floor((targetDate.getTime() - now.getTime()) / 1000))

  return {
    name,
    time: formatHHMM(targetDate),
    remainingSeconds,
    targetDate,
  }
}

export function calculateQibla(lat: number, lng: number): number {
  const coords = new Coordinates(lat, lng)
  return Math.round(Qibla(coords) * 10) / 10
}
