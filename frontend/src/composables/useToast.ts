import { ref } from 'vue'

export type ToastTone = 'success' | 'info' | 'warning'

export type Toast = {
  id: number
  message: string
  tone: ToastTone
}

/**
 * Toast global yang dipakai untuk umpan balik singkat
 * (misalnya tautan tersalin atau fitur yang belum tersedia).
 */
const toasts = ref<Toast[]>([])
const timers = new Map<number, ReturnType<typeof setTimeout>>()
let sequence = 0

function dismiss(id: number) {
  const timer = timers.get(id)

  if (timer) {
    clearTimeout(timer)
    timers.delete(id)
  }

  toasts.value = toasts.value.filter((toast) => toast.id !== id)
}

function show(message: string, tone: ToastTone = 'info', duration = 3200) {
  const id = ++sequence

  toasts.value = [...toasts.value, { id, message, tone }]
  timers.set(
    id,
    setTimeout(() => dismiss(id), duration),
  )

  return id
}

export function useToast() {
  return { toasts, show, dismiss }
}
