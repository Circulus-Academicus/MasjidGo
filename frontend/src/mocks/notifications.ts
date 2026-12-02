import type { AppNotification } from '@/types/notification'

/** Notifikasi dummy; menggantikan data dari backend. */
export const notifications: AppNotification[] = [
  {
    id: '1',
    title: 'Pengingat kajian',
    message: 'Kajian “Meneladani Akhlak Rasulullah” dimulai besok pukul 08.00.',
    time: '2 jam lalu',
    icon: 'calendar',
    unread: true,
  },
  {
    id: '2',
    title: 'Tiket diterbitkan',
    message: 'Tiket KJ-261125-002 sudah tersedia di Profil › Tiket saya.',
    time: 'Kemarin',
    icon: 'ticket',
    unread: false,
  },
  {
    id: '3',
    title: 'Donasi tersalurkan',
    message: 'Donasi untuk renovasi tempat wudu telah disalurkan.',
    time: '3 hari lalu',
    icon: 'wallet',
    unread: false,
  },
]
