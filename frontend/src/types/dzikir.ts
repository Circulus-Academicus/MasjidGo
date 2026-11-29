export type DzikirGroupId = 'setelah-salat' | 'pagi-petang'

export type DzikirGroup = {
  id: DzikirGroupId
  label: string
  description: string
}

export type DzikirItem = {
  id: string
  group: DzikirGroupId
  title: string
  arabic: string
  latin: string
  meaning: string
  /** Jumlah bacaan yang dianjurkan. */
  count: number
  source?: string
  note?: string
  /** ID preset tasbih yang cocok untuk menghitung bacaan ini. */
  counterId?: string
}

/** Bacaan pendek yang bisa dipilih pada penghitung tasbih. */
export type TasbihPreset = {
  id: string
  label: string
  arabic: string
  latin: string
  meaning: string
  /** Target hitungan bawaan; 0 berarti tanpa target. */
  defaultTarget: number
}
