import { computed, reactive } from 'vue'

import { todayISO } from './tk/format'

export type KycStatus = 'wait' | 'approved' | 'rejected'

export const tk = reactive({
  offline: false,
  uiState: 'ready' as 'ready' | 'loading' | 'empty' | 'error',
  toastMsg: '',
  kycStatus: 'wait' as KycStatus,
})

let toastTimer: ReturnType<typeof setTimeout> | undefined
/** Umpan balik singkat setelah sebuah aksi berhasil. */
export function notify(message: string) {
  tk.toastMsg = message
  clearTimeout(toastTimer)
  toastTimer = setTimeout(() => (tk.toastMsg = ''), 3200)
}

export const tkPages: Record<string, string> = {
  Ringkasan: '/takmir/ringkasan',
  KYC: '/takmir/kyc',
  Kajian: '/takmir/kajian',
  'Jumat Berkah': '/takmir/jumat-berkah',
  Scan: '/takmir/scan',
  'Kas & Laporan': '/takmir/kas',
  Petugas: '/takmir/petugas',
  Panitia: '/takmir/panitia',
  Donasi: '/takmir/donasi',
  Pengaturan: '/takmir/pengaturan',
  Lainnya: '/takmir/lainnya',
}

let nextId = 1000
const newId = () => ++nextId

/* ------------------------------ Buku Kas ------------------------------ */
export type LedgerKind = 'Masuk' | 'Keluar' | 'Koreksi' | 'Online'
export type LedgerEntry = {
  id: number
  date: string
  title: string
  note: string
  kind: LedgerKind
  amount: number
  /** +1 menambah saldo, -1 mengurangi saldo */
  sign: 1 | -1
  /** Entri otomatis dari sistem (donasi online): tidak dapat dikoreksi. */
  auto?: boolean
  /** Untuk entri Koreksi: id entri asal. */
  refId?: number
  /** Entri asal yang sudah dikoreksi (tidak bisa dikoreksi dua kali). */
  corrected?: boolean
  attachment?: string
}

const OPENING_BALANCE = 15_075_000

export const ledger = reactive<LedgerEntry[]>([
  {
    id: 1,
    date: '2025-05-17',
    title: 'Belanja konsumsi',
    note: 'Nota #K-101',
    kind: 'Keluar',
    amount: 150000,
    sign: -1,
    corrected: true,
  },
  {
    id: 2,
    date: '2025-05-17',
    title: 'Koreksi',
    note: 'Pembalik belanja konsumsi',
    kind: 'Koreksi',
    amount: 150000,
    sign: 1,
    refId: 1,
  },
  {
    id: 3,
    date: '2025-05-19',
    title: 'Tromol Jumat',
    note: 'Penerimaan pekan ke-3',
    kind: 'Masuk',
    amount: 3850000,
    sign: 1,
  },
  {
    id: 4,
    date: '2025-05-21',
    title: 'Belanja kebersihan',
    note: 'Nota #K-104',
    kind: 'Keluar',
    amount: 425000,
    sign: -1,
  },
  {
    id: 5,
    date: '2025-05-22',
    title: 'Donasi online',
    note: 'Hamba Allah',
    kind: 'Online',
    amount: 250000,
    sign: 1,
    auto: true,
  },
])

/** Entri terbaru di atas, lengkap dengan saldo berjalan. */
export const ledgerView = computed(() => {
  const asc = [...ledger].sort((a, b) => a.date.localeCompare(b.date) || a.id - b.id)
  let balance = OPENING_BALANCE
  return asc
    .map((e) => {
      balance += e.sign * e.amount
      return { ...e, balance }
    })
    .reverse()
})

export const ledgerSummary = computed(() => {
  let income = 0
  let expense = 0
  for (const e of ledger) {
    if (e.kind === 'Koreksi') {
      const orig = ledger.find((x) => x.id === e.refId)
      if (orig && orig.sign === 1) income -= e.amount
      else expense -= e.amount
    } else if (e.sign === 1) income += e.amount
    else expense += e.amount
  }
  const balance = OPENING_BALANCE + ledger.reduce((a, e) => a + e.sign * e.amount, 0)
  return { income, expense, surplus: income - expense, balance }
})

export type NewLedger = {
  date: string
  title: string
  note: string
  kind: 'Masuk' | 'Keluar'
  amount: number
  attachment?: string
}

export function addLedger(input: NewLedger): LedgerEntry {
  const entry: LedgerEntry = { id: newId(), ...input, sign: input.kind === 'Masuk' ? 1 : -1 }
  ledger.push(entry)
  return entry
}

/** Koreksi membuat entri pembalik. Entri asal tidak diubah atau dihapus. */
export function correctEntry(id: number, note: string): LedgerEntry | null {
  const orig = ledger.find((e) => e.id === id)
  if (!orig || orig.auto || orig.corrected || orig.kind === 'Koreksi' || !note.trim()) return null
  orig.corrected = true
  const reversal: LedgerEntry = {
    id: newId(),
    date: todayISO(),
    title: 'Koreksi',
    note: `${note.trim()} (pembalik: ${orig.title})`,
    kind: 'Koreksi',
    amount: orig.amount,
    sign: orig.sign === 1 ? -1 : 1,
    refId: orig.id,
  }
  ledger.push(reversal)
  return reversal
}

/* -------------------------------- Kajian ------------------------------- */
export type EventStatus = 'Draf' | 'Terbit' | 'Ditutup'
export type EventItem = {
  id: number
  title: string
  speaker: string
  dateISO: string
  time: string
  quota: number | null
  status: EventStatus
  registered: number
  attended: number
}
export type Participant = { id: number; name: string; phone: string; attended: boolean }

export const events = reactive<EventItem[]>([
  {
    id: 1,
    title: 'Tafsir Ayat-Ayat Muamalah Kontemporer',
    speaker: 'Ustadz Dr. Abdullah Faqih',
    dateISO: '2025-05-24',
    time: '19:30',
    quota: 120,
    status: 'Terbit',
    registered: 48,
    attended: 0,
  },
  {
    id: 2,
    title: 'Pelatihan Pengurusan Jenazah',
    speaker: 'Ustadz Muhammad Ridwan',
    dateISO: '2025-05-31',
    time: '08:00',
    quota: 80,
    status: 'Terbit',
    registered: 36,
    attended: 0,
  },
  {
    id: 3,
    title: 'Pesantren Kilat Remaja Masjid',
    speaker: 'Tim Remaja Masjid',
    dateISO: '2025-04-12',
    time: '08:00',
    quota: 200,
    status: 'Ditutup',
    registered: 184,
    attended: 184,
  },
])

export const participants = reactive<Record<number, Participant[]>>({
  1: [
    { id: 11, name: 'Ahmad Fauzan', phone: '0812 3456 7812', attended: true },
    { id: 12, name: 'Nur Aisyah', phone: '0813 9876 2451', attended: false },
    { id: 13, name: 'Fajar Hidayat', phone: '0857 1267 9088', attended: true },
  ],
})

export type EventInput = Omit<EventItem, 'id' | 'registered' | 'attended'>

export function saveEvent(input: EventInput, id?: number): EventItem {
  const existing = id ? events.find((e) => e.id === id) : undefined
  if (existing) return Object.assign(existing, input)
  const created: EventItem = { id: newId(), registered: 0, attended: 0, ...input }
  events.unshift(created)
  return created
}

export function toggleAttendance(eventId: number, participantId: number) {
  const p = participants[eventId]?.find((x) => x.id === participantId)
  const ev = events.find((e) => e.id === eventId)
  if (!p || !ev) return
  p.attended = !p.attended
  ev.attended = (participants[eventId] ?? []).filter((x) => x.attended).length
}

/* ----------------------------- Jumat Berkah ---------------------------- */
export type JumatProgram = {
  id: number
  title: string
  caterer: string
  dateISO: string
  quota: number
  claimed: number
  opensAt: string
  closesAt: string
  status: 'Berjalan' | 'Selesai'
}
export const caterers = ['Dapur Berkah Solo', 'Katering Berkah Ibu', 'Warung Bu Siti']
export const jumatPrograms = reactive<JumatProgram[]>([
  {
    id: 1,
    title: 'Pembagian Nasi Jumat',
    caterer: 'Dapur Berkah Solo',
    dateISO: '2025-05-23',
    quota: 250,
    claimed: 186,
    opensAt: '11:30',
    closesAt: '13:30',
    status: 'Berjalan',
  },
])
export function addJumat(input: Omit<JumatProgram, 'id' | 'claimed' | 'status'>): JumatProgram {
  const created: JumatProgram = { id: newId(), claimed: 0, status: 'Berjalan', ...input }
  jumatPrograms.unshift(created)
  return created
}

/* ---------------------------- Petugas sholat --------------------------- */
export type DutyRole = 'Imam' | 'Khotib' | 'Muazin'
export const dutyRoles: DutyRole[] = ['Imam', 'Khotib', 'Muazin']
export type DutySlot = { role: DutyRole; name: string | null; remind: 'Terkirim' | 'Menunggu' }
export type DutyDay = { date: string; slots: DutySlot[] }
export type SwapRequest = {
  id: number
  who: string
  role: DutyRole
  fromDate: string
  toDate: string
}

const slots = (
  imam: string | null,
  khotib: string | null,
  muazin: string | null,
  sent = false,
): DutySlot[] => [
  { role: 'Imam', name: imam, remind: sent ? 'Terkirim' : 'Menunggu' },
  { role: 'Khotib', name: khotib, remind: 'Menunggu' },
  { role: 'Muazin', name: muazin, remind: 'Menunggu' },
]
export const roster = reactive<DutyDay[]>([
  {
    date: 'Jumat, 23 Mei',
    slots: slots('Ustadz Ahmad Zaini', 'KH. Miftah Faqih', 'Rizky Maulana', true),
  },
  { date: 'Jumat, 30 Mei', slots: slots('Ustadz M. Ridwan', null, 'Fajar Hidayat') },
  {
    date: 'Jumat, 6 Juni',
    slots: slots('Ustadz Ahmad Zaini', 'KH. Miftah Faqih', 'Rizky Maulana'),
  },
])
export const swaps = reactive<SwapRequest[]>([
  {
    id: 1,
    who: 'Fajar Hidayat',
    role: 'Muazin',
    fromDate: 'Jumat, 30 Mei',
    toDate: 'Jumat, 6 Juni',
  },
])
export const staffNames = [
  'Ustadz Ahmad Zaini',
  'KH. Miftah Faqih',
  'Rizky Maulana',
  'Fajar Hidayat',
  'Ustadz M. Ridwan',
]

export function assignSlot(date: string, role: DutyRole, name: string) {
  const slot = roster.find((d) => d.date === date)?.slots.find((s) => s.role === role)
  if (!slot) return false
  slot.name = name.trim()
  slot.remind = 'Menunggu'
  return true
}

function slotOf(date: string, role: DutyRole) {
  return roster.find((d) => d.date === date)?.slots.find((s) => s.role === role)
}

/** Menyetujui tukar jadwal: nama pada dua slot saling bertukar. */
export function approveSwap(id: number): boolean {
  const req = swaps.find((s) => s.id === id)
  const a = req && slotOf(req.fromDate, req.role)
  const b = req && slotOf(req.toDate, req.role)
  if (!req || !a || !b) return false
  ;[a.name, b.name] = [b.name, a.name]
  swaps.splice(swaps.indexOf(req), 1)
  return true
}
export function rejectSwap(id: number) {
  const i = swaps.findIndex((s) => s.id === id)
  if (i >= 0) swaps.splice(i, 1)
}

/* -------------------------------- Panitia ------------------------------ */
export type MemberRole = 'Owner' | 'Bendahara' | 'Panitia'
export type Member = {
  id: number
  name: string
  role: MemberRole
  phone: string
  status: 'Aktif' | 'Diundang'
}
export const members = reactive<Member[]>([
  { id: 1, name: 'Arif Rahman', role: 'Owner', phone: '0812 3344 5566', status: 'Aktif' },
  { id: 2, name: 'Budi Santoso', role: 'Bendahara', phone: '0813 7788 9900', status: 'Aktif' },
  { id: 3, name: 'Siti Nurhayati', role: 'Panitia', phone: '0856 1122 3344', status: 'Aktif' },
])
const digits = (v: string) => v.replace(/[\s-]/g, '')
export const phoneTaken = (phone: string) => members.some((m) => digits(m.phone) === digits(phone))
export function inviteMember(input: {
  name: string
  phone: string
  role: Exclude<MemberRole, 'Owner'>
}) {
  members.push({
    id: newId(),
    name: input.name.trim() || 'Calon anggota',
    phone: input.phone.trim(),
    role: input.role,
    status: 'Diundang',
  })
}
export function removeMember(id: number) {
  const i = members.findIndex((m) => m.id === id && m.role !== 'Owner')
  if (i >= 0) members.splice(i, 1)
}

/* ----------------------------- Kampanye donasi ------------------------- */
export type Campaign = {
  id: number
  title: string
  category: string
  description: string
  target: number
  collected: number
  donors: number
  status: 'Aktif' | 'Ditutup'
}
export const campaignCategories = ['Pembangunan', 'Operasional', 'Sosial', 'Pendidikan']
export const campaigns = reactive<Campaign[]>([
  {
    id: 1,
    title: 'Renovasi Tempat Wudhu Ramah Lansia',
    category: 'Pembangunan',
    description: 'Mendukung akses yang aman dan nyaman untuk seluruh jamaah.',
    target: 50_000_000,
    collected: 32_500_000,
    donors: 124,
    status: 'Aktif',
  },
])
export function addCampaign(
  input: Pick<Campaign, 'title' | 'category' | 'description' | 'target'>,
) {
  campaigns.unshift({ id: newId(), collected: 0, donors: 0, status: 'Aktif', ...input })
}
export function closeCampaign(id: number) {
  const c = campaigns.find((x) => x.id === id)
  if (c) c.status = 'Ditutup'
}

/* ----------------------------- Pengajuan KYC --------------------------- */
export const kycForm = reactive({
  owner: 'Takmir Masjid Agung Surakarta',
  bank: 'Bank Syariah Indonesia',
  account: '7123456789',
  dmi: 'DMI-33.72.0012',
})
