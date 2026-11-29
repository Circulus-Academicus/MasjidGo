export type Mosque = {
  id: number
  name: string
  address: string
  city: string
  /** Jarak dummy dalam kilometer. */
  distance: number
  /** Fasilitas utama yang ditonjolkan pada kartu. */
  facility: string
  facilities: string[]
  image: string
  description: string
  fullDescription: string
  verified: boolean
}

export type KajianDayGroup = 'hari-ini' | 'minggu-ini' | 'terdekat'

export type KajianStatus = 'Pendaftaran Dibuka' | 'Kuota Penuh' | 'Selesai'

export type Kajian = {
  id: number
  title: string
  summary: string
  description: string
  speaker: string
  speakerRole: string
  mosqueId: number
  mosque: string
  category: string
  /** Tanggal ISO (YYYY-MM-DD), sumber kebenaran untuk status. */
  dateISO: string
  /** Tanggal terformat untuk tampilan. */
  date: string
  time: string
  location: string
  city: string
  image: string
  registered: number
  quota: number
  isOnline: boolean
  status: KajianStatus
  dayGroup: KajianDayGroup
  verified: boolean
}

/** Data mentah kajian (tanpa field turunan seperti status). */
export type KajianSeed = Omit<Kajian, 'date' | 'status' | 'dayGroup'>

export type JumatBerkahStatus = 'Kupon Tersedia' | 'Kupon Habis' | 'Selesai'

export type JumatBerkah = {
  id: number
  title: string
  summary: string
  description: string
  mosqueId: number
  mosque: string
  /** Menu yang dibagikan, misalnya "Nasi ayam, lauk, dan buah". */
  menu: string
  dateISO: string
  date: string
  time: string
  location: string
  city: string
  image: string
  claimed: number
  quota: number
  status: JumatBerkahStatus
  verified: boolean
}

export type JumatBerkahSeed = Omit<JumatBerkah, 'date' | 'status'>

export type TicketStatus = 'Akan Datang' | 'Selesai' | 'Dibatalkan'

export type TicketCategory = 'Kajian' | 'Jumat Berkah'

export type Ticket = {
  id: number
  title: string
  subtitle: string
  mosque: string
  dateISO: string
  date: string
  time: string
  status: TicketStatus
  bookingCode: string
  category: TicketCategory
  location: string
  description: string
  /** ID kajian / Jumat Berkah asal tiket (bila ada di daftar kegiatan). */
  eventId?: number
  attendee?: { name: string; email?: string }
}

export type TicketSeed = Omit<Ticket, 'date' | 'status'> & { cancelled?: boolean }

export type Donation = {
  id: number
  title: string
  organizer: string
  description: string
  image: string
  collected: number
  target: number
  donors: number
  daysLeft: number
}

export type PrayerTime = {
  name: string
  time: string
}

export type JamaahProfile = {
  name: string
  email: string
  phone: string
  city: string
  joinedAt: string
  stats: {
    kajian: number
    tiket: number
    donasi: number
  }
}
