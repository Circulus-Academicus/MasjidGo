import { computed, reactive, ref } from 'vue'

import { apiClient } from '@/services/apiClient'
import type {
  ApiCheckinResponse,
  ApiDonationCampaign,
  ApiDutyRoster,
  ApiDutySwap,
  ApiEvent,
  ApiEventRegistration,
  ApiLedgerEntry,
  ApiLedgerResponse,
  ApiLedgerSummary,
  ApiMosque,
  ApiMosqueMember,
  ApiMosqueVerification,
  ApiRedeemResponse,
  ApiVoucherCampaign,
} from '@/services/apiTypes'
import { useAuthStore } from '@/stores/auth'
import { useMosqueStore } from '@/stores/mosques'

import { portalAccessOf } from './access'
import { buildXlsx } from './tk/xlsx'

export type KycStatus = 'wait' | 'approved' | 'rejected'

export const tk = reactive({
  offline: false,
  uiState: 'ready' as 'ready' | 'loading' | 'empty' | 'error',
  loading: false,
  error: '',
  toastMsg: '',
  kycStatus: 'wait' as KycStatus,
  kycNote: '',
  dmiNumber: '',
  skDocumentUrl: '',
  mosqueStatus: '' as string,
  mosqueAddress: '',
  mosqueLat: -6.2088,
  mosqueLng: 106.8456,
  qrisRef: '',
  coverImageUrl: '',
})

export const selectedMosqueId = ref<string>('')

export function getActiveMosqueId(): string {
  const auth = useAuthStore()
  const access = portalAccessOf(auth.user)
  if (selectedMosqueId.value && access.mosques.some((m) => String(m.id) === selectedMosqueId.value)) {
    return selectedMosqueId.value
  }
  const first = access.mosques[0]
  return first ? String(first.id) : ''
}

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

/* ------------------------------ Buku Kas ------------------------------ */
export type LedgerKind = 'Masuk' | 'Keluar' | 'Koreksi' | 'Online'
export type LedgerEntry = {
  id: string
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
  refId?: string
  /** Entri asal yang sudah dikoreksi (tidak bisa dikoreksi dua kali). */
  corrected?: boolean
  attachment?: string
}

export const ledger = reactive<LedgerEntry[]>([])
export const ledgerTotals = reactive<ApiLedgerSummary>({
  total_in: 0,
  total_out: 0,
  balance: 0,
})

function mapApiLedgerEntry(e: ApiLedgerEntry, reversedIds: Set<string>): LedgerEntry {
  const sign: 1 | -1 = e.direction === 'out' ? -1 : 1
  let kind: LedgerKind = sign === 1 ? 'Masuk' : 'Keluar'
  if (e.source === 'reversal') kind = 'Koreksi'
  else if (e.source === 'donation') kind = 'Online'

  const title =
    e.source === 'reversal'
      ? 'Koreksi'
      : e.source === 'donation'
        ? 'Donasi online'
        : e.note || (sign === 1 ? 'Kas masuk' : 'Kas keluar')

  return {
    id: e.id,
    date: e.entry_date,
    title,
    note: e.note || '-',
    kind,
    amount: e.amount,
    sign,
    auto: e.source === 'donation',
    refId: e.reverses_id ?? undefined,
    corrected: reversedIds.has(e.id),
  }
}

/** Entri terbaru di atas, lengkap dengan saldo berjalan. */
export const ledgerView = computed(() => {
  const asc = [...ledger].sort((a, b) => a.date.localeCompare(b.date) || a.id.localeCompare(b.id))
  let balance = 0
  return asc
    .map((e) => {
      balance += e.sign * e.amount
      return { ...e, balance }
    })
    .reverse()
})

export const ledgerSummary = computed(() => {
  const income = ledgerTotals.total_in
  const expense = ledgerTotals.total_out
  const balance = ledgerTotals.balance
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

export async function loadLedger(): Promise<void> {
  const mosqueId = getActiveMosqueId()
  if (!mosqueId) {
    ledger.splice(0, ledger.length)
    Object.assign(ledgerTotals, { total_in: 0, total_out: 0, balance: 0 })
    return
  }

  const res = await apiClient.get<ApiLedgerResponse>(`/mosques/${mosqueId}/ledger?limit=200`)
  if (!res.ok) return

  const rawEntries = res.data.entries ?? []
  const reversedIds = new Set<string>()
  for (const e of rawEntries) {
    if (e.reverses_id) reversedIds.add(e.reverses_id)
  }

  ledger.splice(0, ledger.length, ...rawEntries.map((e) => mapApiLedgerEntry(e, reversedIds)))
  Object.assign(ledgerTotals, {
    total_in: res.data.summary?.total_in ?? 0,
    total_out: res.data.summary?.total_out ?? 0,
    balance: res.data.summary?.balance ?? 0,
  })
}

export async function addLedgerEntries(
  entries: NewLedger[],
): Promise<{ ok: boolean; message?: string }> {
  const mosqueId = getActiveMosqueId()
  if (!mosqueId) return { ok: false, message: 'Masjid aktif tidak ditemukan.' }

  const rows: (string | number)[][] = [
    ['Tanggal', 'Jenis', 'Nominal', 'Keterangan'],
    ...entries.map((e) => [
      e.date,
      e.kind,
      e.amount,
      e.note && e.note !== '-' ? `${e.title} - ${e.note}` : e.title,
    ]),
  ]

  const xlsxBytes = buildXlsx('Buku_Kas', rows, [0], [16, 14, 18, 40])
  const blob = new Blob([xlsxBytes.buffer as ArrayBuffer], {
    type: 'application/vnd.openxmlformats-officedocument.spreadsheetml.sheet',
  })
  const formData = new FormData()
  formData.append('file', blob, 'mutasi-kas.xlsx')

  const res = await apiClient.post(`/mosques/${mosqueId}/ledger/import`, formData)
  if (!res.ok) return { ok: false, message: res.message }

  await loadLedger()
  return { ok: true }
}

export async function addLedger(input: NewLedger): Promise<{ ok: boolean; message?: string }> {
  return addLedgerEntries([input])
}

export async function importLedgerFile(
  file: File,
): Promise<{ ok: boolean; total?: number; message?: string }> {
  const mosqueId = getActiveMosqueId()
  if (!mosqueId) return { ok: false, message: 'Masjid aktif tidak ditemukan.' }

  const formData = new FormData()
  formData.append('file', file)
  const res = await apiClient.post<{ total_imported?: number }>(
    `/mosques/${mosqueId}/ledger/import`,
    formData,
  )
  if (!res.ok) return { ok: false, message: res.message }

  await loadLedger()
  return { ok: true, total: res.data?.total_imported }
}

/** Koreksi membuat entri pembalik. Entri asal tidak diubah atau dihapus. */
export async function correctEntry(
  id: string,
  note: string,
): Promise<{ ok: boolean; message?: string }> {
  const mosqueId = getActiveMosqueId()
  if (!mosqueId) return { ok: false, message: 'Masjid aktif tidak ditemukan.' }

  const res = await apiClient.post(`/mosques/${mosqueId}/ledger/${id}/reversal`, {
    note: note.trim(),
  })
  if (!res.ok) return { ok: false, message: res.message }

  await loadLedger()
  return { ok: true }
}

/* -------------------------------- Kajian ------------------------------- */
export type EventStatus = 'Draf' | 'Terbit' | 'Ditutup'
export type EventItem = {
  id: string
  title: string
  speaker: string
  dateISO: string
  time: string
  quota: number | null
  status: EventStatus
  registered: number
  attended: number
  /** Poster kajian (data URL hasil unggah); kosong bila belum ada. */
  image?: string
}
export type Participant = { id: string; name: string; phone: string; attended: boolean }

export const events = reactive<EventItem[]>([])
export const participants = reactive<Record<string, Participant[]>>({})

const API_TO_EVENT_STATUS: Record<string, EventStatus> = {
  draft: 'Draf',
  published: 'Terbit',
  closed: 'Ditutup',
}

const EVENT_TO_API_STATUS: Record<EventStatus, string> = {
  Draf: 'draft',
  Terbit: 'published',
  Ditutup: 'closed',
}

function mapApiEvent(e: ApiEvent): EventItem {
  const d = new Date(e.starts_at)
  const valid = !Number.isNaN(d.getTime())
  const dateISO = valid ? d.toISOString().slice(0, 10) : ''
  const hh = valid ? String(d.getHours()).padStart(2, '0') : '00'
  const mm = valid ? String(d.getMinutes()).padStart(2, '0') : '00'

  return {
    id: e.id,
    title: e.title,
    speaker: e.speaker,
    dateISO,
    time: `${hh}:${mm}`,
    quota: e.quota || null,
    status: API_TO_EVENT_STATUS[e.status] ?? 'Draf',
    registered: e.registered_count ?? 0,
    attended: 0,
  }
}

export async function loadEvents(): Promise<void> {
  const mosqueId = getActiveMosqueId()
  if (!mosqueId) {
    events.splice(0, events.length)
    return
  }

  const res = await apiClient.get<ApiEvent[] | null>(`/events?mosque_id=${mosqueId}&limit=50`)

  if (!res.ok) return

  events.splice(0, events.length, ...(res.data ?? []).map(mapApiEvent))
}
export async function loadEventParticipants(eventId: string): Promise<void> {
  const mosqueId = getActiveMosqueId()
  if (!mosqueId) return

  const res = await apiClient.get<ApiEventRegistration[] | null>(
    `/mosques/${mosqueId}/events/${eventId}/registrations`,
  )
  if (!res.ok) return

  const list: Participant[] = (res.data ?? []).map((r) => ({
    id: r.id,
    name: r.user?.name || 'Jamaah',
    phone: r.user?.phone || '-',
    attended: r.status === 'checked_in',
  }))
  participants[eventId] = list
  const ev = events.find((e) => e.id === eventId)
  if (ev) {
    ev.attended = list.filter((p) => p.attended).length
  }
}

export type EventInput = Omit<EventItem, 'id' | 'registered' | 'attended'>

export async function saveEvent(
  input: EventInput,
  id?: string,
): Promise<{ ok: boolean; event?: EventItem; message?: string }> {
  const mosqueId = getActiveMosqueId()
  if (!mosqueId) return { ok: false, message: 'Masjid aktif tidak ditemukan.' }

  const startsAt = new Date(`${input.dateISO}T${input.time || '00:00'}:00`).toISOString()
  const payload = {
    title: input.title,
    speaker: input.speaker,
    starts_at: startsAt,
    quota: input.quota ?? 1,
    status: EVENT_TO_API_STATUS[input.status],
  }

  const res = id
    ? await apiClient.patch<ApiEvent>(`/mosques/${mosqueId}/events/${id}`, payload)
    : await apiClient.post<ApiEvent>(`/mosques/${mosqueId}/events`, payload)

  if (!res.ok) return { ok: false, message: res.message }

  await loadEvents()
  return { ok: true, event: mapApiEvent(res.data) }
}

export async function deleteEvent(id: string): Promise<{ ok: boolean; message?: string }> {
  const mosqueId = getActiveMosqueId()
  if (!mosqueId) return { ok: false, message: 'Masjid aktif tidak ditemukan.' }

  const res = await apiClient.delete(`/mosques/${mosqueId}/events/${id}`)
  if (!res.ok) return { ok: false, message: res.message }

  await loadEvents()
  return { ok: true }
}

/* ----------------------------- Jumat Berkah ---------------------------- */
export type JumatProgram = {
  id: string
  title: string
  caterer: string
  dateISO: string
  quota: number
  claimed: number
  opensAt: string
  closesAt: string
  status: 'Berjalan' | 'Selesai'
  /** Foto kegiatan (data URL hasil unggah); kosong bila belum ada. */
  image?: string
}

export const jumatPrograms = reactive<JumatProgram[]>([])

function mapApiVoucherCampaign(v: ApiVoucherCampaign): JumatProgram {
  const opens = new Date(v.claim_opens_at)
  const valid = !Number.isNaN(opens.getTime())
  const dateISO = valid ? opens.toISOString().slice(0, 10) : ''
  const hh = valid ? String(opens.getHours()).padStart(2, '0') : '11'
  const mm = valid ? String(opens.getMinutes()).padStart(2, '0') : '30'

  return {
    id: v.id,
    title: v.title,
    caterer: v.sponsor_name || 'Mitra Katering',
    dateISO,
    quota: v.quota_total,
    claimed: v.quota_claimed,
    opensAt: `${hh}:${mm}`,
    closesAt: '13:30',
    status: v.status === 'closed' ? 'Selesai' : 'Berjalan',
  }
}

export async function loadJumat(): Promise<void> {
  const mosqueId = getActiveMosqueId()
  if (!mosqueId) {
    jumatPrograms.splice(0, jumatPrograms.length)
    return
  }

  const res = await apiClient.get<ApiVoucherCampaign[] | null>(
    `/mosques/${mosqueId}/voucher-campaigns`,
  )
  if (!res.ok) return

  jumatPrograms.splice(0, jumatPrograms.length, ...(res.data ?? []).map(mapApiVoucherCampaign))
}

export async function addJumat(
  input: Omit<JumatProgram, 'id' | 'claimed' | 'status'>,
): Promise<{ ok: boolean; message?: string }> {
  const mosqueId = getActiveMosqueId()
  if (!mosqueId) return { ok: false, message: 'Masjid aktif tidak ditemukan.' }

  const claimOpensAt = new Date(`${input.dateISO}T${input.opensAt || '11:30'}:00`).toISOString()
  const res = await apiClient.post<ApiVoucherCampaign>(`/mosques/${mosqueId}/voucher-campaigns`, {
    title: input.title,
    sponsor_name: input.caterer.trim() || undefined,
    quota_total: input.quota,
    claim_opens_at: claimOpensAt,
  })
  if (!res.ok) return { ok: false, message: res.message }

  await loadJumat()
  return { ok: true }
}

export async function finishJumat(id: string): Promise<{ ok: boolean; message?: string }> {
  const mosqueId = getActiveMosqueId()
  if (!mosqueId) return { ok: false, message: 'Masjid aktif tidak ditemukan.' }

  const res = await apiClient.patch(`/mosques/${mosqueId}/voucher-campaigns/${id}`, {
    status: 'closed',
  })
  if (!res.ok) return { ok: false, message: res.message }

  await loadJumat()
  return { ok: true }
}

/* ---------------------------- Petugas sholat --------------------------- */
export type DutyRole = 'Imam' | 'Khotib' | 'Muazin'
export const dutyRoles: DutyRole[] = ['Imam', 'Khotib', 'Muazin']
export type DutySlot = {
  role: DutyRole
  name: string | null
  userId?: string
  remind: 'Terkirim' | 'Menunggu'
}
export type DutyDay = { dateISO: string; date: string; slots: DutySlot[] }
export type SwapRequest = {
  id: string
  who: string
  role: DutyRole
  fromDate: string
  toDate: string
}

export const roster = reactive<DutyDay[]>([])
export const swaps = reactive<SwapRequest[]>([])

const DUTY_LABEL: Record<string, DutyRole> = {
  imam: 'Imam',
  khotib: 'Khotib',
  muazin: 'Muazin',
}

function formatDutyDateLabel(iso: string): string {
  if (!iso) return '-'
  const d = new Date(`${iso}T00:00:00`)
  if (Number.isNaN(d.getTime())) return iso
  return d.toLocaleDateString('id-ID', { weekday: 'long', day: 'numeric', month: 'short' })
}

export async function loadDuty(): Promise<void> {
  const mosqueId = getActiveMosqueId()
  if (!mosqueId) {
    roster.splice(0, roster.length)
    swaps.splice(0, swaps.length)
    return
  }

  const [rosterRes, swapRes] = await Promise.all([
    apiClient.get<ApiDutyRoster[] | null>(`/mosques/${mosqueId}/duty-rosters`),
    apiClient.get<ApiDutySwap[] | null>(`/mosques/${mosqueId}/duty-swaps`),
  ])

  if (rosterRes.ok) {
    const byDate = new Map<string, ApiDutyRoster[]>()
    for (const r of rosterRes.data ?? []) {
      const list = byDate.get(r.duty_date) ?? []
      list.push(r)
      byDate.set(r.duty_date, list)
    }

    const days: DutyDay[] = [...byDate.entries()]
      .sort(([a], [b]) => a.localeCompare(b))
      .map(([dateISO, items]) => ({
        dateISO,
        date: formatDutyDateLabel(dateISO),
        slots: dutyRoles.map((role) => {
          const found = items.find((item) => DUTY_LABEL[item.duty] === role)
          return {
            role,
            name: found?.user?.name ?? null,
            userId: found?.user_id,
            remind: found?.status === 'confirmed' ? 'Terkirim' : 'Menunggu',
          }
        }),
      }))

    roster.splice(0, roster.length, ...days)
  }

  if (swapRes.ok) {
    const pendingSwaps: SwapRequest[] = (swapRes.data ?? [])
      .filter((s) => s.status === 'pending')
      .map((s) => ({
        id: s.id,
        who: s.roster?.user?.name || 'Petugas',
        role: DUTY_LABEL[s.roster?.duty ?? ''] ?? 'Imam',
        fromDate: formatDutyDateLabel(s.roster?.duty_date ?? ''),
        toDate: s.to_user?.name ? `tukar dengan ${s.to_user.name}` : 'jadwal pengganti',
      }))
    swaps.splice(0, swaps.length, ...pendingSwaps)
  }
}

export async function assignSlot(
  dateISO: string,
  role: DutyRole,
  userId: string,
): Promise<{ ok: boolean; message?: string }> {
  const mosqueId = getActiveMosqueId()
  if (!mosqueId) return { ok: false, message: 'Masjid aktif tidak ditemukan.' }

  const res = await apiClient.put(`/mosques/${mosqueId}/duty-rosters`, {
    rosters: [
      {
        user_id: userId,
        duty: role.toLowerCase(),
        prayer: 'jumat',
        duty_date: dateISO,
      },
    ],
  })
  if (!res.ok) return { ok: false, message: res.message }

  await loadDuty()
  return { ok: true }
}

export async function approveSwap(id: string): Promise<{ ok: boolean; message?: string }> {
  const res = await apiClient.patch(`/duty-swaps/${id}`, { status: 'approved' })
  if (!res.ok) return { ok: false, message: res.message }
  await loadDuty()
  return { ok: true }
}

export async function rejectSwap(id: string): Promise<{ ok: boolean; message?: string }> {
  const res = await apiClient.patch(`/duty-swaps/${id}`, { status: 'rejected' })
  if (!res.ok) return { ok: false, message: res.message }
  await loadDuty()
  return { ok: true }
}

/* -------------------------------- Panitia ------------------------------ */
export type MemberRole = 'Owner' | 'Bendahara' | 'Panitia'
export type Member = {
  id: string
  userId: string
  name: string
  role: MemberRole
  phone: string
  status: 'Aktif' | 'Diundang'
}
export const members = reactive<Member[]>([])

const API_TO_MEMBER_ROLE: Record<string, MemberRole> = {
  owner: 'Owner',
  treasurer: 'Bendahara',
  committee: 'Panitia',
}

const MEMBER_TO_API_ROLE: Record<Exclude<MemberRole, 'Owner'>, string> = {
  Bendahara: 'treasurer',
  Panitia: 'committee',
}

const digits = (v: string) => v.replace(/[\s-]/g, '')
export const phoneTaken = (phone: string) => members.some((m) => digits(m.phone) === digits(phone))

export async function loadMembers(): Promise<void> {
  const mosqueId = getActiveMosqueId()
  if (!mosqueId) {
    members.splice(0, members.length)
    return
  }

  const res = await apiClient.get<ApiMosqueMember[] | null>(`/mosques/${mosqueId}/members`)
  if (!res.ok) return

  members.splice(
    0,
    members.length,
    ...(res.data ?? []).map((m) => ({
      id: m.id,
      userId: m.user_id,
      name: m.user?.name || 'Pengurus',
      role: API_TO_MEMBER_ROLE[m.member_role] ?? 'Panitia',
      phone: m.user?.phone || '-',
      status: 'Aktif' as const,
    })),
  )
}

export async function inviteMember(input: {
  phone: string
  role: Exclude<MemberRole, 'Owner'>
}): Promise<{ ok: boolean; message?: string }> {
  const mosqueId = getActiveMosqueId()
  if (!mosqueId) return { ok: false, message: 'Masjid aktif tidak ditemukan.' }

  const res = await apiClient.post(`/mosques/${mosqueId}/members`, {
    phone: input.phone.trim(),
    member_role: MEMBER_TO_API_ROLE[input.role],
  })
  if (!res.ok) return { ok: false, message: res.message }

  await loadMembers()
  return { ok: true }
}

export async function updateMemberRole(
  userId: string,
  role: Exclude<MemberRole, 'Owner'>,
): Promise<{ ok: boolean; message?: string }> {
  const mosqueId = getActiveMosqueId()
  if (!mosqueId) return { ok: false, message: 'Masjid aktif tidak ditemukan.' }

  const res = await apiClient.patch(`/mosques/${mosqueId}/members/${userId}`, {
    member_role: MEMBER_TO_API_ROLE[role],
  })
  if (!res.ok) return { ok: false, message: res.message }

  await loadMembers()
  return { ok: true }
}

export async function removeMember(userId: string): Promise<{ ok: boolean; message?: string }> {
  const mosqueId = getActiveMosqueId()
  if (!mosqueId) return { ok: false, message: 'Masjid aktif tidak ditemukan.' }

  const res = await apiClient.delete(`/mosques/${mosqueId}/members/${userId}`)
  if (!res.ok) return { ok: false, message: res.message }

  await loadMembers()
  return { ok: true }
}

/* ----------------------------- Kampanye donasi ------------------------- */
export type Campaign = {
  id: string
  title: string
  category: string
  description: string
  target: number
  collected: number
  donors: number
  status: 'Aktif' | 'Ditutup'
  coverImageUrl?: string
}
export const campaignCategories = ['Pembangunan', 'Operasional', 'Sosial', 'Pendidikan']
export const campaigns = reactive<Campaign[]>([])

function mapApiDonationCampaign(c: ApiDonationCampaign): Campaign {
  return {
    id: c.id,
    title: c.title,
    category: 'Masjid',
    description: 'Program penggalangan dana jamaah masjid.',
    target: c.target_amount,
    collected: c.collected_amount,
    donors: 0,
    status: c.status === 'active' ? 'Aktif' : 'Ditutup',
    coverImageUrl: c.cover_image_url?.trim() || undefined,
  }
}

export async function loadCampaigns(): Promise<void> {
  const mosqueId = getActiveMosqueId()
  if (!mosqueId) {
    campaigns.splice(0, campaigns.length)
    return
  }

  const res = await apiClient.get<ApiDonationCampaign[] | null>(
    `/mosques/${mosqueId}/donation-campaigns`,
  )
  if (!res.ok) return

  campaigns.splice(0, campaigns.length, ...(res.data ?? []).map(mapApiDonationCampaign))
}

export async function addCampaign(input: {
  title: string
  target: number
  coverFile?: File | null
}): Promise<{ ok: boolean; message?: string }> {
  const mosqueId = getActiveMosqueId()
  if (!mosqueId) return { ok: false, message: 'Masjid aktif tidak ditemukan.' }

  let body: FormData | { title: string; target_amount: number }
  if (input.coverFile) {
    const formData = new FormData()
    formData.append('title', input.title)
    formData.append('target_amount', String(input.target))
    formData.append('file', input.coverFile)
    body = formData
  } else {
    body = {
      title: input.title,
      target_amount: input.target,
    }
  }

  const res = await apiClient.post(`/mosques/${mosqueId}/donation-campaigns`, body)
  if (!res.ok) return { ok: false, message: res.message }

  await loadCampaigns()
  return { ok: true }
}

export async function closeCampaign(id: string): Promise<{ ok: boolean; message?: string }> {
  const mosqueId = getActiveMosqueId()
  if (!mosqueId) return { ok: false, message: 'Masjid aktif tidak ditemukan.' }

  const res = await apiClient.patch(`/mosques/${mosqueId}/donation-campaigns/${id}`, {
    status: 'closed',
  })
  if (!res.ok) return { ok: false, message: res.message }

  await loadCampaigns()
  return { ok: true }
}

/* ----------------------------- Pengajuan KYC --------------------------- */
export const kycForm = reactive({
  owner: '',
  bank: 'Bank Syariah Indonesia',
  account: '',
  dmi: '',
})

export async function loadKyc(): Promise<void> {
  const mosqueId = getActiveMosqueId()
  if (!mosqueId) return

  const [mosqueRes, verifRes] = await Promise.all([
    apiClient.get<ApiMosque>(`/mosques/${mosqueId}`),
    apiClient.get<ApiMosqueVerification>(`/mosques/${mosqueId}/verification`),
  ])

  if (mosqueRes.ok) {
    tk.mosqueStatus = mosqueRes.data.status
    tk.mosqueAddress = mosqueRes.data.address
    if (typeof mosqueRes.data.lat === 'number' && Number.isFinite(mosqueRes.data.lat)) {
      tk.mosqueLat = mosqueRes.data.lat
    }
    if (typeof mosqueRes.data.lng === 'number' && Number.isFinite(mosqueRes.data.lng)) {
      tk.mosqueLng = mosqueRes.data.lng
    }
    tk.qrisRef = mosqueRes.data.qris_ref ?? ''
    tk.coverImageUrl = mosqueRes.data.cover_image_url ?? ''
    if (mosqueRes.data.status === 'verified') {
      tk.kycStatus = 'approved'
    }
  }

  if (verifRes.ok && verifRes.data) {
    tk.dmiNumber = verifRes.data.dmi_number ?? ''
    tk.skDocumentUrl = verifRes.data.sk_document_url ?? ''
    tk.kycNote = verifRes.data.review_note ?? ''
    kycForm.dmi = verifRes.data.dmi_number ?? ''

    if (verifRes.data.status === 'approved') tk.kycStatus = 'approved'
    else if (verifRes.data.status === 'rejected') tk.kycStatus = 'rejected'
    else tk.kycStatus = 'wait'
  } else if (mosqueRes.ok) {
    tk.kycStatus = mosqueRes.data.status === 'verified' ? 'approved' : 'wait'
  }
}

export async function submitKyc(input: {
  dmiNumber: string
  file?: File | null
  skDocumentUrl?: string
}): Promise<{ ok: boolean; message?: string }> {
  const mosqueId = getActiveMosqueId()
  if (!mosqueId) return { ok: false, message: 'Masjid aktif tidak ditemukan.' }

  let res
  if (input.file) {
    const formData = new FormData()
    formData.append('dmi_number', input.dmiNumber.trim())
    formData.append('file', input.file)
    res = await apiClient.post<ApiMosqueVerification>(
      `/mosques/${mosqueId}/verification`,
      formData,
    )
  } else {
    res = await apiClient.post<ApiMosqueVerification>(`/mosques/${mosqueId}/verification`, {
      dmi_number: input.dmiNumber.trim(),
      sk_document_url: input.skDocumentUrl || tk.skDocumentUrl || 'kyc/submitted-via-portal.pdf',
    })
  }

  if (!res.ok) return { ok: false, message: res.message }

  await loadKyc()
  return { ok: true }
}

/* ------------------------- Foto Sampul Masjid -------------------------- */
export async function loadMosqueCover(): Promise<void> {
  const mosqueId = getActiveMosqueId()
  if (!mosqueId) return
  const res = await apiClient.get<ApiMosque>(`/mosques/${mosqueId}`)
  if (res.ok) {
    tk.coverImageUrl = res.data.cover_image_url ?? ''
    tk.mosqueAddress = res.data.address
    if (typeof res.data.lat === 'number' && Number.isFinite(res.data.lat)) {
      tk.mosqueLat = res.data.lat
    }
    if (typeof res.data.lng === 'number' && Number.isFinite(res.data.lng)) {
      tk.mosqueLng = res.data.lng
    }
  }
}

export async function updateMosqueLocation(input: {
  lat: number
  lng: number
  address?: string
}): Promise<{ ok: boolean; message?: string }> {
  const mosqueId = getActiveMosqueId()
  if (!mosqueId) return { ok: false, message: 'Masjid aktif tidak ditemukan.' }

  const payload: { lat: number; lng: number; address?: string } = {
    lat: input.lat,
    lng: input.lng,
  }
  if (input.address !== undefined && input.address.trim() !== '') {
    payload.address = input.address.trim()
  }

  const res = await apiClient.patch<ApiMosque>(`/mosques/${mosqueId}`, payload)
  if (!res.ok) return { ok: false, message: res.message }

  tk.mosqueAddress = res.data.address
  tk.mosqueLat = res.data.lat
  tk.mosqueLng = res.data.lng

  const mosqueStore = useMosqueStore()
  if (mosqueStore.list.length > 0) {
    await mosqueStore.load()
  }

  return { ok: true }
}

export async function uploadMosqueCover(
  file: File,
): Promise<{ ok: boolean; coverImageUrl?: string; message?: string }> {
  const mosqueId = getActiveMosqueId()
  if (!mosqueId) return { ok: false, message: 'Masjid aktif tidak ditemukan.' }

  const formData = new FormData()
  formData.append('file', file)

  const res = await apiClient.post<ApiMosque>(`/mosques/${mosqueId}/cover`, formData)
  if (!res.ok) return { ok: false, message: res.message }

  const coverUrl = res.data.cover_image_url ?? ''
  tk.coverImageUrl = coverUrl

  const mosqueStore = useMosqueStore()
  if (mosqueStore.list.length > 0) {
    await mosqueStore.load()
  }

  return { ok: true, coverImageUrl: coverUrl }
}

/* ------------------------------ Scanner -------------------------------- */
export async function scanCheckinToken(token: string) {
  return apiClient.post<ApiCheckinResponse>('/scan/checkin', { token: token.trim() })
}

export async function scanRedeemToken(token: string) {
  return apiClient.post<ApiRedeemResponse>('/scan/redeem', { token: token.trim() })
}

/* ------------------------- Bootstrap Portal Takmir --------------------- */
export async function loadTakmirPortal(): Promise<void> {
  const mosqueId = getActiveMosqueId()
  if (!mosqueId) {
    tk.uiState = 'empty'
    return
  }

  tk.loading = true
  tk.error = ''
  try {
    await Promise.all([
      loadKyc(),
      loadLedger(),
      loadEvents(),
      loadJumat(),
      loadCampaigns(),
      loadMembers(),
      loadDuty(),
    ])
    tk.uiState = 'ready'
  } catch {
    tk.error = 'Gagal memuat data portal takmir.'
    tk.uiState = 'error'
  } finally {
    tk.loading = false
  }
}
