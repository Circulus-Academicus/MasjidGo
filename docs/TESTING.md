# Panduan Testing & Verifikasi Kualitas Backend MasjidGo

Dokumen ini merangkum cakupan pengujian otomatis yang ada di backend MasjidGo (unit/integration test Go dan API test Bruno) serta cara menjalankannya saat demo atau evaluasi.

---

## 1. Pengujian Unit & Integrasi Go (`go test`)

Daftar file test yang tersedia di [`backend/`](../backend):

| File Test | Cakupan Pengujian |
| :--- | :--- |
| [`cmd/api/api_test.go`](../backend/cmd/api/api_test.go) | Pengujian alur endpoint API utama secara end-to-end di level HTTP handler/router. |
| [`internal/delivery/http/middleware/cors_test.go`](../backend/internal/delivery/http/middleware/cors_test.go) | Validasi header `Access-Control-Allow-Origin` untuk origin yang diizinkan. |
| [`internal/repository/redis/redis_test.go`](../backend/internal/repository/redis/redis_test.go) | Pengujian operasi Redis (flash-claim, cache, lock, blacklist). |
| [`pkg/hmac/hmac_test.go`](../backend/pkg/hmac/hmac_test.go) | Pembuatan dan validasi token QR dinamis berbasis HMAC serta kedaluwarsa window. |
| [`pkg/excel/ledger_test.go`](../backend/pkg/excel/ledger_test.go) | Parsing dan validasi file Excel impor buku kas. |
| [`pkg/storage/storage_test.go`](../backend/pkg/storage/storage_test.go) | Upload/download berkas pada penyimpanan lokal maupun S3. |
| [`pkg/validator/validator_test.go`](../backend/pkg/validator/validator_test.go) | Validasi payload struct DTO. |
| [`pkg/xendit/client_test.go`](../backend/pkg/xendit/client_test.go) | Integrasi client pembayaran Xendit. |

### Cara Menjalankan
```bash
cd backend
go test ./...
```

---

## 2. Pengujian API End-to-End dengan Bruno (`backend/bruno`)

Koleksi Bruno di [`backend/bruno/`](../backend/bruno) mencakup **101 request** dan **209 assertion** yang menguji seluruh modul secara berurutan:

| Folder | Jumlah Request | Cakupan |
| :--- | :---: | :--- |
| `01-Auth` | 17 | Register, verifikasi email, resend verification, login (takmir & admin), forgot/reset password, refresh token, profil `/me` (get, update, ganti password, masjid saya, donasi saya), logout |
| `02-Public` | 9 | Health check, jadwal sholat, kiblat, dzikir, hyperlocal feed, list masjid/event/kampanye donasi, upload publik |
| `03-Mosque` | 14 | Buat/lihat/update masjid, upload file & cover, submit/lihat/unduh dokumen KYC, undang/list/update role/hapus pengurus, approval KYC |
| `04-Events-Vouchers` | 16 | Buat/lihat/update/hapus kajian, buat/update/list voucher campaign, RSVP & batal RSVP, flash-claim voucher, QR tiket & voucher, daftar tiket/voucher saya |
| `05-Scanner` | 2 | Check-in tiket kajian dan redeem voucher via token QR |
| `06-Ledger` | 6 | Unduh template Excel, bulk import buku kas, ringkasan kas publik, list entri, jurnal balik (`reversal`), laporan keuangan |
| `07-Duty-Roster` | 5 | Set & list jadwal petugas, ajukan/setujui/list tukar jadwal |
| `08-Donation` | 10 | Buat/update/list kampanye donasi, upload cover kampanye, buat donasi (dengan `Idempotency-Key`), cek by ID & key, simulasi bayar, webhook pembayaran, list donasi masjid |
| `09-Notifications` | 3 | List notifikasi, tandai satu terbaca, tandai semua terbaca |
| `10-Admin` | 19 | List/detail/unduh/approve/reject verifikasi KYC, verifikasi langsung masjid, list/replay webhook, list/suspend/unsuspend masjid, list/block/unblock user, moderasi event (`list`/`flag`/`remove`/`restore`), statistik platform |

### Prasyarat & Cara Menjalankan
1. Jalankan PostgreSQL, Redis, dan Backend (dengan `CAPTCHA_ENABLED=false` untuk testing lokal tanpa interaksi UI reCAPTCHA, serta database sudah ter-seed).
2. Jalankan seluruh koleksi dari folder `backend/bruno`:
   ```bash
   cd backend/bruno
   bru run --env local
   ```
   *(Atau tanpa instalasi global: `bunx @usebruno/cli run --env local` / `npx @usebruno/cli run --env local`.)*

3. Hasil pengujian terakhir seluruh koleksi:
   - **Requests:** `101 / 101 Passed`
   - **Assertions:** `209 / 209 Passed`
