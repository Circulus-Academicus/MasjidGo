# Checklist revisi MasjidGo (gabungan dokumen revisi + review kode)

## Fase 1 — selesai
- [x] Hapus sisa template Vue (HelloWorld, TheWelcome, WelcomeItem, components/icons, stores/counter)
- [x] Hapus "Tiket Saya" dari navigasi (navbar + bottom nav), pindah ke Profil → `/profil/tiket`
- [x] Tautan lama `/tiket` dan `/tiket/:id` otomatis diarahkan (redirect)
- [x] Rute `/kiblat` dipindah di atas catch-all + diberi judul
- [x] Donasi: kategori dihapus (type, mock, kartu, detail)
- [x] Donasi: saluran hanya QRIS (Transfer Bank & E-Wallet dihapus), QRIS tampil langsung di modal
- [x] Donasi: istilah "infaq" diganti "donasi" di seluruh UI
- [x] Perbaikan bug: input "Nominal lain" (type=number) sebelumnya memanggil `.trim()` pada angka

## Fase 2 — Tiket (kajian + Jumat Berkah) + Dzikir & Tasbih — selesai
- [x] Model + mock data Jumat Berkah (data dummy, siap diganti API)
- [x] Menu "Jadwal Kajian" → "Tiket": halaman jelajah dengan pilihan Kajian / Jumat Berkah (`/tiket?jenis=...`)
- [x] Detail Jumat Berkah (`/jumat-berkah/:id`) + kartu daftar
- [x] Opsi Jumat Berkah di Akses Cepat (beranda)
- [x] Detail masjid: tab Kajian | Jumat Berkah | Donasi
- [x] Store tiket & kegiatan: daftar kajian / ambil kupon membuat tiket di Tiket Saya, kuota bertambah, cegah daftar ganda
- [x] Tanggal ISO + status kegiatan/tiket dihitung otomatis dari tanggal
- [x] Angka "Tiket aktif" di Profil diambil dari store
- [x] Modal pendaftaran dibuat satu untuk Kajian & Jumat Berkah (`EventRegistrationModal`)
- [x] Dzikir & Tasbih (`/dzikir`): tasbih digital (target 33/99/100/bebas, tersimpan di perangkat) + dzikir harian

## Fase 3 — Akun — selesai
- [x] Store auth (sesi tersimpan di perangkat; kata sandi tidak pernah disimpan) + service dummy siap diganti API
- [x] Route guard: Profil, Tiket Saya, Detail Tiket butuh login; halaman masuk/daftar tidak untuk yang sudah masuk
- [x] Setelah login kembali ke halaman asal (`?redirect=`), aman dari open redirect
- [x] Daftar kajian / ambil kupon butuh login (tamu diarahkan ke halaman masuk)
- [x] Profil: ganti kata sandi
- [x] Login: tombol "Lupa password?" + halaman `/lupa-password` dan `/reset-password`
- [x] Header & beranda mengikuti sesi (tamu: tombol Masuk/Daftar); edit profil kini ikut mengubah nama di header
- [x] Komponen `PasswordInput` (lihat/sembunyikan sandi) menggantikan kode duplikat di tiap form

## Fase 4 — Pengajuan masjid — selesai (sisi jamaah saja)
- [x] Profil: kartu "Daftarkan masjid sekarang" + halaman formulir `/profil/daftarkan-masjid`
- [x] Formulir: nama masjid, alamat, kota, nama pengurus, telepon, bukti kepengurusan (PDF/JPG/PNG, maks 5 MB), catatan
- [x] Setelah mengajukan: status "Menunggu Verifikasi" + tombol "Buka dashboard takmir" (link keluar, `VITE_TAKMIR_URL`)
- [x] Batalkan pengajuan (konfirmasi dua ketukan); bisa mengajukan kembali bila ditolak
- [x] Pengajuan per akun, tersimpan di perangkat sampai API tersedia
- Di luar cakupan: dashboard takmir dan admin (perubahan status dilakukan di backend)

## Fase 5 — Rapikan — selesai
- [x] `ProfileSettingModal` dipecah: `ProfileEditForm`, `NotificationSettingsPanel`, `HelpPanel`, `AboutPanel`, `ChangePasswordForm` + `ModalHeader` bersama (181 → 71 baris)
- [x] `AppHeader` dipecah: `DesktopNav`, `HeaderAccountActions`, composable `useDropdownMenu`; notifikasi pindah ke `mocks/notifications.ts` (227 → 46 baris)
- [x] `TicketDetailView` dipecah: `TicketHero`, `TicketInfoItem`, `TicketQrCard` (200 → 118 baris)
- [x] `QiblaView` → composable `useQibla`; rumus sensor jadi `headingFromOrientation` yang bisa dites (173 → 85 baris)
- [x] Vitest: konfigurasi + 92 tes untuk `utils/` (validasi, tanggal, status kegiatan, waktu salat, kiblat, integritas data dummy)
- [x] Dockerfile: dependensi dari `bun.lock` (terkunci), `--build-arg VITE_TAKMIR_URL`, `.dockerignore`
- [x] nginx: container tetap bisa start tanpa backend, gzip, cache aset, `index.html` tanpa cache
- [x] README ditulis ulang untuk project ini
- [ ] Belum: tes store/komponen, E2E, CI
