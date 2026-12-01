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

export const kycRows = [
  {
    id: 'KYC-2401',
    name: 'Masjid Agung Surakarta',
    city: 'Surakarta',
    dmi: 'DMI-3372-0198',
    date: '18 Jun 2025',
    status: 'Menunggu',
  },
  {
    id: 'KYC-2402',
    name: 'Masjid Raya Sheikh Zayed',
    city: 'Surakarta',
    dmi: 'DMI-3372-0112',
    date: '17 Jun 2025',
    status: 'Disetujui',
  },
  {
    id: 'KYC-2403',
    name: 'Masjid Nurul Huda',
    city: 'Bandung',
    dmi: 'DMI-3273-0441',
    date: '17 Jun 2025',
    status: 'Menunggu',
  },
  {
    id: 'KYC-2404',
    name: 'Masjid Al-Falah',
    city: 'Sidoarjo',
    dmi: 'DMI-3515-0280',
    date: '16 Jun 2025',
    status: 'Ditolak',
  },
  {
    id: 'KYC-2405',
    name: 'Masjid Baiturrahman',
    city: 'Semarang',
    dmi: 'DMI-3374-0201',
    date: '16 Jun 2025',
    status: 'Menunggu',
  },
]

export const dashKyc = [
  { id: '1', name: 'Masjid Agung Surakarta', city: 'Surakarta', date: '18 Jun 2025, 09.14' },
  { id: '2', name: 'Masjid Nurul Huda', city: 'Bandung', date: '18 Jun 2025, 08.32' },
  { id: '3', name: 'Masjid Al-Ikhlas', city: 'Depok', date: '17 Jun 2025, 16.45' },
  { id: '4', name: 'Masjid Baiturrahman', city: 'Semarang', date: '17 Jun 2025, 14.20' },
]

export const activities = [
  ['Fajar Ramadhan', 'menyetujui KYC Masjid Raya Bintaro', '10 menit lalu'],
  ['Nadia Putri', 'menandai kajian “Fiqih Muamalah”', '1 jam lalu'],
  ['Sistem', 'menerima webhook donasi QRIS wh_9Q7Z3C', '34 menit lalu'],
  ['Fajar Ramadhan', 'membekukan Masjid Al-Falah', '2 jam lalu'],
]

export const webhookRows = [
  {
    id: 'wh_9Q8Y2A',
    time: '18 Jun 2025, 10.25.04',
    provider: 'Midtrans',
    event: 'payment.failed',
    status: 'Gagal',
  },
  {
    id: 'wh_9Q8X1B',
    time: '18 Jun 2025, 10.12.18',
    provider: 'Xendit',
    event: 'qris.paid',
    status: 'Diterima',
  },
  {
    id: 'wh_9Q7Z9C',
    time: '18 Jun 2025, 09.40.22',
    provider: 'Midtrans',
    event: 'payment.success',
    status: 'Diterima',
  },
  {
    id: 'wh_9Q7W4D',
    time: '17 Jun 2025, 18.05.41',
    provider: 'Xendit',
    event: 'payment.failed',
    status: 'Gagal',
  },
  {
    id: 'wh_9Q6P2E',
    time: '17 Jun 2025, 16.24.10',
    provider: 'Midtrans',
    event: 'payment.expired',
    status: 'Diterima',
  },
]

export const lectureRows = [
  {
    id: 'KJN-1021',
    title: 'Menjaga Amanah dalam Muamalah',
    mosque: 'Masjid Agung Surakarta',
    speaker: 'Ust. Hanan Attaki',
    date: '20 Jun 2025',
    reason: 'Tidak ada laporan',
    status: 'OK',
  },
  {
    id: 'KJN-1020',
    title: 'Fiqih Muamalah Kontemporer',
    mosque: 'Masjid Nurul Huda',
    speaker: 'Ust. Adi Hidayat',
    date: '19 Jun 2025',
    reason: 'Konten provokatif / SARA',
    status: 'Ditandai',
  },
  {
    id: 'KJN-1018',
    title: 'Menjemput Rezeki yang Berkah',
    mosque: 'Masjid Al-Ikhlas',
    speaker: 'Ust. Khalid Basalamah',
    date: '18 Jun 2025',
    reason: 'Tidak ada laporan',
    status: 'OK',
  },
  {
    id: 'KJN-1012',
    title: 'Kajian Akhir Pekan',
    mosque: 'Masjid Baiturrahman',
    speaker: 'Ust. Ahmad Zain',
    date: '16 Jun 2025',
    reason: 'Promosi komersial ilegal',
    status: 'Dihapus',
  },
]

export const mosqueRows = [
  {
    id: 'MSJ-001',
    name: 'Masjid Agung Surakarta',
    city: 'Surakarta',
    admin: 'H. Ahmad Fauzi',
    status: 'Terverifikasi',
  },
  {
    id: 'MSJ-002',
    name: 'Masjid Raya Sheikh Zayed',
    city: 'Surakarta',
    admin: 'H. Abdul Karim',
    status: 'Terverifikasi',
  },
  {
    id: 'MSJ-003',
    name: 'Masjid Nurul Huda',
    city: 'Bandung',
    admin: 'M. Rifqi Anwar',
    status: 'Menunggu',
  },
  {
    id: 'MSJ-004',
    name: 'Masjid Al-Falah',
    city: 'Sidoarjo',
    admin: 'Fauzan Hakim',
    status: 'Dibekukan',
  },
  {
    id: 'MSJ-005',
    name: 'Masjid Baiturrahman',
    city: 'Semarang',
    admin: 'H. Ahmad Zain',
    status: 'Terverifikasi',
  },
]

export type WebhookRow = (typeof webhookRows)[number]
export type MosqueRow = (typeof mosqueRows)[number]
export type ViewState = 'data' | 'loading' | 'empty' | 'error'
