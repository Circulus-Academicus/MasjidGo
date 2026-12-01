import { reactive } from 'vue'

export const tk = reactive({
  offline: false,
  uiState: 'ready' as 'ready' | 'loading' | 'empty' | 'error',
  correctOpen: false,
  correctNote: '',
  toast: false,
})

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
