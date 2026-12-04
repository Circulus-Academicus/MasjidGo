import {
  ClipboardCheck,
  Webhook,
  MessageSquareWarning,
  Building2,
  LayoutDashboard,
} from '@lucide/vue'

export const money = (n: number) =>
  new Intl.NumberFormat('id-ID', {
    style: 'currency',
    currency: 'IDR',
    maximumFractionDigits: 0,
  }).format(n)

export const menu = [
  { path: '/admin/dashboard', label: 'Dashboard', icon: LayoutDashboard },
  { path: '/admin/kyc', label: 'Verifikasi KYC', icon: ClipboardCheck },
  { path: '/admin/moderasi', label: 'Moderasi', icon: MessageSquareWarning },
  { path: '/admin/masjid', label: 'Masjid', icon: Building2 },
  { path: '/admin/webhook', label: 'Webhook', icon: Webhook },
]

export type KycStatus = 'Menunggu' | 'Disetujui' | 'Ditolak'
export type KycRow = {
  id: string
  mosqueId?: string
  name: string
  city: string
  dmi: string
  date: string
  status: KycStatus
  address: string
  chair: string
  email: string
  lat?: number
  lng?: number
  qrisRef?: string
  skDocumentUrl?: string
  documentUrl?: string
  documentContentType?: string
  documentExt?: string
  /** Diisi saat admin memutuskan. */
  decidedAt?: string
  note?: string
}

export type WebhookStatus = 'Gagal' | 'Diterima'
export type WebhookRow = {
  id: string
  time: string
  provider: string
  event: string
  status: WebhookStatus
  payload?: unknown
}

export type LectureStatus = 'OK' | 'Ditandai' | 'Dihapus'
export type LectureRow = {
  id: string
  title: string
  mosque: string
  speaker: string
  date: string
  reason: string
  status: LectureStatus
}

export type MosqueStatus = 'Terverifikasi' | 'Menunggu' | 'Dibekukan'
export type MosqueRow = {
  id: string
  name: string
  city: string
  admin: string
  status: MosqueStatus
  /** Status sebelum dibekukan, dipakai saat dipulihkan. */
  prevStatus?: MosqueStatus
}

export type ViewState = 'data' | 'loading' | 'empty' | 'error'
