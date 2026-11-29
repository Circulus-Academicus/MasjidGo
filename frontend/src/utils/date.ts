import { formatFullDate } from '@/utils/format'

const MS_PER_DAY = 86_400_000

/** "2026-11-27" → Date pada tengah malam waktu lokal. */
export function parseISODate(iso: string): Date {
  const [year, month, day] = iso.split('-').map(Number)

  return new Date(year ?? 1970, (month ?? 1) - 1, day ?? 1)
}

export function toISODate(date: Date): string {
  const year = date.getFullYear()
  const month = String(date.getMonth() + 1).padStart(2, '0')
  const day = String(date.getDate()).padStart(2, '0')

  return `${year}-${month}-${day}`
}

/** Tanggal ISO `days` hari dari `base` (boleh negatif). */
export function addDays(days: number, base: Date = new Date()): string {
  return toISODate(new Date(base.getFullYear(), base.getMonth(), base.getDate() + days))
}

/** Selisih hari kalender antara tanggal ISO dan hari ini (negatif = sudah lewat). */
export function diffInDays(iso: string, now: Date = new Date()): number {
  const today = new Date(now.getFullYear(), now.getMonth(), now.getDate())

  return Math.round((parseISODate(iso).getTime() - today.getTime()) / MS_PER_DAY)
}

/** Jumat terdekat (hari ini bila Jumat), digeser `weeks` pekan. */
export function fridayISO(weeks = 0, base: Date = new Date()): string {
  const untilFriday = (5 - base.getDay() + 7) % 7

  return addDays(untilFriday + weeks * 7, base)
}

/** "2026-11-27" → "Jumat, 27 November 2026". */
export function formatEventDate(iso: string): string {
  return formatFullDate(parseISODate(iso))
}

/** ISO datetime → "26 November 2026". */
export function formatSubmittedDate(iso: string): string {
  return new Intl.DateTimeFormat('id-ID', {
    day: 'numeric',
    month: 'long',
    year: 'numeric',
  }).format(new Date(iso))
}
