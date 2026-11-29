import type { PrayerTime } from '@/types/jamaah'

const rupiahFormatter = new Intl.NumberFormat('id-ID', {
  style: 'currency',
  currency: 'IDR',
  maximumFractionDigits: 0,
})

const numberFormatter = new Intl.NumberFormat('id-ID')

const dateFormatter = new Intl.DateTimeFormat('id-ID', {
  weekday: 'long',
  day: 'numeric',
  month: 'long',
  year: 'numeric',
})

export function formatRupiah(value: number): string {
  return rupiahFormatter.format(value)
}

export function formatNumber(value: number): string {
  return numberFormatter.format(value)
}

export function formatDistance(value: number): string {
  return `${value.toLocaleString('id-ID', { maximumFractionDigits: 1 })} km`
}

export function clampPercent(value: number): number {
  return Math.min(Math.max(value, 0), 100)
}

export function progressPercent(collected: number, target: number): number {
  if (target <= 0) return 0

  return clampPercent((collected / target) * 100)
}

export function getInitials(name: string): string {
  return name
    .split(/\s+/)
    .filter(Boolean)
    .slice(0, 2)
    .map((part) => part.charAt(0).toUpperCase())
    .join('')
}

export function formatFullDate(date: Date = new Date()): string {
  return dateFormatter.format(date)
}

/** Mengubah "HH:mm" menjadi objek Date pada hari yang sama dengan `base`. */
export function parsePrayerTime(time: string, base: Date = new Date()): Date {
  const [hours, minutes] = time.split(':').map(Number)
  const result = new Date(base)

  result.setHours(hours ?? 0, minutes ?? 0, 0, 0)

  return result
}

export type PrayerState = {
  current: PrayerTime | null
  next: PrayerTime | null
  remainingMs: number
}

/**
 * Menghitung waktu salat berikutnya dari daftar jadwal.
 * Jika seluruh jadwal hari ini sudah lewat, target berpindah ke Subuh besok.
 */
export function getPrayerState(times: PrayerTime[], now: Date = new Date()): PrayerState {
  const schedule = times.map((prayer) => ({
    prayer,
    at: parsePrayerTime(prayer.time, now),
  }))

  const nextEntry = schedule.find((entry) => entry.at.getTime() > now.getTime())
  const lastPassed = [...schedule].reverse().find((entry) => entry.at.getTime() <= now.getTime())

  if (nextEntry) {
    return {
      current: lastPassed?.prayer ?? null,
      next: nextEntry.prayer,
      remainingMs: nextEntry.at.getTime() - now.getTime(),
    }
  }

  const first = schedule[0]

  if (!first) {
    return { current: lastPassed?.prayer ?? null, next: null, remainingMs: 0 }
  }

  const tomorrow = new Date(now)
  tomorrow.setDate(tomorrow.getDate() + 1)

  const target = parsePrayerTime(first.prayer.time, tomorrow)

  return {
    current: lastPassed?.prayer ?? null,
    next: first.prayer,
    remainingMs: target.getTime() - now.getTime(),
  }
}

export function formatCountdown(milliseconds: number): string {
  const totalSeconds = Math.max(Math.floor(milliseconds / 1000), 0)
  const hours = Math.floor(totalSeconds / 3600)
  const minutes = Math.floor((totalSeconds % 3600) / 60)
  const seconds = totalSeconds % 60

  return [hours, minutes, seconds].map((value) => String(value).padStart(2, '0')).join(':')
}

export function formatFileSize(bytes: number): string {
  if (bytes < 1024) return `${bytes} B`
  if (bytes < 1024 * 1024) return `${Math.round(bytes / 1024)} KB`

  return `${(bytes / (1024 * 1024)).toFixed(1)} MB`
}
