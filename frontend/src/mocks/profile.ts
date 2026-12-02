import type { JamaahProfile } from '@/types/jamaah'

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
