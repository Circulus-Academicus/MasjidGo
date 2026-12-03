import { computed, reactive, watch } from 'vue'

import { useAuthStore } from '@/stores/auth'

import {
  activities,
  kycRows,
  lectureRows,
  mosqueRows,
  webhookRows,
  type KycRow,
  type LectureRow,
  type MosqueRow,
  type ViewState,
  type WebhookRow,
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

/**
 * Data admin yang bisa diubah lewat aksi di UI. Masih data contoh (bukan dari backend);
 * perubahan bertahan selama halaman tidak dimuat ulang. Saat endpoint admin backend siap,
 * ganti isi fungsi aksi di bawah dengan panggilan API, tanpa mengubah tampilan.
 */
const STORAGE_KEY = 'masjidgo:admin-demo'

type AdminState = {
  kyc: KycRow[]
  lectures: LectureRow[]
  mosques: MosqueRow[]
  webhooks: WebhookRow[]
  activities: [string, string, string][]
}

function freshState(): AdminState {
  return {
    kyc: kycRows.map((r) => ({ ...r })),
    lectures: lectureRows.map((r) => ({ ...r })),
    mosques: mosqueRows.map((r) => ({ ...r })),
    webhooks: webhookRows.map((r) => ({ ...r })),
    activities: activities.map((a) => [...a] as [string, string, string]),
  }
}

// Perubahan disimpan di sessionStorage tab ini agar tidak hilang saat halaman di-refresh.
function loadState(): AdminState {
  try {
    const raw = window.sessionStorage.getItem(STORAGE_KEY)
    if (raw) {
      const parsed = JSON.parse(raw) as Partial<AdminState>
      const base = freshState()

      if (
        Array.isArray(parsed.kyc) &&
        Array.isArray(parsed.lectures) &&
        Array.isArray(parsed.mosques) &&
        Array.isArray(parsed.webhooks) &&
        Array.isArray(parsed.activities)
      ) {
        return { ...base, ...parsed } as AdminState
      }
    }
  } catch {
    // Data rusak atau penyimpanan diblokir: pakai data awal.
  }

  return freshState()
}

export const admin = reactive<AdminState>(loadState())

watch(
  admin,
  (value) => {
    try {
      window.sessionStorage.setItem(STORAGE_KEY, JSON.stringify(value))
    } catch {
      // Diabaikan: data tetap dipakai selama halaman terbuka.
    }
  },
  { deep: true },
)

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

export function decideKyc(id: string, decision: 'approved' | 'rejected', note = '') {
  const row = admin.kyc.find((r) => r.id === id)
  if (!row) return

  row.status = decision === 'approved' ? 'Disetujui' : 'Ditolak'
  row.decidedAt = nowLabel()
  row.note = note

  if (decision === 'approved') {
    const mosque = admin.mosques.find((m) => m.name === row.name)
    if (mosque && mosque.status === 'Menunggu') mosque.status = 'Terverifikasi'
  }

  logActivity(`${decision === 'approved' ? 'menyetujui' : 'menolak'} KYC ${row.name}`)
}

const LECTURE_RESULT = { Tandai: 'Ditandai', Hapus: 'Dihapus', Pulihkan: 'OK' } as const
const LECTURE_VERB = { Tandai: 'menandai', Hapus: 'menghapus', Pulihkan: 'memulihkan' } as const

export function moderateLecture(id: string, action: keyof typeof LECTURE_RESULT, reason: string) {
  const row = admin.lectures.find((r) => r.id === id)
  if (!row) return

  row.status = LECTURE_RESULT[action]
  row.reason = action === 'Pulihkan' ? 'Tidak ada laporan' : reason

  logActivity(`${LECTURE_VERB[action]} kajian “${row.title}”`)
}

export function freezeMosque(id: string) {
  const row = admin.mosques.find((r) => r.id === id)
  if (!row || row.status === 'Dibekukan') return

  row.prevStatus = row.status
  row.status = 'Dibekukan'

  logActivity(`membekukan ${row.name}`)
}

export function restoreMosque(id: string) {
  const row = admin.mosques.find((r) => r.id === id)
  if (!row || row.status !== 'Dibekukan') return

  row.status = row.prevStatus ?? 'Terverifikasi'
  row.prevStatus = undefined

  logActivity(`memulihkan ${row.name}`)
}

export function replayWebhook(id: string) {
  const row = admin.webhooks.find((r) => r.id === id)
  if (!row) return

  row.status = 'Diterima'

  logActivity(`mengirim ulang webhook ${row.id}`)
}
