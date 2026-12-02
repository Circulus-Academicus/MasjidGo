# Panduan Demo Lengkap MasjidGo (Area Surakarta / Solo)

Dokumen ini berisi daftar akun demo, ringkasan data awal (*seed*), cara menjalankan seeder secara idempoten, serta urutan skenario pengujian fitur saat presentasi.

---

## 1. Cara Menjalankan Seeder

Seeder ditulis pada [`backend/cmd/seed/main.go`](../backend/cmd/seed/main.go) dan bersifat **100% idempoten** (aman dijalankan berulang kali tanpa menimbulkan duplikasi data atau error *constraint*).

Pastikan PostgreSQL lokal sudah berjalan (sesuai konfigurasi `.env`, default `localhost:5433`), lalu jalankan:

```bash
cd backend
go run ./cmd/seed
```

Seeder akan otomatis:
1. Menjalankan `AutoMigrate` (skema migrasi `000001` hingga `000008`).
2. Mengisi data akun, masjid & KYC, program donasi & transaksi **Xendit QRIS**, kajian & RSVP, voucher Jumat Berkah, buku kas operasional, serta notifikasi.

---

## 2. Daftar Akun Demo

Seluruh akun menggunakan kata sandi seragam: **`DemoMasjidGo123!`**

| Peran / Skenario | Nama | Email | No. HP | Status Akun | Status Email | Keterangan Demo |
| :--- | :--- | :--- | :--- | :--- | :--- | :--- |
| **Admin Pusat** | Admin Pusat MasjidGo | `admin@masjidgo.id` | `+6281100000001` | `active` | Terverifikasi | Approval KYC masjid, moderasi kajian, blokir user, log webhook Xendit |
| **Takmir (Verified)** | H. Muhammad Ridwan | `takmir.agung@masjidgo.id` | `+6281100000002` | `active` | Terverifikasi | Pemilik **Masjid Agung Keraton Surakarta** & **Masjid Fatimah Laweyan** |
| **Takmir (Verified)** | Ustadz Hanif Prasetyo | `takmir.sheikhzayed@masjidgo.id` | `+6281100000003` | `active` | Terverifikasi | Pemilik **Masjid Raya Sheikh Zayed Solo** |
| **Takmir (Pending KYC)** | Bapak Hendra Wijaya | `takmir.alikhlas@masjidgo.id` | `+6281100000004` | `active` | Terverifikasi | Pemilik **Masjid Al-Ikhlas Jebres** (`pending`) & **Musholla Nurul Huda** (`rejected`) |
| **Jamaah Aktif 1** | Budi Santoso | `budi.santoso@masjidgo.id` | `+6281200000001` | `active` | Terverifikasi | Punya riwayat donasi `paid`/`pending`, tiket kajian siap scan, dan voucher `claimed`/`redeemed` |
| **Jamaah Aktif 2** | Siti Aminah | `siti.aminah@masjidgo.id` | `+6281200000002` | `active` | Terverifikasi | Punya riwayat donasi `paid`/`pending`, tiket kajian siap scan, dan voucher `claimed`/`redeemed` |
| **Jamaah Aktif 3** | Ahmad Fauzi | `ahmad.fauzi@masjidgo.id` | `+6281200000003` | `active` | Terverifikasi | Punya riwayat donasi `paid`/`expired`, tiket kajian siap scan, dan voucher `claimed` |
| **Jamaah Nonaktif** | Akun Jamaah Nonaktif | `jamaah.blocked@masjidgo.id` | `+6281200000004` | `blocked` | Terverifikasi | Uji penolakan login untuk akun yang diblokir (`USER_BLOCKED`) |
| **Jamaah Uji Email** | Rizky Pratama | `jamaah.unverified@masjidgo.id` | `+6281200000005` | `active` | **Belum Terverifikasi** | Uji penolakan login untuk akun yang belum verifikasi email |

---

## 3. Ringkasan Data Seed (Surakarta & Sekitarnya)

### A. Masjid & Status KYC
1. **Masjid Agung Keraton Surakarta** (`verified`) — Jl. Masjid No. 1, Kauman, Surakarta (`-7.575489, 110.826152`)
2. **Masjid Raya Sheikh Zayed Solo** (`verified`) — Jl. Ahmad Yani No. 128, Gilingan, Surakarta (`-7.552968, 110.829524`)
3. **Masjid Fatimah Laweyan** (`verified`) — Jl. Dr. Rajiman No. 412, Laweyan, Surakarta (`-7.572145, 110.799812`)
4. **Masjid Al-Ikhlas Jebres** (`pending` / `submitted`) — Jl. Ir. Sutami No. 56, Jebres, Surakarta *(siap di-approve Admin saat demo)*
5. **Musholla Nurul Huda Kartasura** (`pending` / `rejected`) — Jl. Ahmad Yani Km 10, Kartasura *(memiliki catatan penolakan KYC)*

### B. Kampanye Donasi & Transaksi (Xendit QRIS Only)
Seluruh transaksi pembayaran menggunakan `gateway_provider = 'xendit'` dengan format referensi Xendit (`qr_xendit_solo_*`) dan log webhook `xendit`.
1. **Renovasi Atap Pendopo & Karpet Utama Masjid Agung** (`active`) — Terkumpul Rp 2.500.000 / Rp 50.000.000 (5% — baru mulai)
2. **Pengadaan Air Minum & Layanan Jamaah Lansia** (`active`) — Terkumpul Rp 14.000.000 / Rp 20.000.000 (70% terkumpul)
3. **Beasiswa Santri Tahfidz & TPA Laweyan** (`active`) — Terkumpul Rp 13.800.000 / Rp 15.000.000 (92% — hampir penuh)
4. **Santunan Yatim Piatu & Dhuafa Kauman 1447H** (`completed`) — Terkumpul Rp 10.000.000 / Rp 10.000.000 (100% selesai)

### C. Jadwal Kajian & RSVP
1. **Kajian Subuh: Tadabbur Surat Al-Kahfi** (Masjid Agung, H+2) — Kuota 100, terisi 2 *(kuota tersedia)*
2. **Bedah Buku Fiqih Muamalah Kontemporer** (Masjid Sheikh Zayed, H+5) — Kuota 3, terisi 2 *(hampir penuh)*
3. **Workshop Tahsin & Tajwid Bersanad** (Masjid Fatimah Laweyan, H+7) — Kuota 2, terisi 2 *(kuota habis)*
4. **Kajian Akbar Menyambut Ramadhan 1447H** (Masjid Agung, H-7) — Status `closed`, peserta sudah `checked_in`

### D. Voucher / Jumat Berkah
1. **Kupon Sarapan Pagi Jamaah Kajian Subuh** (terkait Kajian Subuh, Masjid Agung) — Kuota 50, diklaim 2 (`budi.santoso` `claimed`, `siti.aminah` `redeemed`)
2. **Nasi Kotak Jumat Berkah Masjid Sheikh Zayed** (*standalone*, tanpa event) — Kuota 100, diklaim 2 (`ahmad.fauzi` `claimed`, `budi.santoso` `redeemed`)
3. **Paket Takjil & Minuman Sehat Laweyan** (*standalone*, tanpa event) — Kuota 40, diklaim 1 (`siti.aminah` `claimed`)

---

## 4. Urutan Langkah Pengujian Saat Presentasi

### Skenario 1: Alur Jamaah (Eksplorasi, Donasi Xendit, Kajian & Voucher)
1. **Eksplorasi Publik (Tanpa Login)**:
   - Buka halaman beranda / daftar masjid, tunjukkan 3 masjid terverifikasi di peta/daftar area Surakarta beserta progres kampanye donasi dan jadwal kajian.
   - Uji **Donasi Anonim** pada kampanye *Renovasi Atap Pendopo* -> sistem menghasilkan QRIS Xendit.
2. **Login Jamaah (`budi.santoso@masjidgo.id` / `DemoMasjidGo123!`)**:
   - Buka **Riwayat Donasi**: tunjukkan transaksi `paid` dan `pending` (Xendit QRIS).
   - Buka **Tiket Kajian Saya**: tunjukkan tiket aktif QR dinamis untuk *Kajian Subuh: Tadabbur Surat Al-Kahfi* (siap di-scan) dan riwayat hadir pada *Kajian Akbar*.
   - Buka **Voucher Jumat Berkah**: tunjukkan kupon *Kupon Sarapan Pagi* berstatus `claimed` (siap di-scan) dan kupon *Nasi Kotak Sheikh Zayed* berstatus `redeemed`.
   - Uji daftar ke kajian *Bedah Buku Fiqih Muamalah* (atau *Workshop Tahsin* untuk menunjukkan validasi kuota penuh).

### Skenario 2: Alur Takmir (Kelola Masjid, Buku Kas & Scan QR)
1. **Login Takmir (`takmir.agung@masjidgo.id` / `DemoMasjidGo123!`)**:
   - Buka **Dashboard Takmir** untuk **Masjid Agung Keraton Surakarta**.
   - Buka **Transparansi Buku Kas / Keuangan**: tunjukkan grafik/ringkasan pemasukan (termasuk donasi online Xendit yang otomatis masuk & infaq tromol) serta pengeluaran operasional masjid.
   - Tambahkan 1 catatan pemasukan tromol atau pengeluaran baru, lalu periksa perubahan saldo.
   - Buka **Scanner QR** dan scan QR tiket kajian milik `budi.santoso@masjidgo.id` (atau voucher `claimed` miliknya) -> status berubah menjadi `checked_in` / `redeemed`.

### Skenario 3: Alur Admin Pusat (Approval KYC, Manajemen User & Webhook Xendit)
1. **Login Admin (`admin@masjidgo.id` / `DemoMasjidGo123!`)**:
   - Buka menu **Verifikasi Masjid (KYC)**:
     * Tunjukkan **Musholla Nurul Huda Kartasura** yang berstatus `rejected` beserta catatan penolakannya.
     * Setujui (**Approve**) pengajuan **Masjid Al-Ikhlas Jebres** yang berstatus `pending`.
   - Buka menu **Manajemen Pengguna**:
     * Tunjukkan akun `jamaah.blocked@masjidgo.id` berstatus `blocked`.
   - Buka menu **Webhook Log**:
     * Tunjukkan daftar webhook Xendit QRIS (`provider = xendit`, `process_status = processed`).

### Skenario 4: Pengujian Keamanan / Negative Cases
1. Coba login dengan `jamaah.blocked@masjidgo.id` -> sistem menolak dengan pesan akun diblokir (`403 USER_BLOCKED`).
2. Coba login dengan `jamaah.unverified@masjidgo.id` -> sistem menolak karena email belum diverifikasi.
