export type EntityId = number | string

export type Mosque = {
  id: EntityId
  name: string
  address: string
  city: string
  /** Jarak dalam kilometer; dihitung dari koordinat pengguna bila tersedia. */
  distance: number
  /** Fasilitas utama yang ditonjolkan pada kartu. */
  facility: string
  facilities: string[]
  image: string
  description: string
  fullDescription: string
  verified: boolean
  lat?: number
  lng?: number
  slug?: string
  status?: string
  qrisRef?: string
}

export type KajianDayGroup = 'hari-ini' | 'minggu-ini' | 'terdekat'

export type KajianStatus = 'Pendaftaran Dibuka' | 'Kuota Penuh' | 'Selesai'

export type Kajian = {
  id: EntityId
  title: string
  summary: string
  description: string
  speaker: string
  speakerRole: string
  mosqueId: EntityId
  mosque: string
  category: string
  /** Tanggal ISO (YYYY-MM-DD), sumber kebenaran untuk status. */
  dateISO: string
  /** Tanggal terformat untuk tampilan. */
  date: string
  time: string
  location: string
  city: string
  lat?: number
  lng?: number
  distance?: number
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
  id: EntityId
  title: string
  summary: string
  description: string
  mosqueId: EntityId
  mosque: string
  /** Menu yang dibagikan, misalnya "Nasi ayam, lauk, dan buah". */
  menu: string
  dateISO: string
  date: string
  time: string
  location: string
  city: string
  lat?: number
  lng?: number
  distance?: number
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
  id: EntityId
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
  /** ID kajian / event asal tiket (bila ada di daftar kegiatan). */
  eventId?: EntityId
  /** ID kampanye voucher untuk tiket Jumat Berkah. */
  campaignId?: EntityId
  attendee?: { name: string; email?: string }
  /** Token QR dinamis dari backend; diperbarui saat detail tiket dibuka. */
  qrToken?: string
  qrExpiresInSec?: number
  qrRefreshInterval?: number
  checkedInAt?: string
  /** Sumber tiket: pendaftaran kegiatan atau klaim kupon voucher. */
  source?: 'event' | 'voucher'
}

export type TicketSeed = Omit<Ticket, 'date' | 'status'> & { cancelled?: boolean }

export type Donation = {
  id: EntityId
  mosqueId?: EntityId
  title: string
  organizer: string
  description: string
  image: string
  collected: number
  target: number
  donors: number
  daysLeft: number
  status?: string
}

export type PrayerTime = {
  name: string
  time: string
}

export type JamaahMosqueMembership = {
  id: EntityId
  name: string
  role: 'owner' | 'treasurer' | 'committee'
}

export type JamaahProfile = {
  id?: string
  name: string
  email: string
  phone: string
  city: string
  joinedAt: string
  /** Foto profil (URL dari backend atau data URL sementara di perangkat). */
  avatarUrl?: string
  lastLat?: number | null
  lastLng?: number | null
  systemRole?: 'jamaah' | 'admin' | 'system'
  mosques?: JamaahMosqueMembership[]
  stats: {
    kajian: number
    tiket: number
    donasi: number
  }
}
