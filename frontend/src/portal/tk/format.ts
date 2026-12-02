const MONTHS = ['Jan', 'Feb', 'Mar', 'Apr', 'Mei', 'Jun', 'Jul', 'Agu', 'Sep', 'Okt', 'Nov', 'Des']

export const rupiah = (n: number) => `Rp ${Math.round(n).toLocaleString('id-ID')}`

/** '2025-05-22' -> '22 Mei 2025' */
export function fmtDate(iso: string): string {
  const [y, m, d] = iso.split('-')
  const month = MONTHS[Number(m) - 1]
  return y && m && d && month ? `${Number(d)} ${month} ${y}` : iso
}

export const todayISO = () => {
  const d = new Date()
  const p = (n: number) => String(n).padStart(2, '0')
  return `${d.getFullYear()}-${p(d.getMonth() + 1)}-${p(d.getDate())}`
}

export const isValidISO = (v: string) =>
  /^\d{4}-\d{2}-\d{2}$/.test(v) && !Number.isNaN(Date.parse(v))

/** Ambil angka dari teks nominal, mis. "Rp 1.250.000" -> 1250000 */
export const toAmount = (v: string | number) => Number(String(v).replace(/\D/g, '')) || 0

/** Nomor HP Indonesia: 08xx, 628xx, atau +628xx (8-13 digit setelah 8). */
export const isValidPhone = (v: string) => /^(\+62|62|0)8\d{8,11}$/.test(v.replace(/[\s-]/g, ''))

export function downloadBlob(data: Uint8Array | string, filename: string, type: string) {
  const url = URL.createObjectURL(new Blob([data as BlobPart], { type }))
  const a = document.createElement('a')
  a.href = url
  a.download = filename
  document.body.appendChild(a)
  a.click()
  a.remove()
  setTimeout(() => URL.revokeObjectURL(url), 1000)
}
