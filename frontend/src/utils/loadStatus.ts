export type LoadStatus = 'idle' | 'loading' | 'success' | 'error'

/**
 * Menggabungkan status beberapa sumber data menjadi satu status halaman:
 * error bila ada yang gagal, loading bila ada yang belum selesai, selain itu success.
 */
export function combineStatus(...statuses: LoadStatus[]): LoadStatus {
  if (statuses.includes('error')) return 'error'
  if (statuses.some((status) => status === 'loading' || status === 'idle')) return 'loading'

  return 'success'
}
