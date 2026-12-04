import { computed, reactive } from 'vue'

import { apiClient } from '@/services/apiClient'
import type {
  ApiAdminStats,
  ApiEvent,
  ApiMosque,
  ApiMosqueVerification,
  ApiWebhookEvent,
} from '@/services/apiTypes'
import { useAuthStore } from '@/stores/auth'

import type {
  KycRow,
  KycStatus,
  LectureRow,
  LectureStatus,
  MosqueRow,
  MosqueStatus,
  ViewState,
  WebhookRow,
  WebhookStatus,
} from './data'

export const ui = reactive({
  viewState: 'data' as ViewState,
  // data dialog/drawer berbeda-beda per jenis, diketik longgar secara sengaja
  // eslint-disable-next-line @typescript-eslint/no-explicit-any
  dialog: null as { type: string; data?: any } | null,
  // eslint-disable-next-line @typescript-eslint/no-explicit-any
  drawer: null as { type: string; data?: any } | null,
  reason: '',
  confirmName: '',
  toast: '',
  toastTitle: 'Berhasil',
  /** Naik tiap kali toast ditampilkan, supaya pesan yang sama tetap memulai ulang timer. */
  toastSeq: 0,
})

export function closeDialog() {
  ui.dialog = null
  ui.reason = ''
  ui.confirmName = ''
}

function showToast(message: string, title: string) {
  ui.toastTitle = title
  ui.toast = message
  ui.toastSeq += 1
}

/** Menutup dialog lalu menampilkan toast "Berhasil". */
export function complete(message: string) {
  closeDialog()
  showToast(message, 'Berhasil')
}

/** Toast informasi biasa (tanpa menutup dialog). */
export function notify(message: string, title = 'Info') {
  showToast(message, title)
}

export function nowLabel() {
  const d = new Date()
  const bln = ['Jan', 'Feb', 'Mar', 'Apr', 'Mei', 'Jun', 'Jul', 'Agu', 'Sep', 'Okt', 'Nov', 'Des'][
    d.getMonth()
  ]
  const p = (n: number) => String(n).padStart(2, '0')
  return `${d.getDate()} ${bln} ${d.getFullYear()}, ${p(d.getHours())}.${p(d.getMinutes())} WIB`
}

function formatDate(iso?: string | null): string {
  if (!iso) return '-'
  const d = new Date(iso)
  if (Number.isNaN(d.getTime())) return iso
  return d.toLocaleDateString('id-ID', { day: 'numeric', month: 'short', year: 'numeric' })
}

function formatDateTime(iso?: string | null): string {
  if (!iso) return '-'
  const d = new Date(iso)
  if (Number.isNaN(d.getTime())) return iso
  const bln = ['Jan', 'Feb', 'Mar', 'Apr', 'Mei', 'Jun', 'Jul', 'Agu', 'Sep', 'Okt', 'Nov', 'Des'][
    d.getMonth()
  ]
  const p = (n: number) => String(n).padStart(2, '0')
  return `${d.getDate()} ${bln} ${d.getFullYear()}, ${p(d.getHours())}.${p(d.getMinutes())}.${p(d.getSeconds())}`
}

function cityFromAddress(address?: string | null): string {
  if (!address) return '-'
  const parts = address
    .split(',')
    .map((s) => s.trim())
    .filter(Boolean)
  return parts[parts.length - 1] ?? address
}

type AdminState = {
  kyc: KycRow[]
  lectures: LectureRow[]
  mosques: MosqueRow[]
  webhooks: WebhookRow[]
  activities: [string, string, string][]
  stats: ApiAdminStats | null
}

export const admin = reactive<AdminState>({
  kyc: [],
  lectures: [],
  mosques: [],
  webhooks: [],
  activities: [],
  stats: null,
})

export const pendingKycCount = computed(
  () => admin.kyc.filter((r) => r.status === 'Menunggu').length,
)
export const failedWebhookCount = computed(
  () => admin.webhooks.filter((r) => r.status === 'Gagal').length,
)

function actorName() {
  return useAuthStore().profile.name || 'Admin'
}

function logActivity(text: string) {
  admin.activities.unshift([actorName(), text, 'baru saja'])
  if (admin.activities.length > 8) admin.activities.length = 8
}

const API_KYC_STATUS: Record<string, KycStatus> = {
  submitted: 'Menunggu',
  approved: 'Disetujui',
  rejected: 'Ditolak',
}

const API_MOSQUE_STATUS: Record<string, MosqueStatus> = {
  verified: 'Terverifikasi',
  pending: 'Menunggu',
  suspended: 'Dibekukan',
}

const API_MODERATION_STATUS: Record<string, LectureStatus> = {
  ok: 'OK',
  flagged: 'Ditandai',
  removed: 'Dihapus',
}

function mapApiVerification(v: ApiMosqueVerification): KycRow {
  const m = v.mosque
  return {
    id: v.id,
    mosqueId: v.mosque_id,
    name: m?.name || `Masjid ${v.mosque_id.slice(0, 8)}`,
    city: cityFromAddress(m?.address),
    dmi: v.dmi_number || '-',
    date: formatDate(v.reviewed_at || m?.created_at),
    status: API_KYC_STATUS[v.status] ?? 'Menunggu',
    address: m?.address || '-',
    chair: 'Takmir Masjid',
    email: '-',
    lat: m?.lat,
    lng: m?.lng,
    qrisRef: m?.qris_ref ?? undefined,
    skDocumentUrl: v.sk_document_url,
    documentUrl: v.document_url || undefined,
    documentContentType: v.document_content_type || undefined,
    documentExt: v.document_ext || undefined,
    decidedAt: v.reviewed_at ? formatDateTime(v.reviewed_at) : undefined,
    note: v.review_note ?? undefined,
  }
}

function mapApiMosqueRow(m: ApiMosque): MosqueRow {
  return {
    id: m.id,
    name: m.name,
    city: cityFromAddress(m.address),
    admin: m.slug,
    status: API_MOSQUE_STATUS[m.status] ?? 'Menunggu',
  }
}

function mapApiLectureRow(e: ApiEvent): LectureRow {
  const status = API_MODERATION_STATUS[e.moderation_status] ?? 'OK'
  return {
    id: e.id,
    title: e.title,
    mosque: e.mosque?.name || '-',
    speaker: e.speaker,
    date: formatDate(e.starts_at),
    reason: status === 'OK' ? 'Tidak ada laporan' : `Status: ${status}`,
    status,
  }
}

function mapApiWebhookRow(w: ApiWebhookEvent): WebhookRow {
  const failed = w.process_status === 'failed' || w.process_status === 'error'
  const status: WebhookStatus = failed ? 'Gagal' : 'Diterima'
  let eventType = w.event_id
  if (w.payload && typeof w.payload === 'object' && 'status' in w.payload) {
    eventType = String((w.payload as Record<string, unknown>).status || w.event_id)
  }
  return {
    id: w.id,
    time: formatDateTime(w.received_at),
    provider: w.provider || '-',
    event: eventType,
    status,
    payload: w.payload,
  }
}

export async function loadAdminStats(): Promise<boolean> {
  const res = await apiClient.get<ApiAdminStats>('/admin/stats')
  if (!res.ok) return false
  admin.stats = res.data
  return true
}

export async function loadAdminKyc(): Promise<boolean> {
  const res = await apiClient.get<ApiMosqueVerification[] | null>('/admin/verifications')
  if (!res.ok) return false
  admin.kyc.splice(0, admin.kyc.length, ...(res.data ?? []).map(mapApiVerification))
  return true
}

export async function loadAdminMosques(): Promise<boolean> {
  const res = await apiClient.get<ApiMosque[] | null>('/admin/mosques?limit=200')
  if (!res.ok) return false
  admin.mosques.splice(0, admin.mosques.length, ...(res.data ?? []).map(mapApiMosqueRow))
  return true
}

export async function loadAdminLectures(): Promise<boolean> {
  const res = await apiClient.get<ApiEvent[] | null>('/admin/moderation/events')
  if (!res.ok) return false
  admin.lectures.splice(0, admin.lectures.length, ...(res.data ?? []).map(mapApiLectureRow))
  return true
}

export async function loadAdminWebhooks(): Promise<boolean> {
  const res = await apiClient.get<ApiWebhookEvent[] | null>('/admin/webhooks')
  if (!res.ok) return false
  admin.webhooks.splice(0, admin.webhooks.length, ...(res.data ?? []).map(mapApiWebhookRow))
  return true
}

export async function loadAdminPortal(): Promise<void> {
  ui.viewState = 'loading'
  const results = await Promise.all([
    loadAdminStats(),
    loadAdminKyc(),
    loadAdminMosques(),
    loadAdminLectures(),
    loadAdminWebhooks(),
  ])
  ui.viewState = results.some(Boolean) ? 'data' : 'error'
}

export async function decideKyc(
  id: string,
  decision: 'approved' | 'rejected',
  note = '',
): Promise<{ ok: boolean; message?: string }> {
  const row = admin.kyc.find((r) => r.id === id)
  const res =
    decision === 'approved'
      ? await apiClient.post(`/admin/verifications/${id}/approve`)
      : await apiClient.post(`/admin/verifications/${id}/reject`, {
          review_note: note || undefined,
        })

  if (!res.ok) return { ok: false, message: res.message }

  await Promise.all([loadAdminKyc(), loadAdminMosques(), loadAdminStats()])
  logActivity(`${decision === 'approved' ? 'menyetujui' : 'menolak'} KYC ${row?.name ?? id}`)
  return { ok: true }
}

const MODERATION_ENDPOINT = {
  Tandai: 'flag',
  Hapus: 'remove',
  Pulihkan: 'restore',
} as const
const LECTURE_VERB = { Tandai: 'menandai', Hapus: 'menghapus', Pulihkan: 'memulihkan' } as const

export async function moderateLecture(
  id: string,
  action: keyof typeof MODERATION_ENDPOINT,
  _reason: string,
): Promise<{ ok: boolean; message?: string }> {
  const row = admin.lectures.find((r) => r.id === id)
  const endpoint = MODERATION_ENDPOINT[action]
  const res = await apiClient.post(`/admin/moderation/events/${id}/${endpoint}`)
  if (!res.ok) return { ok: false, message: res.message }

  await loadAdminLectures()
  logActivity(`${LECTURE_VERB[action]} kajian “${row?.title ?? id}”`)
  return { ok: true }
}

export async function freezeMosque(id: string): Promise<{ ok: boolean; message?: string }> {
  const row = admin.mosques.find((r) => r.id === id)
  const res = await apiClient.post(`/admin/mosques/${id}/suspend`)
  if (!res.ok) return { ok: false, message: res.message }

  await Promise.all([loadAdminMosques(), loadAdminStats()])
  logActivity(`membekukan ${row?.name ?? id}`)
  return { ok: true }
}

export async function restoreMosque(id: string): Promise<{ ok: boolean; message?: string }> {
  const row = admin.mosques.find((r) => r.id === id)
  const res = await apiClient.post(`/admin/mosques/${id}/unsuspend`)
  if (!res.ok) return { ok: false, message: res.message }

  await Promise.all([loadAdminMosques(), loadAdminStats()])
  logActivity(`memulihkan ${row?.name ?? id}`)
  return { ok: true }
}

export async function replayWebhook(id: string): Promise<{ ok: boolean; message?: string }> {
  const res = await apiClient.post(`/admin/webhooks/${id}/replay`)
  if (!res.ok) return { ok: false, message: res.message }

  await loadAdminWebhooks()
  logActivity(`mengirim ulang webhook ${id}`)
  return { ok: true }
}
