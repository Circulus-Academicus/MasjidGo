import type { Donation } from '@/types/jamaah'

/** Program donasi dummy sampai modul donasi backend tersedia. */
export const donations: Donation[] = [
  {
    id: '1',
    title: 'Renovasi Fasilitas Tempat Wudu',
    organizer: 'Takmir Masjid Al-Ikhlas',
    description:
      'Revitalisasi tempat wudu dan area sanitasi untuk kenyamanan jamaah serta musafir.',
    image:
      'https://images.unsplash.com/photo-1601142634808-38923eb7c560?auto=format&fit=crop&w=1200&q=80',
    collected: 42_500_000,
    target: 60_000_000,
    donors: 412,
    daysLeft: 14,
  },
  {
    id: '2',
    title: 'Bantuan Sembako Berkah Jumat',
    organizer: 'Lembaga ZISWAF Masjid Nurul Huda',
    description: 'Paket sembako bulanan untuk 120 keluarga prasejahtera di sekitar masjid.',
    image:
      'https://images.unsplash.com/photo-1593113598332-cd288d649433?auto=format&fit=crop&w=1200&q=80',
    collected: 18_200_000,
    target: 25_000_000,
    donors: 268,
    daysLeft: 6,
  },
  {
    id: '3',
    title: 'Pembangunan Ruang Kajian',
    organizer: 'Takmir Masjid Raya Sheikh Zayed',
    description:
      'Pembangunan ruang kajian serbaguna untuk kegiatan pendidikan dan pembinaan jamaah.',
    image:
      'https://images.unsplash.com/photo-1469571486292-0ba58a3f068b?auto=format&fit=crop&w=1200&q=80',
    collected: 15_000_000,
    target: 30_000_000,
    donors: 96,
    daysLeft: 20,
  },
]

export function getDonationById(id: string): Donation | undefined {
  return donations.find((donation) => donation.id === id)
}
