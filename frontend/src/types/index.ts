// Core domain types matching Backend models exactly

export type SystemRole = 'jamaah' | 'admin' | 'system'
export type MosqueStatus = 'pending' | 'verified' | 'suspended'
export type MemberRole = 'owner' | 'treasurer' | 'committee'
export type VerificationStatus = 'submitted' | 'approved' | 'rejected'
export type EventStatus = 'draft' | 'published' | 'closed'
export type ModerationStatus = 'ok' | 'flagged' | 'removed'
export type RegistrationStatus = 'registered' | 'checked_in' | 'canceled'
export type CampaignStatus = 'scheduled' | 'open' | 'closed'
export type ClaimStatus = 'claimed' | 'redeemed' | 'expired'
export type DonationCampaignStatus = 'active' | 'completed' | 'closed'
export type DonationChannel = 'qris' | 'ewallet'
export type DonationStatus = 'pending' | 'paid' | 'failed' | 'expired'
export type LedgerDirection = 'in' | 'out'
export type LedgerSource = 'tromol' | 'donation' | 'expense' | 'reversal'
export type DutyType = 'imam' | 'khotib' | 'muazin'
export type PrayerType = 'subuh' | 'dzuhur' | 'ashar' | 'maghrib' | 'isya' | 'jumat'
export type DutyStatus = 'scheduled' | 'confirmed' | 'swapped'
export type SwapStatus = 'pending' | 'approved' | 'rejected'
export type NotificationStatus = 'queued' | 'sent' | 'failed'

// User
export interface User {
  id: string
  phone: string
  email?: string
  name: string
  system_role: SystemRole
  email_verified_at?: string
  last_lat?: number
  last_lng?: number
  created_at: string
}

export interface AuthResponse {
  access_token: string
  refresh_token: string
  token_type: string
  expires_in: number
  user: User
}

// Mosque
export interface Mosque {
  id: string
  name: string
  slug: string
  address: string
  lat: number
  lng: number
  status: MosqueStatus
  qris_ref?: string
  created_at: string
  distance_meters?: number
}

export interface MosqueMember {
  id: string
  mosque_id: string
  user_id: string
  member_role: MemberRole
  created_at: string
  user?: User
  mosque?: Mosque
}

export interface MosqueVerification {
  id: string
  mosque_id: string
  sk_document_url: string
  dmi_number?: string
  status: VerificationStatus
  reviewed_by?: string
  review_note?: string
  reviewed_at?: string
  mosque?: Mosque
}

// Events
export interface EventItem {
  id: string
  mosque_id: string
  title: string
  speaker: string
  starts_at: string
  quota: number
  status: EventStatus
  moderation_status: ModerationStatus
  mosque?: Mosque
  registered_count?: number
  voucher_campaign?: VoucherCampaign
}

export interface EventRegistration {
  id: string
  event_id: string
  user_id: string
  status: RegistrationStatus
  checked_in_at?: string
  event?: EventItem
  user?: User
  qr_token?: string
}

export interface DynamicQRResponse {
  token: string
  window: number
  expires_in_sec: number
  refresh_interval: number
}

// Voucher (Jumat Berkah)
export interface VoucherCampaign {
  id: string
  mosque_id?: string
  event_id?: string | null
  title?: string
  sponsor_name?: string
  quota_total: number
  quota_claimed: number
  claim_opens_at: string
  status: CampaignStatus
  event?: EventItem
  mosque?: Mosque
}

export interface VoucherClaim {
  id: string
  campaign_id: string
  user_id: string
  status: ClaimStatus
  redeemed_by?: string
  redeemed_at?: string
  campaign?: VoucherCampaign
  user?: User
  qr_token?: string
}

export interface ClaimResponse {
  claim_id: string
  status: string
  message: string
}

// Donations
export interface DonationCampaign {
  id: string
  mosque_id: string
  title: string
  target_amount: number
  collected_amount: number
  status: DonationCampaignStatus
  mosque?: Mosque
}

export interface PaymentTransaction {
  id: string
  donation_id: string
  gateway_provider: string
  gateway_ref: string
  gross_amount: number
  fee_amount: number
  net_amount: number
}

export interface Donation {
  id: string
  campaign_id: string
  user_id?: string
  amount: number
  channel: DonationChannel
  status: DonationStatus
  idempotency_key: string
  created_at: string
  paid_at?: string
  campaign?: DonationCampaign
  user?: User
  transaction?: PaymentTransaction
}

export interface CreateDonationResponse {
  donation_id: string
  amount: number
  channel: DonationChannel
  status: DonationStatus
  qr_string?: string
  gateway_ref: string
}

// Ledger (Append-Only)
export interface LedgerEntry {
  id: string
  mosque_id: string
  direction: LedgerDirection
  source: LedgerSource
  amount: number
  donation_id?: string
  reverses_id?: string
  created_by: string
  entry_date: string
  note: string
  created_user?: User
}

export interface LedgerSummary {
  total_in: number
  total_out: number
  balance: number
}

export interface ExcelRowError {
  row: number
  column: string
  message: string
}

export interface ImportLedgerResponse {
  message: string
  total_imported: number
}

// Duty Rosters
export interface DutyRoster {
  id: string
  mosque_id: string
  user_id: string
  duty: DutyType
  prayer: PrayerType
  duty_date: string
  status: DutyStatus
  user?: User
  mosque?: Mosque
}

export interface DutySwap {
  id: string
  roster_id: string
  to_user_id: string
  status: SwapStatus
  roster?: DutyRoster
  to_user?: User
}

// Notifications
export interface NotificationPayload {
  title?: string
  message?: string
  action_url?: string
  event_title?: string
  mosque_name?: string
  duty_date?: string
  prayer?: string
  [key: string]: unknown
}

export interface NotificationItem {
  id: string
  user_id: string
  channel: string
  template: string
  status: NotificationStatus
  scheduled_at: string
  payload: NotificationPayload
  read_at?: string
}

// Webhooks
export interface WebhookEvent {
  id: string
  provider: string
  event_id: string
  payload_hash: string
  payload: Record<string, unknown>
  process_status: string
  received_at: string
}

// API Responses
export interface ApiResponse<T> {
  data: T
  meta?: {
    next_cursor?: string
    total?: number
  }
}

export interface ApiErrorDetail {
  code: string
  message: string
  details?: unknown
}

export interface ApiErrorResponse {
  error: ApiErrorDetail
}

export interface PrayerTimes {
  date: string
  coordinates: {
    lat: number
    lng: number
  }
  prayer_times: {
    imsak: string
    subuh: string
    terbit: string
    dhuha: string
    dzuhur: string
    ashar: string
    maghrib: string
    isya: string
  }
}

export interface QiblaResponse {
  qibla_degree: number
  compass: string
}

export interface DzikirItem {
  title: string
  arabic: string
  translation: string
  count: number
}

export interface HyperlocalFeed {
  nearby_mosques: Mosque[]
  nearby_events: EventItem[]
}
