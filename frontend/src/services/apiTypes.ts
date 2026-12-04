/**
 * Bentuk respons mentah dari backend MasjidGo (`/api/v1`).
 * Nama field mengikuti JSON backend (snake_case) agar mudah dicocokkan.
 */

export interface ApiUser {
  id: string
  phone: string
  email?: string | null
  name: string
  system_role: string
  status: string
  email_verified_at?: string | null
  last_lat?: number | null
  last_lng?: number | null
  /** Belum dikirim backend saat ini; disiapkan untuk endpoint foto profil. */
  avatar_url?: string | null
  created_at: string
}

export interface ApiAuthResponse {
  access_token: string
  refresh_token: string
  token_type: string
  expires_in: number
  user: ApiUser
}

export interface ApiRegisterResponse {
  message: string
  email: string
  user_id: string
  dev_token?: string
}

export interface ApiMessageResponse {
  message: string
  dev_token?: string
}

export interface ApiMosque {
  id: string
  name: string
  slug: string
  address: string
  lat: number
  lng: number
  status: string
  qris_ref?: string | null
  cover_image_url?: string | null
  created_at: string
  /** Hanya ada bila daftar diminta dengan koordinat pengguna. */
  distance_meters?: number | null
}

export interface ApiMosqueMember {
  id: string
  mosque_id: string
  user_id: string
  member_role: string
  created_at: string
  user?: ApiUser | null
  mosque?: ApiMosque | null
}

export interface ApiVoucherCampaign {
  id: string
  mosque_id: string
  event_id?: string | null
  title: string
  sponsor_name?: string | null
  quota_total: number
  quota_claimed: number
  claim_opens_at: string
  status: 'scheduled' | 'open' | 'closed' | string
  event?: ApiEvent | null
  mosque?: ApiMosque | null
}

export interface ApiEvent {
  id: string
  mosque_id: string
  title: string
  speaker: string
  starts_at: string
  quota: number
  status: string
  moderation_status: string
  mosque?: ApiMosque | null
  registered_count?: number
  voucher_campaign?: ApiVoucherCampaign | null
}

export interface ApiEventRegistration {
  id: string
  event_id: string
  user_id: string
  status: 'registered' | 'checked_in' | 'canceled' | string
  checked_in_at?: string | null
  event?: ApiEvent | null
  user?: ApiUser | null
  qr_token?: string
}

export interface ApiVoucherClaim {
  id: string
  campaign_id: string
  user_id: string
  status: 'claimed' | 'redeemed' | 'expired' | string
  redeemed_by?: string | null
  redeemed_at?: string | null
  campaign?: ApiVoucherCampaign | null
  user?: ApiUser | null
  qr_token?: string
}

export interface ApiDynamicQr {
  token: string
  window: number
  expires_in_sec: number
  refresh_interval: number
}

export interface ApiDonationCampaign {
  id: string
  mosque_id: string
  title: string
  target_amount: number
  collected_amount: number
  status: 'active' | 'completed' | 'closed' | string
  cover_image_url?: string | null
  mosque?: ApiMosque | null
}

export interface ApiDonation {
  id: string
  campaign_id: string
  user_id?: string | null
  amount: number
  channel: string
  status: string
  idempotency_key: string
  created_at: string
  paid_at?: string | null
  campaign?: ApiDonationCampaign | null
  transaction?: {
    id: string
    gateway_provider: string
    gateway_ref: string
    gross_amount: number
    fee_amount: number
    net_amount: number
  } | null
}

export interface ApiCreateDonationResponse {
  donation_id: string
  amount: number
  channel: string
  status: string
  qr_string?: string | null
  gateway_ref: string
}

export interface ApiNotification {
  id: string
  user_id: string
  channel: string
  template: string
  status: string
  scheduled_at: string
  payload?: {
    title?: string
    message?: string
    body?: string
    icon?: string
    [key: string]: unknown
  } | null
  read_at?: string | null
}

export interface ApiNotificationList {
  notifications: ApiNotification[] | null
  unread_count: number
}

export interface ApiPrayerTimes {
  date: string
  coordinates: { lat: number; lng: number }
  prayer_times: {
    imsak?: string
    subuh?: string
    terbit?: string
    dhuha?: string
    dzuhur?: string
    ashar?: string
    maghrib?: string
    isya?: string
  }
}

export interface ApiQibla {
  qibla_degree: number
  compass: string
}

export interface ApiDzikir {
  slot: string
  items: Array<{
    title: string
    arabic: string
    translation: string
    count: number
  }>
}

export interface ApiUploadResponse {
  path: string
  url: string
  file_name: string
}

export interface ApiLedgerEntry {
  id: string
  mosque_id: string
  direction: 'in' | 'out' | string
  source: 'tromol' | 'donation' | 'expense' | 'reversal' | string
  amount: number
  donation_id?: string | null
  reverses_id?: string | null
  created_by: string
  entry_date: string
  note: string
  created_user?: ApiUser | null
}

export interface ApiLedgerSummary {
  total_in: number
  total_out: number
  balance: number
}

export interface ApiLedgerResponse {
  entries: ApiLedgerEntry[] | null
  summary: ApiLedgerSummary | null
}

export interface ApiDutyRoster {
  id: string
  mosque_id: string
  user_id: string
  duty: 'imam' | 'khotib' | 'muazin' | string
  prayer: 'subuh' | 'dzuhur' | 'ashar' | 'maghrib' | 'isya' | 'jumat' | string
  duty_date: string
  status: 'scheduled' | 'confirmed' | 'swapped' | string
  user?: ApiUser | null
  mosque?: ApiMosque | null
}

export interface ApiDutySwap {
  id: string
  roster_id: string
  to_user_id: string
  status: 'pending' | 'approved' | 'rejected' | string
  roster?: ApiDutyRoster | null
  to_user?: ApiUser | null
}

export interface ApiMosqueVerification {
  id: string
  mosque_id: string
  sk_document_url: string
  document_url?: string
  document_content_type?: string
  document_ext?: string
  dmi_number?: string | null
  status: 'submitted' | 'approved' | 'rejected' | string
  reviewed_by?: string | null
  review_note?: string | null
  reviewed_at?: string | null
  mosque?: ApiMosque | null
}

export interface ApiWebhookEvent {
  id: string
  provider: string
  event_id: string
  payload_hash: string
  payload: unknown
  process_status: string
  received_at: string
}

export interface ApiAdminStats {
  mosques: {
    total: number
    verified: number
    pending: number
    suspended: number
  }
  verifications_pending: number
  users: {
    total: number
    active: number
    blocked: number
  }
  events_total: number
  donations_tx_count: number
  donations_gross_total: number
}

export interface ApiCheckinResponse {
  registration_id: string
  event_id: string
  user_name: string
  status: string
  message: string
}

export interface ApiRedeemResponse {
  claim_id: string
  campaign_id: string
  user_name: string
  status: string
  message: string
}
