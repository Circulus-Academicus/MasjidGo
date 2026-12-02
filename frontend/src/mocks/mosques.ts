import type { Mosque } from '@/types/jamaah'

/** Foto masjid untuk hero beranda. */
export const heroMosqueImage =
  'https://images.unsplash.com/photo-1591604129939-f1efa4d9f7fa?auto=format&fit=crop&w=1600&h=900&q=80'

/** Foto masjid untuk panel samping halaman autentikasi. */
export const authMosqueImage =
  'https://images.unsplash.com/photo-1584551246679-0daf3d275d0f?auto=format&fit=crop&w=1920&q=80'

/**
 * Data dummy masjid. Dipakai bersama oleh Beranda, Jelajahi, dan Detail Masjid
 * sampai endpoint masjid dari backend tersedia.
 */
export const mosques: Mosque[] = [
  {
    id: '1',
    name: 'Masjid Raya Sheikh Zayed',
    address: 'Jl. Ahmad Yani, Banjarsari, Surakarta',
    city: 'Surakarta, Jawa Tengah',
    distance: 0.8,
    facility: 'Ramah lansia & difabel',
    facilities: [
      'Ramah lansia',
      'Area parkir luas',
      'Ruang wudu',
      'Perpustakaan',
      'Akses kursi roda',
    ],
    image:
      'https://images.unsplash.com/photo-1584551246679-0daf3d275d0f?auto=format&fit=crop&w=1200&q=80',
    description:
      'Masjid ikonik di Surakarta yang menjadi tempat ibadah sekaligus pusat kegiatan keislaman masyarakat.',
    fullDescription:
      'Masjid Raya Sheikh Zayed merupakan salah satu masjid ikonik di Kota Surakarta. Selain menjadi tempat ibadah, masjid ini aktif menyelenggarakan kajian rutin, kegiatan sosial, serta pembinaan jamaah. Fasilitasnya dirancang untuk kenyamanan semua kalangan, termasuk lansia dan jamaah berkebutuhan khusus.',
    verified: true,
  },
  {
    id: '2',
    name: 'Masjid Agung Surakarta',
    address: 'Jl. Masjid Agung No. 1, Pasar Kliwon, Surakarta',
    city: 'Surakarta, Jawa Tengah',
    distance: 1.1,
    facility: 'Area parkir luas',
    facilities: ['Area parkir luas', 'Tempat wudu', 'Ruang kajian', 'Penerangan malam'],
    image:
      'https://images.unsplash.com/photo-1574246604907-db69e30ddb97?auto=format&fit=crop&w=1200&q=80',
    description:
      'Masjid bersejarah peninggalan Keraton Surakarta yang masih aktif menjadi pusat kegiatan keagamaan.',
    fullDescription:
      'Masjid Agung Surakarta merupakan masjid bersejarah peninggalan Keraton Surakarta Hadiningrat. Masjid ini aktif menyelenggarakan kegiatan ibadah, kajian rutin, pembinaan umat, serta program sosial bagi jamaah dan masyarakat sekitar.',
    verified: true,
  },
  {
    id: '3',
    name: 'Masjid Nurul Huda',
    address: 'Jl. Pajang, Laweyan, Surakarta',
    city: 'Surakarta, Jawa Tengah',
    distance: 2.4,
    facility: 'Tempat wudu luas',
    facilities: ['Tempat wudu luas', 'Ruang kelas', 'Taman bermain anak'],
    image:
      'https://images.unsplash.com/photo-1519817650390-64a93db51149?auto=format&fit=crop&w=1200&q=80',
    description: 'Masjid lingkungan dengan kegiatan kajian rutin dan pembinaan keluarga muda.',
    fullDescription:
      'Masjid Nurul Huda menjadi salah satu tempat ibadah dan kegiatan keislaman bagi masyarakat sekitar. Berbagai kegiatan rutin diselenggarakan untuk mendukung aktivitas ibadah dan kebersamaan jamaah, termasuk kajian keluarga dan pembinaan anak.',
    verified: true,
  },
  {
    id: '4',
    name: 'Masjid Al-Ikhlas',
    address: 'Jl. Kolonel Sutarto, Jebres, Surakarta',
    city: 'Surakarta, Jawa Tengah',
    distance: 3.2,
    facility: 'Ruang kajian',
    facilities: ['Ruang kajian', 'Area parkir', 'Kantin jamaah'],
    image:
      'https://images.unsplash.com/photo-1591604129939-f1efa4d9f7fa?auto=format&fit=crop&w=1200&q=80',
    description: 'Masjid dengan program kajian tematik pekanan dan layanan Jumat Berkah.',
    fullDescription:
      'Masjid Al-Ikhlas aktif mengadakan kajian tematik pekanan, program Jumat Berkah, serta kegiatan sosial untuk warga sekitar. Masjid ini membuka kesempatan bagi jamaah baru untuk terlibat dalam kegiatan komunitas.',
    verified: true,
  },
  {
    id: '5',
    name: 'Masjid Baiturrahman',
    address: 'Jl. Adi Soemarmo, Colomadu, Karanganyar',
    city: 'Karanganyar, Jawa Tengah',
    distance: 4.5,
    facility: 'Ruang kajian',
    facilities: ['Ruang kajian', 'Tempat wudu', 'Area parkir'],
    image:
      'https://images.unsplash.com/photo-1564769625905-50e93615e769?auto=format&fit=crop&w=1200&q=80',
    description: 'Masjid perjalanan dengan fasilitas musholla musafir dan kajian baâ€™da maghrib.',
    fullDescription:
      'Masjid Baiturrahman melayani jamaah di kawasan Colomadu, termasuk musafir yang melintas. Kegiatan kajian baâ€™da maghrib rutin dilaksanakan setiap pekan.',
    verified: false,
  },
  {
    id: '6',
    name: 'Masjid Al-Muhajirin',
    address: 'Jl. Mojosongo, Jebres, Surakarta',
    city: 'Surakarta, Jawa Tengah',
    distance: 6.2,
    facility: 'Tempat wudu luas',
    facilities: ['Tempat wudu luas', 'Ruang serbaguna', 'Area parkir'],
    image:
      'https://images.unsplash.com/photo-1601142634808-38923eb7c560?auto=format&fit=crop&w=1200&q=80',
    description: 'Masjid dengan kegiatan sosial dan pembinaan remaja masjid yang aktif.',
    fullDescription:
      'Masjid Al-Muhajirin memiliki program pembinaan remaja masjid, kegiatan sosial, dan kajian rutin. Fasilitas ruang serbaguna tersedia untuk kegiatan komunitas jamaah.',
    verified: true,
  },
]

export function getMosqueById(id: string): Mosque | undefined {
  return mosques.find((mosque) => mosque.id === id)
}
