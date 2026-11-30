import { reactive } from 'vue'
import type { ViewState } from './data'

type Decided = { type: 'approved' | 'rejected'; time: string; reason?: string } | null

export const ui = reactive({
  loggedIn: false,
  role: 'admin' as 'admin' | 'takmir',
  viewState: 'data' as ViewState,
  // data dialog/drawer berbeda-beda per jenis, diketik longgar secara sengaja
  // eslint-disable-next-line @typescript-eslint/no-explicit-any
  dialog: null as { type: string; data?: any } | null,
  // eslint-disable-next-line @typescript-eslint/no-explicit-any
  drawer: null as { type: string; data?: any } | null,
  reason: '',
  confirmName: '',
  toast: '',
  decided: null as Decided,
})

export function closeDialog() {
  ui.dialog = null
  ui.reason = ''
  ui.confirmName = ''
}

export function complete(message: string) {
  closeDialog()
  ui.toast = message
}

export function nowLabel() {
  const d = new Date()
  const bln = ['Jan', 'Feb', 'Mar', 'Apr', 'Mei', 'Jun', 'Jul', 'Agu', 'Sep', 'Okt', 'Nov', 'Des'][
    d.getMonth()
  ]
  const p = (n: number) => String(n).padStart(2, '0')
  return `${d.getDate()} ${bln} ${d.getFullYear()}, ${p(d.getHours())}.${p(d.getMinutes())} WIB`
}
