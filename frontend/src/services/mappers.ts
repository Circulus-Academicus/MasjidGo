import type {
  ApiDonationCampaign,
  ApiEvent,
  ApiEventRegistration,
  ApiMosque,
  ApiMosqueMember,
  ApiNotification,
  ApiUser,
  ApiVoucherCampaign,
  ApiVoucherClaim,
} from '@/services/apiTypes'
import type {
  Donation,
  JamaahMosqueMembership,
  JamaahProfile,
  JumatBerkahSeed,
  KajianSeed,
  Mosque,
  TicketSeed,
} from '@/types/jamaah'
import type { AppNotification } from '@/types/notification'
import { formatSubmittedDate, toISODate } from '@/utils/date'

const JAKARTA_TIME_ZONE = 'Asia/Jakarta'

const MOSQUE_IMAGES = [
  'https://images.unsplash.com/photo-1584551246679-0daf3d275d0f?auto=format&fit=crop&w=1200&q=80',
  'https://images.unsplash.com/photo-1574246604907-db69e30ddb97?auto=format&fit=crop&w=1200&q=80',
  'https://images.unsplash.com/photo-1519817650390-64a93db51149?auto=format&fit=crop&w=1200&q=80',
  'https://images.unsplash.com/photo-1591604129939-f1efa4d9f7fa?auto=format&fit=crop&w=1200&q=80',
] as const

const DONATION_IMAGES = [
  'https://images.unsplash.com/photo-1601142634808-38923eb7c560?auto=format&fit=crop&w=1200&q=80',
  'https://images.unsplash.com/photo-1593113598332-cd288d649433?auto=format&fit=crop&w=1200&q=80',
  'https://images.unsplash.com/photo-1469571486292-0ba58a3f068b?auto=format&fit=crop&w=1200&q=80',
] as const

function pickImage(images: readonly string[], key: string): string {
  let hash = 0
  for (const char of key) hash = (hash * 31 + char.charCodeAt(0)) >>> 0

  return images[hash % images.length] ?? images[0] ?? ''
}

/** Bagian tanggal (YYYY-MM-DD) pada zona waktu Jakarta. */
export function jakartaDateISO(value: string | Date): string {
  const date = typeof value === 'string' ? new Date(value) : value
  if (Number.isNaN(date.getTime())) return toISODate(new Date())

  const parts = new Intl.DateTimeFormat('en-CA', {
    timeZone: JAKARTA_TIME_ZONE,
    year: 'numeric',
    month: '2-digit',
    day: '2-digit',
  }).formatToParts(date)

  const get = (type: string) => parts.find((part) => part.type === type)?.value ?? ''
  const year = get('year')
  const month = get('month')
  const day = get('day')

  return year && month && day ? `${year}-${month}-${day}` : toISODate(date)
}

/** Jam "HH.mm" pada zona waktu Jakarta (format yang dipakai UI). */
export function jakartaTime(value: string | Date): string {
  const date = typeof value === 'string' ? new Date(value) : value
  if (Number.isNaN(date.getTime())) return ''

  return new Intl.DateTimeFormat('id-ID', {
    timeZone: JAKARTA_TIME_ZONE,
    hour: '2-digit',
    minute: '2-digit',
    hour12: false,
  })
    .format(date)
    .replace(':', '.')
}

/** "2 jam lalu", "Kemarin", atau tanggal singkat untuk notifikasi. */
export function relativeTimeLabel(value: string): string {
  const date = new Date(value)
  if (Number.isNaN(date.getTime())) return ''

  const diffMs = Date.now() - date.getTime()
  const minutes = Math.round(diffMs / 60_000)

  if (minutes < 1) return 'Baru saja'
  if (minutes < 60) return `${minutes} menit lalu`

  const hours = Math.round(minutes / 60)
  if (hours < 24) return `${hours} jam lalu`

  const days = Math.round(hours / 24)
  if (days === 1) return 'Kemarin'
  if (days < 7) return `${days} hari lalu`

  return formatSubmittedDate(value)
}

/** Alamat backend belum punya field kota; ambil segmen terakhir alamat. */
export function cityFromAddress(address: string): string {
  const parts = address
    .split(',')
    .map((part) => part.trim())
    .filter(Boolean)

  return parts.at(-1) ?? address
}

function mapSystemRole(role: string | undefined): JamaahProfile['systemRole'] {
  const normalized = role?.trim().toLowerCase()
  if (normalized === 'admin' || normalized === 'system' || normalized === 'jamaah') {
    return normalized
  }

  return 'jamaah'
}

function mapMemberRole(role: string | undefined): JamaahMosqueMembership['role'] {
  const normalized = role?.trim().toLowerCase()
  if (normalized === 'owner' || normalized === 'treasurer' || normalized === 'committee') {
    return normalized
  }

  return 'committee'
}

export function mapApiMosqueMembers(
  members: ApiMosqueMember[] | null | undefined,
): JamaahMosqueMembership[] {
  return (members ?? []).map((member) => ({
    id: member.mosque?.id ?? member.mosque_id,
    name: member.mosque?.name ?? 'Masjid',
    role: mapMemberRole(member.member_role),
  }))
}

export function mapApiUser(user: ApiUser): JamaahProfile {
  const joinedAt = new Intl.DateTimeFormat('id-ID', {
    timeZone: JAKARTA_TIME_ZONE,
    month: 'long',
    year: 'numeric',
  }).format(new Date(user.created_at))

  return {
    id: user.id,
    name: user.name,
    email: user.email ?? '',
    phone: user.phone,
    city: '',
    joinedAt,
    avatarUrl: user.avatar_url ?? undefined,
    lastLat: user.last_lat ?? null,
    lastLng: user.last_lng ?? null,
    systemRole: mapSystemRole(user.system_role),
    stats: { kajian: 0, tiket: 0, donasi: 0 },
  }
}

export function mapApiMosque(mosque: ApiMosque): Mosque {
  const city = cityFromAddress(mosque.address)
  const verified = mosque.status === 'verified'
  const description = `Masjid ${mosque.name} di ${mosque.address}.`
  const customCover = mosque.cover_image_url?.trim()

  return {
    id: mosque.id,
    name: mosque.name,
    address: mosque.address,
    city,
    distance:
      typeof mosque.distance_meters === 'number' ? mosque.distance_meters / 1000 : 0,
    facility: verified ? 'Masjid terverifikasi' : 'Masjid terdaftar',
    facilities: verified
      ? ['Terverifikasi MasjidGo', 'Informasi kegiatan', 'Program donasi']
      : ['Informasi kegiatan'],
    image: customCover || pickImage(MOSQUE_IMAGES, mosque.id),
    description,
    fullDescription: description,
    verified,
    lat: mosque.lat,
    lng: mosque.lng,
    slug: mosque.slug,
    status: mosque.status,
  }
}

export function mapApiEventToKajianSeed(event: ApiEvent): KajianSeed {
  const mosque = event.mosque
  const dateISO = jakartaDateISO(event.starts_at)
  const time = jakartaTime(event.starts_at)

  return {
    id: event.id,
    title: event.title,
    summary: `Kajian bersama ${event.speaker}.`,
    description: `Kajian “${event.title}” bersama ${event.speaker} di ${
      mosque?.name ?? 'masjid penyelenggara'
    }.`,
    speaker: event.speaker,
    speakerRole: 'Pengisi kajian',
    mosqueId: event.mosque_id,
    mosque: mosque?.name ?? 'Masjid',
    category: 'Kajian',
    dateISO,
    time: time ? `${time} WIB` : 'Waktu menyusul',
    location: mosque?.address ?? 'Lokasi menyusul',
    city: mosque ? cityFromAddress(mosque.address) : '',
    lat: typeof mosque?.lat === 'number' ? mosque.lat : undefined,
    lng: typeof mosque?.lng === 'number' ? mosque.lng : undefined,
    image: pickImage(MOSQUE_IMAGES, event.id),
    registered: event.registered_count ?? 0,
    quota: event.quota,
    isOnline: false,
    verified: mosque?.status === 'verified',
  }
}

export function mapApiVoucherCampaignToJumatSeed(
  campaign: ApiVoucherCampaign,
): JumatBerkahSeed {
  const event = campaign.event
  const mosque = campaign.mosque ?? event?.mosque ?? null
  const startsAt = event?.starts_at ?? campaign.claim_opens_at
  const dateISO = jakartaDateISO(startsAt)
  const time = jakartaTime(startsAt)

  return {
    id: campaign.id,
    title: campaign.title || 'Jumat Berkah',
    summary: campaign.sponsor_name
      ? `Dipersembahkan oleh ${campaign.sponsor_name}.`
      : 'Berbagi paket makanan untuk jamaah.',
    description:
      event?.title ??
      `Kupon ${campaign.title}. Ambil kupon lewat aplikasi lalu tunjukkan QR kepada panitia.`,
    mosqueId: campaign.mosque_id,
    mosque: mosque?.name ?? 'Masjid',
    menu: campaign.sponsor_name
      ? `Paket dari ${campaign.sponsor_name}`
      : 'Paket makanan Jumat Berkah',
    dateISO,
    time: time ? `${time} WIB` : 'Waktu menyusul',
    location: mosque?.address ?? 'Lokasi menyusul',
    city: mosque ? cityFromAddress(mosque.address) : '',
    lat: typeof mosque?.lat === 'number' ? mosque.lat : undefined,
    lng: typeof mosque?.lng === 'number' ? mosque.lng : undefined,
    image: pickImage(MOSQUE_IMAGES, campaign.id),
    claimed: campaign.quota_claimed,
    quota: campaign.quota_total,
    verified: mosque?.status === 'verified',
  }
}

function makeTicketCode(prefix: 'KJ' | 'JB', dateISO: string, id: string): string {
  return `${prefix}-${dateISO.replace(/-/g, '').slice(2)}-${id.replace(/-/g, '').slice(0, 4).toUpperCase()}`
}

export function mapEventRegistrationToTicketSeed(
  registration: ApiEventRegistration,
): TicketSeed | null {
  const event = registration.event
  if (!event) return null

  const dateISO = jakartaDateISO(event.starts_at)
  const time = jakartaTime(event.starts_at)
  const mosque = event.mosque
  const isVoucherEvent = Boolean(event.voucher_campaign)

  return {
    id: registration.id,
    title: event.title,
    subtitle: isVoucherEvent ? 'Jumat Berkah' : 'Kajian',
    mosque: mosque?.name ?? 'Masjid',
    dateISO,
    time: time ? `${time} WIB` : 'Waktu menyusul',
    bookingCode: makeTicketCode(isVoucherEvent ? 'JB' : 'KJ', dateISO, registration.id),
    category: isVoucherEvent ? 'Jumat Berkah' : 'Kajian',
    eventId: event.id,
    location: mosque?.address ?? 'Lokasi menyusul',
    description: `Kegiatan “${event.title}” bersama ${event.speaker}.`,
    attendee: undefined,
    qrToken: registration.qr_token,
    checkedInAt: registration.checked_in_at ?? undefined,
    source: 'event',
    cancelled: registration.status === 'canceled',
  }
}

export function mapVoucherClaimToTicketSeed(claim: ApiVoucherClaim): TicketSeed | null {
  const campaign = claim.campaign
  if (!campaign) return null

  const event = campaign.event
  const mosque = campaign.mosque ?? event?.mosque ?? null
  const startsAt = event?.starts_at ?? campaign.claim_opens_at
  const dateISO = jakartaDateISO(startsAt)
  const time = jakartaTime(startsAt)

  return {
    id: claim.id,
    title: campaign.title || 'Kupon Jumat Berkah',
    subtitle: 'Sedekah Makanan Jamaah',
    mosque: mosque?.name ?? 'Masjid',
    dateISO,
    time: time ? `${time} WIB` : 'Waktu menyusul',
    bookingCode: makeTicketCode('JB', dateISO, claim.id),
    category: 'Jumat Berkah',
    eventId: campaign.event_id ?? undefined,
    campaignId: campaign.id,
    location: mosque?.address ?? 'Lokasi menyusul',
    description: `Kupon ${campaign.title}. Tunjukkan QR kepada panitia saat pengambilan.`,
    qrToken: claim.qr_token,
    checkedInAt: claim.redeemed_at ?? undefined,
    source: 'voucher',
    cancelled: claim.status === 'expired',
  }
}

export function mapDonationCampaign(campaign: ApiDonationCampaign): Donation {
  const mosqueName = campaign.mosque?.name
  const customCover = campaign.cover_image_url?.trim()

  return {
    id: campaign.id,
    title: campaign.title,
    organizer: mosqueName ? `Takmir ${mosqueName}` : 'Takmir masjid',
    description: `Program donasi “${campaign.title}”${
      mosqueName ? ` di ${mosqueName}` : ''
    }. Salurkan donasi terbaikmu untuk mendukung program masjid.`,
    image: customCover || pickImage(DONATION_IMAGES, campaign.id),
    collected: campaign.collected_amount,
    target: campaign.target_amount,
    donors: 0,
    daysLeft: campaign.status === 'active' ? 30 : 0,
    mosqueId: campaign.mosque_id,
    status: campaign.status,
  }
}

const NOTIFICATION_ICONS = ['bell', 'calendar', 'ticket', 'wallet', 'mosque'] as const

export function mapNotification(notification: ApiNotification): AppNotification {
  const payload = notification.payload ?? {}
  const title =
    (typeof payload.title === 'string' && payload.title) ||
    notification.template.replace(/_/g, ' ') ||
    'Notifikasi'
  const message =
    (typeof payload.message === 'string' && payload.message) ||
    (typeof payload.body === 'string' && payload.body) ||
    'Ada pembaruan baru untuk akunmu.'

  let icon: AppNotification['icon'] = 'bell'
  if (notification.template.includes('event') || notification.template.includes('ticket')) {
    icon = 'ticket'
  } else if (notification.template.includes('donation')) {
    icon = 'wallet'
  } else if (notification.template.includes('duty') || notification.template.includes('reminder')) {
    icon = 'calendar'
  } else if (notification.template.includes('mosque')) {
    icon = 'mosque'
  }

  return {
    id: notification.id,
    title,
    message,
    time: relativeTimeLabel(notification.scheduled_at),
    icon: NOTIFICATION_ICONS.includes(icon as (typeof NOTIFICATION_ICONS)[number]) ? icon : 'bell',
    unread: notification.read_at === null || notification.read_at === undefined,
  }
}
