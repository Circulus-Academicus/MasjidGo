import type {
  JumatBerkah,
  JumatBerkahSeed,
  JumatBerkahStatus,
  Kajian,
  KajianDayGroup,
  KajianSeed,
  KajianStatus,
  Ticket,
  TicketSeed,
  TicketStatus,
} from '@/types/jamaah'
import { diffInDays, formatEventDate } from '@/utils/date'

/**
 * Status kegiatan dihitung dari tanggal, bukan ditulis manual,
 * sehingga data dummy tetap benar kapan pun aplikasi dibuka.
 */
export function getDayGroup(dateISO: string, now: Date = new Date()): KajianDayGroup {
  const diff = diffInDays(dateISO, now)

  if (diff <= 0) return 'hari-ini'
  if (diff <= 6) return 'minggu-ini'

  return 'terdekat'
}

export function getKajianStatus(
  dateISO: string,
  registered: number,
  quota: number,
  now: Date = new Date(),
): KajianStatus {
  if (diffInDays(dateISO, now) < 0) return 'Selesai'
  if (registered >= quota) return 'Kuota Penuh'

  return 'Pendaftaran Dibuka'
}

export function getJumatBerkahStatus(
  dateISO: string,
  claimed: number,
  quota: number,
  now: Date = new Date(),
): JumatBerkahStatus {
  if (diffInDays(dateISO, now) < 0) return 'Selesai'
  if (claimed >= quota) return 'Kupon Habis'

  return 'Kupon Tersedia'
}

/** Tiket dianggap selesai setelah hari kegiatan lewat. */
export function getTicketStatus(
  dateISO: string,
  cancelled = false,
  now: Date = new Date(),
): TicketStatus {
  if (cancelled) return 'Dibatalkan'

  return diffInDays(dateISO, now) < 0 ? 'Selesai' : 'Akan Datang'
}

/** `extra` = tambahan peserta dari aksi pengguna pada sesi ini. */
export function buildKajian(seed: KajianSeed, extra = 0, now: Date = new Date()): Kajian {
  const registered = Math.min(seed.registered + extra, seed.quota)

  return {
    ...seed,
    registered,
    date: formatEventDate(seed.dateISO),
    status: getKajianStatus(seed.dateISO, registered, seed.quota, now),
    dayGroup: getDayGroup(seed.dateISO, now),
  }
}

export function buildJumatBerkah(
  seed: JumatBerkahSeed,
  extra = 0,
  now: Date = new Date(),
): JumatBerkah {
  const claimed = Math.min(seed.claimed + extra, seed.quota)

  return {
    ...seed,
    claimed,
    date: formatEventDate(seed.dateISO),
    status: getJumatBerkahStatus(seed.dateISO, claimed, seed.quota, now),
  }
}

export function buildTicket(seed: TicketSeed, now: Date = new Date()): Ticket {
  const { cancelled, ...ticket } = seed

  return {
    ...ticket,
    date: formatEventDate(seed.dateISO),
    status: getTicketStatus(seed.dateISO, cancelled, now),
  }
}

/** Contoh: KJ-261127-004. Format final akan ditentukan backend. */
export function makeBookingCode(prefix: 'KJ' | 'JB', dateISO: string, sequence: number): string {
  const compactDate = dateISO.slice(2).replace(/-/g, '')

  return `${prefix}-${compactDate}-${String(sequence).padStart(3, '0')}`
}
