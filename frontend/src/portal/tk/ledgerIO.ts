import { type LedgerEntry, type NewLedger } from '../tkStore'
import { fmtDate, isValidISO, toAmount } from './format'
import type { Cell } from './xlsx'

export const TEMPLATE_HEADER = [
  'Tanggal (YYYY-MM-DD)',
  'Jenis (Masuk/Keluar)',
  'Keterangan',
  'Catatan',
  'Nominal',
]

export function templateRows(): Cell[][] {
  return [
    TEMPLATE_HEADER,
    [
      '2025-05-22',
      'Masuk',
      'CONTOH - Tromol Jumat (hapus baris ini)',
      'Penerimaan pekan ke-3',
      3850000,
    ],
    [
      '2025-05-23',
      'Keluar',
      'CONTOH - Belanja kebersihan (hapus baris ini)',
      'Nota #K-104',
      425000,
    ],
  ]
}

type ViewRow = LedgerEntry & { balance: number }

export function reportRows(
  rowsNewestFirst: ViewRow[],
  s: { income: number; expense: number; surplus: number; balance: number },
): Cell[][] {
  const asc = [...rowsNewestFirst].reverse()
  return [
    ['Buku Kas Internal Masjid'],
    ['Masjid Agung Surakarta'],
    [],
    ['Tanggal', 'Transaksi', 'Catatan', 'Jenis', 'Masuk', 'Keluar', 'Saldo'],
    ...asc.map((e): Cell[] => [
      e.date,
      e.title,
      e.note,
      e.kind === 'Online' ? 'Masuk (online)' : e.kind,
      e.sign === 1 ? e.amount : '',
      e.sign === -1 ? e.amount : '',
      e.balance,
    ]),
    [],
    ['Pemasukan', '', '', '', s.income],
    ['Pengeluaran', '', '', '', s.expense],
    ['Surplus bersih', '', '', '', s.surplus],
    ['Saldo terkini', '', '', '', s.balance],
  ]
}

export type ImportRow = { line: number; entry?: NewLedger; error?: string }

function toISODate(v: string): string | null {
  const t = v.trim()
  if (isValidISO(t)) return t
  const dmy = t.match(/^(\d{1,2})[/-](\d{1,2})[/-](\d{4})$/)
  if (dmy) {
    const iso = `${dmy[3]}-${String(dmy[2]).padStart(2, '0')}-${String(dmy[1]).padStart(2, '0')}`
    return isValidISO(iso) ? iso : null
  }
  // Excel menyimpan tanggal sebagai nomor seri (hari sejak 30 Des 1899).
  if (/^\d+(\.\d+)?$/.test(t) && Number(t) > 20000 && Number(t) < 80000) {
    const ms = Date.UTC(1899, 11, 30) + Math.floor(Number(t)) * 86400000
    return new Date(ms).toISOString().slice(0, 10)
  }
  return null
}

const toNominal = (v: string) =>
  /^\d+(\.\d+)?$/.test(v.trim()) ? Math.round(Number(v)) : toAmount(v)

export function mapImport(rows: string[][]): ImportRow[] {
  const headerAt = rows.findIndex((r) => (r[0] ?? '').toLowerCase().startsWith('tanggal'))
  const out: ImportRow[] = []
  rows.forEach((r, i) => {
    if (i <= headerAt) return
    const [dateRaw = '', kindRaw = '', title = '', note = '', amountRaw = ''] = r.map((c) =>
      c.trim(),
    )
    if (r.every((c) => c.trim() === '') || title.toUpperCase().startsWith('CONTOH')) return
    const line = i + 1
    const date = toISODate(dateRaw)
    const kind =
      kindRaw.toLowerCase() === 'masuk'
        ? 'Masuk'
        : kindRaw.toLowerCase() === 'keluar'
          ? 'Keluar'
          : null
    const amount = toNominal(amountRaw)
    const error = !date
      ? `Tanggal “${dateRaw}” tidak valid (pakai YYYY-MM-DD)`
      : !kind
        ? `Jenis “${kindRaw}” harus Masuk atau Keluar`
        : !title
          ? 'Keterangan wajib diisi'
          : !note
            ? 'Catatan wajib diisi'
            : amount <= 0
              ? 'Nominal harus lebih dari 0'
              : undefined
    out.push(
      error ? { line, error } : { line, entry: { date: date!, kind: kind!, title, note, amount } },
    )
  })
  return out
}

export const describe = (e: NewLedger) => `${fmtDate(e.date)} · ${e.kind} · ${e.title}`
