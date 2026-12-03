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
  name: string
  city: string
  dmi: string
  date: string
  status: KycStatus
  address: string
  chair: string
  email: string
  /** Diisi saat admin memutuskan. */
  decidedAt?: string
  note?: string
}

export const kycRows: KycRow[] = [
  {
    id: 'KYC-2401',
    name: 'Masjid Agung Surakarta',
    city: 'Surakarta',
    dmi: 'DMI-3372-0198',
    date: '18 Jun 2025',
    status: 'Menunggu',
    address: 'Jl. Masjid Agung No. 1, Kauman',
    chair: 'H. Ahmad Fauzi',
    email: 'ahmad.fauzi@masjidagung.id',
  },
  {
    id: 'KYC-2402',
    name: 'Masjid Raya Sheikh Zayed',
    city: 'Surakarta',
    dmi: 'DMI-3372-0112',
    date: '17 Jun 2025',
    status: 'Disetujui',
    address: 'Jl. Adi Sucipto No. 154, Manahan',
    chair: 'H. Abdul Karim',
    email: 'abdul.karim@sheikhzayed.id',
  },
  {
    id: 'KYC-2403',
    name: 'Masjid Nurul Huda',
    city: 'Bandung',
    dmi: 'DMI-3273-0441',
    date: '17 Jun 2025',
    status: 'Menunggu',
    address: 'Jl. Cihampelas No. 88',
    chair: 'M. Rifqi Anwar',
    email: 'rifqi@nurulhuda.id',
  },
  {
    id: 'KYC-2404',
    name: 'Masjid Al-Falah',
    city: 'Sidoarjo',
    dmi: 'DMI-3515-0280',
    date: '16 Jun 2025',
    status: 'Ditolak',
    address: 'Jl. Pahlawan No. 12',
    chair: 'Fauzan Hakim',
    email: 'fauzan@alfalah.id',
  },
  {
    id: 'KYC-2405',
    name: 'Masjid Baiturrahman',
    city: 'Semarang',
    dmi: 'DMI-3374-0201',
    date: '16 Jun 2025',
    status: 'Menunggu',
    address: 'Jl. Pandanaran No. 126',
    chair: 'H. Ahmad Zain',
    email: 'zain@baiturrahman.id',
  },
  {
    id: 'KYC-2406',
    name: 'Masjid Al-Ikhlas',
    city: 'Depok',
    dmi: 'DMI-3276-0087',
    date: '15 Jun 2025',
    status: 'Menunggu',
    address: 'Jl. Margonda Raya No. 40',
    chair: 'Hendra Saputra',
    email: 'hendra@alikhlas.id',
  },
  {
    id: 'KYC-2407',
    name: 'Masjid Al-Hidayah',
    city: 'Yogyakarta',
    dmi: 'DMI-3471-0310',
    date: '14 Jun 2025',
    status: 'Disetujui',
    address: 'Jl. Kaliurang Km 5',
    chair: 'Muhammad Iqbal',
    email: 'iqbal@alhidayah.id',
  },
  {
    id: 'KYC-2408',
    name: 'Masjid At-Taqwa',
    city: 'Malang',
    dmi: 'DMI-3573-0155',
    date: '13 Jun 2025',
    status: 'Disetujui',
    address: 'Jl. Ijen No. 3',
    chair: 'H. Syarif Hidayat',
    email: 'syarif@attaqwa.id',
  },
  {
    id: 'KYC-2409',
    name: "Masjid Jami' An-Nur",
    city: 'Medan',
    dmi: 'DMI-1271-0092',
    date: '12 Jun 2025',
    status: 'Menunggu',
    address: 'Jl. Sisingamangaraja No. 77',
    chair: 'Rahmat Siregar',
    email: 'rahmat@annur.id',
  },
  {
    id: 'KYC-2410',
    name: 'Masjid Al-Azhar',
    city: 'Jakarta',
    dmi: 'DMI-3171-0023',
    date: '11 Jun 2025',
    status: 'Disetujui',
    address: 'Jl. Sisingamangaraja, Kebayoran Baru',
    chair: 'H. Zainal Abidin',
    email: 'zainal@alazhar.id',
  },
  {
    id: 'KYC-2411',
    name: 'Masjid Darussalam',
    city: 'Makassar',
    dmi: 'DMI-7371-0204',
    date: '10 Jun 2025',
    status: 'Ditolak',
    address: 'Jl. Pettarani No. 20',
    chair: 'Andi Mappa',
    email: 'andi@darussalam.id',
  },
  {
    id: 'KYC-2412',
    name: 'Masjid Al-Mukmin',
    city: 'Surakarta',
    dmi: 'DMI-3372-0221',
    date: '9 Jun 2025',
    status: 'Disetujui',
    address: 'Jl. Ki Mangunsarkoro No. 9',
    chair: 'H. Slamet Riyadi',
    email: 'slamet@almukmin.id',
  },
]

/** Aktivitas awal di dashboard; aksi admin baru ditambahkan di paling atas. */
export const activities: [string, string, string][] = [
  ['Fajar Ramadhan', 'menyetujui KYC Masjid Raya Bintaro', '10 menit lalu'],
  ['Nadia Putri', 'menandai kajian “Fiqih Muamalah”', '1 jam lalu'],
  ['Sistem', 'menerima webhook donasi QRIS wh_9Q7Z3C', '34 menit lalu'],
  ['Fajar Ramadhan', 'membekukan Masjid Al-Falah', '2 jam lalu'],
]

export type WebhookStatus = 'Gagal' | 'Diterima'
export type WebhookRow = {
  id: string
  time: string
  provider: string
  event: string
  status: WebhookStatus
}

export const webhookRows: WebhookRow[] = [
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
  {
    id: 'wh_9Q5N1F',
    time: '17 Jun 2025, 14.02.55',
    provider: 'Xendit',
    event: 'payment.success',
    status: 'Diterima',
  },
  {
    id: 'wh_9Q4M8G',
    time: '16 Jun 2025, 20.31.07',
    provider: 'Midtrans',
    event: 'payment.failed',
    status: 'Gagal',
  },
  {
    id: 'wh_9Q3K6H',
    time: '16 Jun 2025, 11.18.43',
    provider: 'Xendit',
    event: 'qris.expired',
    status: 'Diterima',
  },
]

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

export const lectureRows: LectureRow[] = [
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
    id: 'KJN-1015',
    title: 'Tafsir Surat Al-Kahfi',
    mosque: 'Masjid At-Taqwa',
    speaker: 'Ust. Syafiq Riza',
    date: '17 Jun 2025',
    reason: 'Tidak ada laporan',
    status: 'OK',
  },
  {
    id: 'KJN-1014',
    title: 'Parenting Islami di Era Digital',
    mosque: 'Masjid Al-Hidayah',
    speaker: 'Ustzh. Halimah',
    date: '16 Jun 2025',
    reason: 'Informasi menyesatkan',
    status: 'Ditandai',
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
  {
    id: 'KJN-1010',
    title: 'Sejarah Peradaban Islam',
    mosque: 'Masjid Al-Azhar',
    speaker: 'Ust. Felix Siauw',
    date: '14 Jun 2025',
    reason: 'Tidak ada laporan',
    status: 'OK',
  },
]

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

export const mosqueRows: MosqueRow[] = [
  {
    id: 'MSJ-001',
    name: 'Masjid Agung Surakarta',
    city: 'Surakarta',
    admin: 'H. Ahmad Fauzi',
    status: 'Menunggu',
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
    prevStatus: 'Terverifikasi',
  },
  {
    id: 'MSJ-005',
    name: 'Masjid Baiturrahman',
    city: 'Semarang',
    admin: 'H. Ahmad Zain',
    status: 'Menunggu',
  },
  {
    id: 'MSJ-006',
    name: 'Masjid Al-Ikhlas',
    city: 'Depok',
    admin: 'Hendra Saputra',
    status: 'Menunggu',
  },
  {
    id: 'MSJ-007',
    name: 'Masjid Al-Hidayah',
    city: 'Yogyakarta',
    admin: 'Muhammad Iqbal',
    status: 'Terverifikasi',
  },
  {
    id: 'MSJ-008',
    name: 'Masjid At-Taqwa',
    city: 'Malang',
    admin: 'H. Syarif Hidayat',
    status: 'Terverifikasi',
  },
  {
    id: 'MSJ-009',
    name: 'Masjid Al-Azhar',
    city: 'Jakarta',
    admin: 'H. Zainal Abidin',
    status: 'Terverifikasi',
  },
  {
    id: 'MSJ-010',
    name: 'Masjid Al-Mukmin',
    city: 'Surakarta',
    admin: 'H. Slamet Riyadi',
    status: 'Terverifikasi',
  },
]

export type ViewState = 'data' | 'loading' | 'empty' | 'error'
