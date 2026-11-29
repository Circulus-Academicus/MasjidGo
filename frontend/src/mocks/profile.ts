import type { JamaahProfile, PrayerTime } from '@/types/jamaah'

/** Jadwal salat dummy (contoh untuk Surakarta). */
export const prayerCity = 'Surakarta, Jawa Tengah'

export const prayerTimes: PrayerTime[] = [
  { name: 'Subuh', time: '04:22' },
  { name: 'Dzuhur', time: '11:48' },
  { name: 'Ashar', time: '15:12' },
  { name: 'Maghrib', time: '17:55' },
  { name: 'Isya', time: '19:06' },
]

/** Profil kosong yang dipakai selama pengguna belum masuk. */
export const guestProfile: JamaahProfile = {
  name: 'Tamu',
  email: '',
  phone: '',
  city: '',
  joinedAt: '',
  stats: { kajian: 0, tiket: 0, donasi: 0 },
}

/** Profil jamaah dummy; menggantikan data akun dari backend. */
export const jamaahProfile: JamaahProfile = {
  name: 'Ahmad Fauzi',
  email: 'ahmad.fauzi@example.com',
  phone: '+62 812-3456-7890',
  city: 'Surakarta, Jawa Tengah',
  joinedAt: 'Maret 2026',
  stats: {
    kajian: 12,
    tiket: 3,
    donasi: 4,
  },
}
