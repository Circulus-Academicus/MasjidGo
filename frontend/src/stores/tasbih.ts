import { computed, ref, watch } from 'vue'
import { defineStore } from 'pinia'

import { defaultTasbihPreset, tasbihPresets } from '@/constants/dzikir'

const STORAGE_KEY = 'masjidgo:tasbih'
const DEFAULT_TARGET = 33

type PersistedTasbih = {
  presetId: string
  target: number
  count: number
  rounds: number
  total: number
  haptics: boolean
}

function loadSaved(): Partial<PersistedTasbih> {
  try {
    const raw = localStorage.getItem(STORAGE_KEY)

    return raw ? (JSON.parse(raw) as Partial<PersistedTasbih>) : {}
  } catch {
    // Penyimpanan diblokir atau data rusak: mulai dari awal.
    return {}
  }
}

function asCount(value: unknown, fallback: number): number {
  return typeof value === 'number' && Number.isInteger(value) && value >= 0 ? value : fallback
}

/**
 * Penghitung tasbih digital. Hitungan tersimpan di perangkat (localStorage)
 * sehingga tidak hilang saat halaman ditutup.
 */
export const useTasbihStore = defineStore('tasbih', () => {
  const saved = loadSaved()

  const presetId = ref(
    tasbihPresets.find((preset) => preset.id === saved.presetId)?.id ?? defaultTasbihPreset.id,
  )
  const target = ref(asCount(saved.target, DEFAULT_TARGET))
  const count = ref(asCount(saved.count, 0))
  const rounds = ref(asCount(saved.rounds, 0))
  const total = ref(asCount(saved.total, 0))
  const haptics = ref(saved.haptics !== false)

  const preset = computed(
    () => tasbihPresets.find((item) => item.id === presetId.value) ?? defaultTasbihPreset,
  )

  /** Persentase putaran berjalan (0 bila tanpa target). */
  const progress = computed(() =>
    target.value > 0 ? Math.min((count.value / target.value) * 100, 100) : 0,
  )

  function vibrate(pattern: number | number[]) {
    if (!haptics.value || typeof navigator === 'undefined' || !('vibrate' in navigator)) return

    navigator.vibrate(pattern)
  }

  /** Menambah satu hitungan; mengembalikan true bila satu putaran baru selesai. */
  function increment(): boolean {
    count.value += 1
    total.value += 1

    if (target.value > 0 && count.value >= target.value) {
      rounds.value += 1
      count.value = 0
      vibrate([80, 50, 80])

      return true
    }

    vibrate(12)

    return false
  }

  function undo() {
    if (count.value === 0) return

    count.value -= 1
    total.value = Math.max(total.value - 1, 0)
  }

  function reset() {
    count.value = 0
    rounds.value = 0
    total.value = 0
  }

  /** Memilih bacaan baru memulai sesi baru. `newTarget` menimpa target bawaan bacaan. */
  function selectPreset(id: string, newTarget?: number) {
    const next = tasbihPresets.find((item) => item.id === id)

    if (!next) return

    presetId.value = next.id
    target.value = newTarget ?? next.defaultTarget
    reset()
  }

  function setTarget(value: number) {
    if (value === target.value) return

    target.value = value
    reset()
  }

  watch([presetId, target, count, rounds, total, haptics], () => {
    const data: PersistedTasbih = {
      presetId: presetId.value,
      target: target.value,
      count: count.value,
      rounds: rounds.value,
      total: total.value,
      haptics: haptics.value,
    }

    try {
      localStorage.setItem(STORAGE_KEY, JSON.stringify(data))
    } catch {
      // Penyimpanan penuh atau diblokir: hitungan tetap jalan, hanya tidak tersimpan.
    }
  })

  return {
    presetId,
    preset,
    target,
    count,
    rounds,
    total,
    haptics,
    progress,
    increment,
    undo,
    reset,
    selectPreset,
    setTarget,
  }
})
