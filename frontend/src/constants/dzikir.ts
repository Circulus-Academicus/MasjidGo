import type { DzikirGroup, DzikirItem, TasbihPreset } from '@/types/dzikir'

/**
 * Konten dzikir & tasbih statis (bukan data pengguna). Teks Arab, terjemahan,
 * dan rujukan sebaiknya ditelaah ustaz/DKM sebelum dipublikasikan.
 */
export const defaultTasbihPreset: TasbihPreset = {
  id: 'subhanallah',
  label: 'Subhanallah',
  arabic: 'سُبْحَانَ اللّٰهِ',
  latin: 'Subhanallah',
  meaning: 'Mahasuci Allah.',
  defaultTarget: 33,
}

export const tasbihPresets: TasbihPreset[] = [
  defaultTasbihPreset,
  {
    id: 'alhamdulillah',
    label: 'Alhamdulillah',
    arabic: 'الْحَمْدُ لِلّٰهِ',
    latin: 'Alhamdulillah',
    meaning: 'Segala puji bagi Allah.',
    defaultTarget: 33,
  },
  {
    id: 'allahu-akbar',
    label: 'Allahu Akbar',
    arabic: 'اللّٰهُ أَكْبَرُ',
    latin: 'Allahu akbar',
    meaning: 'Allah Mahabesar.',
    defaultTarget: 33,
  },
  {
    id: 'tahlil',
    label: 'La ilaha illallah',
    arabic: 'لَا إِلٰهَ إِلَّا اللّٰهُ',
    latin: 'La ilaha illallah',
    meaning: 'Tidak ada tuhan selain Allah.',
    defaultTarget: 100,
  },
  {
    id: 'istighfar',
    label: 'Astaghfirullah',
    arabic: 'أَسْتَغْفِرُ اللّٰهَ',
    latin: 'Astaghfirullah',
    meaning: 'Aku memohon ampun kepada Allah.',
    defaultTarget: 33,
  },
  {
    id: 'tasbih-hamd',
    label: 'Subhanallahi wa bihamdih',
    arabic: 'سُبْحَانَ اللّٰهِ وَبِحَمْدِهِ',
    latin: 'Subhanallahi wa bihamdih',
    meaning: 'Mahasuci Allah dan segala puji bagi-Nya.',
    defaultTarget: 100,
  },
  {
    id: 'shalawat',
    label: 'Shalawat',
    arabic: 'اللّٰهُمَّ صَلِّ وَسَلِّمْ عَلٰى نَبِيِّنَا مُحَمَّدٍ',
    latin: 'Allahumma shalli wa sallim ala nabiyyina Muhammad',
    meaning: 'Ya Allah, limpahkanlah shalawat dan salam kepada Nabi kita Muhammad.',
    defaultTarget: 33,
  },
  {
    id: 'hawqalah',
    label: 'La haula wa la quwwata',
    arabic: 'لَا حَوْلَ وَلَا قُوَّةَ إِلَّا بِاللّٰهِ',
    latin: 'La haula wa la quwwata illa billah',
    meaning: 'Tiada daya dan kekuatan kecuali dengan pertolongan Allah.',
    defaultTarget: 33,
  },
  {
    id: 'bebas',
    label: 'Bebas',
    arabic: '',
    latin: 'Tanpa bacaan tertentu',
    meaning: 'Hitung dzikir apa saja yang kamu baca.',
    defaultTarget: 0,
  },
]

export const dzikirGroups: DzikirGroup[] = [
  {
    id: 'setelah-salat',
    label: 'Setelah salat',
    description: 'Bacaan yang dianjurkan setelah salat fardhu.',
  },
  {
    id: 'pagi-petang',
    label: 'Pagi & petang',
    description: 'Bacaan yang dianjurkan di waktu pagi dan petang.',
  },
]

export const dzikirItems: DzikirItem[] = [
  // ---- Setelah salat ----
  {
    id: 'istighfar-salat',
    group: 'setelah-salat',
    title: 'Istighfar',
    arabic: 'أَسْتَغْفِرُ اللّٰهَ',
    latin: 'Astaghfirullah',
    meaning: 'Aku memohon ampun kepada Allah.',
    count: 3,
    source: 'HR. Muslim',
    counterId: 'istighfar',
  },
  {
    id: 'tasbih-salat',
    group: 'setelah-salat',
    title: 'Tasbih',
    arabic: 'سُبْحَانَ اللّٰهِ',
    latin: 'Subhanallah',
    meaning: 'Mahasuci Allah.',
    count: 33,
    source: 'HR. Muslim',
    counterId: 'subhanallah',
  },
  {
    id: 'tahmid-salat',
    group: 'setelah-salat',
    title: 'Tahmid',
    arabic: 'الْحَمْدُ لِلّٰهِ',
    latin: 'Alhamdulillah',
    meaning: 'Segala puji bagi Allah.',
    count: 33,
    source: 'HR. Muslim',
    counterId: 'alhamdulillah',
  },
  {
    id: 'takbir-salat',
    group: 'setelah-salat',
    title: 'Takbir',
    arabic: 'اللّٰهُ أَكْبَرُ',
    latin: 'Allahu akbar',
    meaning: 'Allah Mahabesar.',
    count: 33,
    source: 'HR. Muslim',
    counterId: 'allahu-akbar',
  },
  {
    id: 'tahlil-salat',
    group: 'setelah-salat',
    title: 'Tahlil penutup',
    arabic:
      'لَا إِلٰهَ إِلَّا اللّٰهُ وَحْدَهُ لَا شَرِيكَ لَهُ، لَهُ الْمُلْكُ وَلَهُ الْحَمْدُ وَهُوَ عَلٰى كُلِّ شَيْءٍ قَدِيرٌ',
    latin:
      'La ilaha illallahu wahdahu la syarika lah, lahul-mulku wa lahul-hamdu wa huwa ala kulli syai-in qadir.',
    meaning:
      'Tidak ada tuhan selain Allah semata, tidak ada sekutu bagi-Nya. Milik-Nya segala kerajaan dan segala puji, dan Dia Mahakuasa atas segala sesuatu.',
    count: 1,
    source: 'HR. Muslim',
    note: 'Dibaca satu kali untuk menggenapkan hitungan menjadi seratus.',
  },

  // ---- Pagi & petang ----
  {
    id: 'ayat-kursi',
    group: 'pagi-petang',
    title: 'Ayat Kursi',
    arabic:
      'اللّٰهُ لَا إِلٰهَ إِلَّا هُوَ الْحَيُّ الْقَيُّومُ ۚ لَا تَأْخُذُهُ سِنَةٌ وَلَا نَوْمٌ ۚ لَهُ مَا فِي السَّمَاوَاتِ وَمَا فِي الْأَرْضِ ۗ مَنْ ذَا الَّذِي يَشْفَعُ عِنْدَهُ إِلَّا بِإِذْنِهِ ۚ يَعْلَمُ مَا بَيْنَ أَيْدِيهِمْ وَمَا خَلْفَهُمْ ۖ وَلَا يُحِيطُونَ بِشَيْءٍ مِنْ عِلْمِهِ إِلَّا بِمَا شَاءَ ۚ وَسِعَ كُرْسِيُّهُ السَّمَاوَاتِ وَالْأَرْضَ ۖ وَلَا يَئُودُهُ حِفْظُهُمَا ۚ وَهُوَ الْعَلِيُّ الْعَظِيمُ',
    latin:
      "Allahu la ilaha illa huwal-hayyul-qayyum. La ta'khudzuhu sinatuw wa la naum. Lahu ma fis-samawati wa ma fil-ard. Man dzal-ladzi yasyfa'u 'indahu illa bi-idznih. Ya'lamu ma baina aidihim wa ma khalfahum, wa la yuhithuna bisyai-im min 'ilmihi illa bima sya-a. Wasi'a kursiyyuhus-samawati wal-ard, wa la ya-uduhu hifzhuhuma, wa huwal-'aliyyul-'azhim.",
    meaning:
      'Allah, tidak ada tuhan selain Dia. Yang Mahahidup, Yang terus-menerus mengurus (makhluk-Nya), tidak mengantuk dan tidak tidur. Milik-Nya apa yang ada di langit dan apa yang ada di bumi. Tidak ada yang dapat memberi syafaat di sisi-Nya tanpa izin-Nya. Dia mengetahui apa yang di hadapan mereka dan apa yang di belakang mereka, dan mereka tidak mengetahui sesuatu apa pun tentang ilmu-Nya melainkan apa yang Dia kehendaki. Kursi-Nya meliputi langit dan bumi. Dan Dia tidak merasa berat memelihara keduanya, dan Dia Mahatinggi, Maha Besar.',
    count: 1,
    source: 'QS. Al-Baqarah: 255',
  },
  {
    id: 'al-ikhlas',
    group: 'pagi-petang',
    title: 'Surah Al-Ikhlas',
    arabic:
      'قُلْ هُوَ اللّٰهُ أَحَدٌ ۝ اللّٰهُ الصَّمَدُ ۝ لَمْ يَلِدْ وَلَمْ يُولَدْ ۝ وَلَمْ يَكُنْ لَهُ كُفُوًا أَحَدٌ',
    latin:
      'Qul huwallahu ahad. Allahush-shamad. Lam yalid wa lam yulad. Wa lam yakul lahu kufuwan ahad.',
    meaning:
      'Katakanlah (Muhammad), "Dialah Allah, Yang Maha Esa. Allah tempat meminta segala sesuatu. (Allah) tidak beranak dan tidak pula diperanakkan. Dan tidak ada sesuatu yang setara dengan Dia."',
    count: 3,
    source: 'QS. Al-Ikhlas',
  },
  {
    id: 'al-falaq',
    group: 'pagi-petang',
    title: 'Surah Al-Falaq',
    arabic:
      'قُلْ أَعُوذُ بِرَبِّ الْفَلَقِ ۝ مِنْ شَرِّ مَا خَلَقَ ۝ وَمِنْ شَرِّ غَاسِقٍ إِذَا وَقَبَ ۝ وَمِنْ شَرِّ النَّفَّاثَاتِ فِي الْعُقَدِ ۝ وَمِنْ شَرِّ حَاسِدٍ إِذَا حَسَدَ',
    latin:
      "Qul a'udzu birabbil-falaq. Min syarri ma khalaq. Wa min syarri ghasiqin idza waqab. Wa min syarrin-naffatsati fil-'uqad. Wa min syarri hasidin idza hasad.",
    meaning:
      'Katakanlah, "Aku berlindung kepada Tuhan yang menguasai subuh (fajar), dari kejahatan (makhluk yang) Dia ciptakan, dan dari kejahatan malam apabila telah gelap gulita, dan dari kejahatan perempuan-perempuan penyihir yang meniup pada buhul-buhul (talinya), dan dari kejahatan orang yang dengki apabila dia dengki."',
    count: 3,
    source: 'QS. Al-Falaq',
  },
  {
    id: 'an-nas',
    group: 'pagi-petang',
    title: 'Surah An-Nas',
    arabic:
      'قُلْ أَعُوذُ بِرَبِّ النَّاسِ ۝ مَلِكِ النَّاسِ ۝ إِلٰهِ النَّاسِ ۝ مِنْ شَرِّ الْوَسْوَاسِ الْخَنَّاسِ ۝ الَّذِي يُوَسْوِسُ فِي صُدُورِ النَّاسِ ۝ مِنَ الْجِنَّةِ وَالنَّاسِ',
    latin:
      "Qul a'udzu birabbin-nas. Malikin-nas. Ilahin-nas. Min syarril-waswasil-khannas. Alladzi yuwaswisu fi shudurin-nas. Minal-jinnati wan-nas.",
    meaning:
      'Katakanlah, "Aku berlindung kepada Tuhannya manusia, Raja manusia, sembahan manusia, dari kejahatan (bisikan) setan yang bersembunyi, yang membisikkan (kejahatan) ke dalam dada manusia, dari (golongan) jin dan manusia."',
    count: 3,
    source: 'QS. An-Nas',
  },
  {
    id: 'tasbih-hamd-pagi',
    group: 'pagi-petang',
    title: 'Tasbih dan tahmid',
    arabic: 'سُبْحَانَ اللّٰهِ وَبِحَمْدِهِ',
    latin: 'Subhanallahi wa bihamdih',
    meaning: 'Mahasuci Allah dan segala puji bagi-Nya.',
    count: 100,
    source: 'HR. Muslim',
    counterId: 'tasbih-hamd',
  },
  {
    id: 'perlindungan',
    group: 'pagi-petang',
    title: 'Memohon perlindungan',
    arabic: 'أَعُوذُ بِكَلِمَاتِ اللّٰهِ التَّامَّاتِ مِنْ شَرِّ مَا خَلَقَ',
    latin: "A'udzu bikalimatillahit-tammati min syarri ma khalaq.",
    meaning:
      'Aku berlindung dengan kalimat-kalimat Allah yang sempurna dari kejahatan makhluk yang Dia ciptakan.',
    count: 3,
    note: 'Umumnya dibaca di waktu petang.',
  },
  {
    id: 'shalawat-pagi',
    group: 'pagi-petang',
    title: 'Shalawat',
    arabic: 'اللّٰهُمَّ صَلِّ وَسَلِّمْ عَلٰى نَبِيِّنَا مُحَمَّدٍ',
    latin: 'Allahumma shalli wa sallim ala nabiyyina Muhammad.',
    meaning: 'Ya Allah, limpahkanlah shalawat dan salam kepada Nabi kita Muhammad.',
    count: 10,
    counterId: 'shalawat',
  },
]
