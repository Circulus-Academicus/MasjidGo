import type { TicketSeed } from '@/types/jamaah'
import { addDays, fridayISO } from '@/utils/date'
import { makeBookingCode } from '@/utils/event'

/**
 * Tiket dummy milik jamaah. `eventId` menunjuk ke kajian / Jumat Berkah
 * di mocks terkait; status tiket dihitung dari tanggal.
 */
const kajianTodayDate = addDays(0)
const kajianNextDate = addDays(9)
const kajianPastDate = addDays(-10)
const jumatNextDate = fridayISO(0)
const jumatPastDate = fridayISO(-1)

export const ticketSeeds: TicketSeed[] = [
  {
    id: '1',
    title: 'Meneladani Akhlak Rasulullah',
    subtitle: 'Kajian Tematik Akhlak',
    mosque: 'Masjid Al-Ikhlas',
    dateISO: kajianTodayDate,
    time: '08.00â€“10.00 WIB',
    bookingCode: makeBookingCode('KJ', kajianTodayDate, 1),
    category: 'Kajian',
    eventId: '1',
    location: 'Aula Utama Masjid Al-Ikhlas, Surakarta',
    description:
      'Kajian tentang meneladani akhlak Rasulullah dalam kehidupan sehari-hari, bersama Ustaz Ahmad Fauzi.',
  },
  {
    id: '2',
    title: 'Membangun Keluarga Sakinah',
    subtitle: 'Keluarga',
    mosque: 'Masjid Agung Surakarta',
    dateISO: kajianNextDate,
    time: '19.30â€“21.00 WIB',
    bookingCode: makeBookingCode('KJ', kajianNextDate, 2),
    category: 'Kajian',
    eventId: '4',
    location: 'Aula Utama Masjid Agung Surakarta, Surakarta',
    description:
      'Kajian mengenai membangun keluarga harmonis sesuai tuntunan Islam, bersama Ustaz Ahmad Fauzi.',
  },
  {
    id: '3',
    title: 'Menjadi Muslim Produktif',
    subtitle: 'Motivasi',
    mosque: 'Masjid Raya Sheikh Zayed',
    dateISO: kajianPastDate,
    time: '13.00â€“15.00 WIB',
    bookingCode: makeBookingCode('KJ', kajianPastDate, 3),
    category: 'Kajian',
    eventId: '6',
    location: 'Ruang Utama Lantai 1, Surakarta',
    description:
      'Kajian tentang mengelola waktu dan meningkatkan produktivitas sebagai seorang muslim.',
  },
  {
    id: '4',
    title: 'Paket Nasi Berkah',
    subtitle: 'Sedekah Makanan Jamaah',
    mosque: 'Masjid Agung Surakarta',
    dateISO: jumatNextDate,
    time: '12.30â€“13.15 WIB',
    bookingCode: makeBookingCode('JB', jumatNextDate, 4),
    category: 'Jumat Berkah',
    eventId: '1',
    location: 'Serambi Masjid Agung Surakarta',
    description:
      'Kupon pengambilan paket makanan dalam kegiatan Jumat Berkah untuk jamaah dan warga sekitar.',
  },
  {
    id: '5',
    title: 'Paket Makan Siang',
    subtitle: 'Sedekah Makanan Jamaah',
    mosque: 'Masjid Al-Ikhlas',
    dateISO: jumatPastDate,
    time: '12.00â€“13.00 WIB',
    bookingCode: makeBookingCode('JB', jumatPastDate, 5),
    category: 'Jumat Berkah',
    eventId: '4',
    location: 'Aula Masjid Al-Ikhlas, Surakarta',
    description: 'Kupon pengambilan paket makan siang dalam kegiatan Jumat Berkah.',
  },
]
