# MasjidGo · Portal Admin (Vue 3)

Frontend Portal Admin Pusat MasjidGo. Vue 3 + TypeScript + Vite + Vue Router.

## Menjalankan
```bash
npm install
npm run dev      # http://localhost:5173
npm run build    # cek tipe (vue-tsc) + build produksi
```
Login: isi bebas lalu klik **Masuk** (belum terhubung ke backend).

## Dua portal dalam satu aplikasi
| Portal | Rute | Untuk | Perangkat |
|---|---|---|---|
| Admin Pusat | `/admin/...` | Verifikasi KYC, Moderasi, Masjid, Webhook | Desktop (min. 1280px) |
| Takmir | `/takmir/...` | Ringkasan, Kajian, Jumat Berkah, Scan, Kas & Laporan, Petugas, Panitia, Donasi, Pengaturan | HP (bottom nav) dan desktop (sidebar) |

Login: pilih **Admin Pusat** atau **Takmir** di halaman login (khusus demo). Pada sistem sungguhan portal ditentukan
dari akun: `system_role` di JWT untuk admin, dan `mosque_members` (`/me/mosques`) untuk takmir.
Penjaga rute di `router.ts` hanya untuk kenyamanan UI; hak akses wajib dicek di server.

## Struktur
```
src/
  main.ts, App.vue, router.ts     # entry + rute + penjaga role
  store.ts / tkStore.ts           # state admin / state takmir
  data.ts                         # data dummy admin
  assets/
    base.css                      # font, Tailwind, reset global
    admin.css                     # gaya portal admin  -> otomatis diberi awalan .adm
    takmir.css                    # gaya portal takmir -> otomatis diberi awalan .tk
  components/, views/             # portal admin
  tk/                             # portal takmir (TakmirLayout, TkSummary, TkKyc, TkKajian, TkScan, TkCash, ...)
postcss.config.js                 # memberi awalan .adm / .tk agar kelas yang sama (.card, .btn, ...) tidak bentrok
```

## Menjalankan
```bash
npm install
npm run dev      # http://localhost:5173
npm run build    # cek tipe (vue-tsc) + build produksi
```

## Catatan fitur
- Admin: Ulang Replay hanya untuk webhook Gagal; Tolak/Tandai/Hapus wajib alasan; Bekukan masjid wajib ketik nama.
- Takmir: Buku Kas tanpa Edit/Hapus (hanya Koreksi dengan catatan wajib); entri otomatis tidak bisa dikoreksi;
  mode Offline menonaktifkan Scan dan aksi uang; kartu terkunci mengarah ke status KYC.
- Tombol "Pratinjau"/"Mode Offline" hanya untuk demo state Memuat / Kosong / Error.

## Galeri layar untuk Figma
Buka `http://localhost:5173/#/galeri` (Admin, lebar 1440) atau `http://localhost:5173/#/galeri?portal=takmir`
(Takmir; lebar mengikuti jendela browser: 1440 untuk desktop, 390 untuk mobile).
Semua layar tampil berurutan, satu layar satu frame berlabel, tanpa perlu login. Tangkap sekali dengan html.to.design.
