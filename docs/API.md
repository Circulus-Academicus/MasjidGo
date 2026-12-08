# Dokumentasi API MasjidGo

Dokumentasi ini merangkum seluruh endpoint HTTP pada backend MasjidGo berdasarkan definisi router di [`backend/cmd/api/main.go`](../backend/cmd/api/main.go).

---

## Base URL

- **Lokal (Go / binary):** `http://localhost:8080`
- **Docker Compose (`docker-compose.yml`):** `http://localhost:8082` (atau sesuai `BACKEND_PORT`)
- **Prefix API:** `/api/v1`

---

## Autentikasi & Header Umum

| Header | Keterangan |
| :--- | :--- |
| `Authorization` | `Bearer <access_token>` untuk endpoint yang memerlukan login (`Protected` / `OptionalAuth`). |
| `Content-Type` | `application/json` atau `multipart/form-data` (untuk upload berkas). |
| `X-Captcha-Token` | Wajib pada `register`, `resend-verification`, `login`, dan donasi anonim jika `CAPTCHA_ENABLED=true` (dapat juga dikirim di body JSON sebagai `captcha_token`). |
| `Idempotency-Key` | Wajib pada `POST /api/v1/donations` untuk mencegah duplikasi transaksi. |
| `X-Callback-Signature` / `x-callback-token` | Verifikasi signature/token webhook pembayaran (`X-Gateway-Provider`, `X-Event-Id`). |

---

## Format Respons Standar

### Sukses (`200 OK`, `201 Created`)
```json
{
  "data": { ... },
  "meta": {
    "next_cursor": "..."
  }
}
```
*(Field `meta` hanya muncul pada endpoint dengan pagination cursor.)*

### Error (`4xx` / `5xx`)
```json
{
  "error": {
    "code": "ERROR_CODE",
    "message": "Pesan kesalahan",
    "details": {}
  }
}
```

---

## 1. Health

| Method | Path | Auth | Keterangan |
| :--- | :--- | :--- | :--- |
| `GET` | `/health` | Publik | Cek status server (`status`, `app`, `time`). |

---

## 2. Auth (`/api/v1/auth`)

| Method | Path | Auth | Keterangan |
| :--- | :--- | :--- | :--- |
| `POST` | `/api/v1/auth/register` | Publik (CAPTCHA) | Registrasi akun baru (`name`, `phone`, `email`, `password`). |
| `GET` | `/api/v1/auth/verify-email?token=...` | Publik | Verifikasi email via query param `token`. |
| `POST` | `/api/v1/auth/verify-email` | Publik | Verifikasi email via JSON body (`token`). |
| `POST` | `/api/v1/auth/resend-verification` | Publik (CAPTCHA) | Kirim ulang email verifikasi (`email`). |
| `POST` | `/api/v1/auth/login` | Publik (CAPTCHA) | Login dengan `email` atau `phone` + `password`. Mengembalikan `access_token`, `refresh_token`, `user`. |
| `POST` | `/api/v1/auth/refresh` | Publik | Perbarui `access_token` menggunakan `refresh_token`. |
| `POST` | `/api/v1/auth/logout` | Publik / Bearer | Menutup sesi & mem-blacklist token (`refresh_token` opsional di body). |
| `POST` | `/api/v1/auth/forgot-password` | Publik | Kirim token reset password ke `email`. |
| `POST` | `/api/v1/auth/reset-password` | Publik | Reset password menggunakan `token` dan `new_password`. |

---

## 3. Profil & Akun Saya (`/api/v1/me`)

Semua endpoint di bawah ini memerlukan **Bearer Token**.

| Method | Path | Keterangan |
| :--- | :--- | :--- |
| `GET` | `/api/v1/me` | Ambil profil user yang sedang login. |
| `PATCH` | `/api/v1/me` | Perbarui profil (`name`, `email`, `last_lat`, `last_lng`). |
| `PUT` | `/api/v1/me/password` | Ganti kata sandi (`old_password`, `new_password` min 8 karakter). |
| `GET` | `/api/v1/me/mosques` | Daftar masjid di mana user terdaftar sebagai pengurus/anggota. |
| `GET` | `/api/v1/me/tickets` | Daftar tiket/registrasi kajian milik user. |
| `GET` | `/api/v1/me/vouchers` | Daftar voucher Jumat Berkah yang sudah diklaim user. |
| `GET` | `/api/v1/me/donations` | Riwayat donasi milik user (query: `limit`, `offset`). |
| `GET` | `/api/v1/me/notifications` | Daftar notifikasi user & `unread_count` (query: `limit`, `cursor`). |
| `PATCH` | `/api/v1/me/notifications/:id/read` | Tandai satu notifikasi telah dibaca. |
| `POST` | `/api/v1/me/notifications/read-all` | Tandai seluruh notifikasi telah dibaca. |

---

## 4. Publik, Jadwal Sholat & Upload

| Method | Path | Auth | Keterangan |
| :--- | :--- | :--- | :--- |
| `GET` | `/api/v1/prayer-times` | Publik | Jadwal sholat (query: `lat`, `lng`, `date` format `YYYY-MM-DD`). |
| `GET` | `/api/v1/qibla` | Publik | Arah kiblat dalam derajat (query: `lat`, `lng`). |
| `GET` | `/api/v1/dzikir` | Publik | Bacaan dzikir (query: `slot`: `pagi` / `petang`). |
| `GET` | `/api/v1/feed` | Publik | Feed masjid & kajian terdekat (query: `lat`, `lng`, `radius_km`). |
| `POST` | `/api/v1/upload` | Optional Auth | Upload berkas (`multipart/form-data` field `file` / `document` / `sk_document`). |

---

## 5. Masjid, Verifikasi KYC & Pengurus (`/api/v1/mosques`)

### Publik & Detail
| Method | Path | Auth | Keterangan |
| :--- | :--- | :--- | :--- |
| `GET` | `/api/v1/mosques` | Publik | Cari/daftar masjid terverifikasi (query: `lat`, `lng`, `radius_km`, `q`, `limit`). |
| `GET` | `/api/v1/mosques/:id` | Optional Auth | Detail masjid (masjid belum terverifikasi hanya terlihat oleh anggota/admin). |
| `GET` | `/api/v1/mosques/:id/donation-campaigns` | Publik | Daftar kampanye donasi milik masjid. |
| `GET` | `/api/v1/mosques/:id/ledger/summary` | Publik | Ringkasan kas publik masjid. |

### Manajemen Takmir (Bearer Token + Mosque Role)
| Method | Path | Role Masjid | Keterangan |
| :--- | :--- | :--- | :--- |
| `POST` | `/api/v1/mosques` | User login | Daftarkan masjid baru (pembuat otomatis menjadi `owner`). |
| `POST` | `/api/v1/mosques/upload` | User login | Upload dokumen/berkas masjid (`multipart/form-data` field `file`). |
| `PATCH` | `/api/v1/mosques/:id` | `owner`, `treasurer` | Perbarui informasi masjid. |
| `POST` | `/api/v1/mosques/:id/cover` | `owner`, `treasurer`, `committee` | Upload foto sampul masjid (`JPG`/`PNG`/`WebP`, maks 5 MB, field `file`/`cover`/`image`). |
| `POST` | `/api/v1/mosques/:id/verification` | `owner` | Ajukan verifikasi KYC (`sk_document_url`, `dmi_number`). |
| `GET` | `/api/v1/mosques/:id/verification` | `owner` | Lihat status & detail verifikasi KYC masjid. |
| `GET` | `/api/v1/mosques/:id/verification/document` | `owner` | Unduh dokumen KYC (query `presign=true` jika menggunakan S3). |
| `GET` | `/api/v1/mosques/:id/members` | Anggota masjid | Daftar pengurus/anggota masjid. |
| `POST` | `/api/v1/mosques/:id/members` | `owner` | Undang pengurus berdasarkan `phone`/`email` dan `member_role`. |
| `PATCH` | `/api/v1/mosques/:id/members/:user_id` | `owner` | Ubah peran pengurus (`member_role`). |
| `DELETE` | `/api/v1/mosques/:id/members/:user_id` | `owner` | Hapus pengurus dari masjid. |

---

## 6. Kajian / Event & Registrasi

| Method | Path | Auth / Role | Keterangan |
| :--- | :--- | :--- | :--- |
| `GET` | `/api/v1/events` | Optional Auth | Daftar event/kajian (query: `mosque_id`, `status`, `limit`, `cursor`). |
| `GET` | `/api/v1/events/:id` | Optional Auth | Detail event/kajian. |
| `POST` | `/api/v1/events/:id/registrations` | Bearer | RSVP / daftar ke kajian (alias: `POST /api/v1/events/:id/rsvp`). |
| `DELETE` | `/api/v1/events/:id/registrations` | Bearer | Batalkan pendaftaran kajian. |
| `GET` | `/api/v1/registrations/:id/qr` | Bearer | Ambil token QR dinamis tiket kajian. |
| `POST` | `/api/v1/mosques/:id/events` | `owner`, `committee` | Buat event/kajian baru (`title`, `speaker`, `starts_at`, `quota`, `status`). |
| `PATCH` | `/api/v1/mosques/:id/events/:eid` | `owner`, `committee` | Perbarui detail event/kajian. |
| `DELETE` | `/api/v1/mosques/:id/events/:eid` | `owner`, `committee` | Batalkan/hapus event/kajian. |
| `GET` | `/api/v1/mosques/:id/events/:eid/registrations` | `owner`, `committee` | Daftar peserta yang mendaftar di kajian. |

---

## 7. Voucher / Jumat Berkah

| Method | Path | Auth / Role | Keterangan |
| :--- | :--- | :--- | :--- |
| `GET` | `/api/v1/mosques/:id/voucher-campaigns` | Optional Auth / Anggota | Daftar kampanye voucher milik masjid. |
| `POST` | `/api/v1/mosques/:id/events/:eid/voucher-campaign` | `owner`, `committee` | Buat kampanye voucher terhubung ke event. |
| `POST` | `/api/v1/mosques/:id/voucher-campaigns` | `owner`, `committee` | Buat kampanye voucher masjid (standalone / event). |
| `PATCH` | `/api/v1/mosques/:id/voucher-campaigns/:cid` | `owner`, `committee` | Perbarui kampanye voucher. |
| `POST` | `/api/v1/vouchers/campaigns/:id/claims` | Bearer | Flash-claim voucher (alias: `POST /api/v1/vouchers/claim`, `POST /api/v1/voucher-campaigns/:id/claim`). |
| `GET` | `/api/v1/vouchers/claims/:id/qr` | Bearer | Ambil token QR dinamis untuk penukaran voucher. |

---

## 8. Scanner (Takmir & Petugas Lapangan)

Memerlukan **Bearer Token**.

| Method | Path | Keterangan |
| :--- | :--- | :--- |
| `POST` | `/api/v1/scan/checkin` | Check-in tiket kajian menggunakan token QR. |
| `POST` | `/api/v1/scan/redeem` | Penukaran (redeem) voucher Jumat Berkah menggunakan token QR. |

---

## 9. Buku Kas (Ledger) & Laporan Keuangan

Semua endpoint manajemen kas di bawah ini memerlukan **Bearer Token** dan peran masjid yang sesuai.

| Method | Path | Role Masjid | Keterangan |
| :--- | :--- | :--- | :--- |
| `GET` | `/api/v1/mosques/:id/ledger/template` | `owner`, `treasurer` | Unduh template Excel Buku Kas (`.xlsx`). |
| `POST` | `/api/v1/mosques/:id/ledger/import` | `owner`, `treasurer` | Bulk import entri kas dari file Excel (`multipart/form-data` field `file`). |
| `GET` | `/api/v1/mosques/:id/ledger` | Anggota masjid | Daftar entri kas (query: `start_date`, `end_date`, `limit`, `offset`). |
| `POST` | `/api/v1/mosques/:id/ledger/:lid/reversal` | `owner`, `treasurer` | Buat jurnal balik (reversal) untuk entri kas tertentu. |
| `GET` | `/api/v1/mosques/:id/reports` | Anggota masjid | Laporan keuangan (query: `period` default `monthly`, `date`, `format` default `json`). |

---

## 10. Jadwal Petugas (Duty Roster) & Tukar Jadwal

| Method | Path | Auth / Role | Keterangan |
| :--- | :--- | :--- | :--- |
| `GET` | `/api/v1/mosques/:id/duty-rosters` | Bearer | Daftar jadwal petugas (query: `start_date`, `end_date`). |
| `PUT` | `/api/v1/mosques/:id/duty-rosters` | `owner`, `committee` | Tetapkan / perbarui jadwal petugas masjid. |
| `GET` | `/api/v1/mosques/:id/duty-swaps` | Anggota masjid | Daftar pengajuan tukar jadwal petugas. |
| `POST` | `/api/v1/duty-rosters/:id/swaps` | Bearer | Ajukan permintaan tukar jadwal petugas. |
| `PATCH` | `/api/v1/duty-swaps/:id` | Bearer | Setujui atau tolak permintaan tukar jadwal. |

---

## 11. Donasi & Payment Webhook

| Method | Path | Auth / Role | Keterangan |
| :--- | :--- | :--- | :--- |
| `GET` | `/api/v1/donation-campaigns` | Publik | Daftar kampanye donasi publik dari masjid terverifikasi. |
| `POST` | `/api/v1/donations` | Optional Auth + `Idempotency-Key` | Buat transaksi donasi (`campaign_id`, `amount`, `channel`). |
| `GET` | `/api/v1/donations/:id` | Bearer | Detail status donasi. |
| `GET` | `/api/v1/donations/by-key/:idempotency_key` | Publik | Cek donasi berdasarkan `Idempotency-Key`. |
| `POST` | `/api/v1/donations/:id/simulate` | Optional Auth | Simulasikan pembayaran donasi (mode dev/testing). |
| `POST` | `/api/v1/mosques/:id/donation-campaigns` | `owner`, `treasurer` | Buat kampanye donasi baru. |
| `PATCH` | `/api/v1/mosques/:id/donation-campaigns/:cid` | `owner`, `treasurer` | Perbarui kampanye donasi (`JSON` atau `multipart/form-data`). |
| `POST` | `/api/v1/mosques/:id/donation-campaigns/:cid/cover` | `owner`, `treasurer` | Upload foto sampul kampanye donasi. |
| `GET` | `/api/v1/mosques/:id/donations` | `owner`, `treasurer` | Daftar donasi masuk untuk masjid (query: `limit`, `offset`). |
| `POST` | `/api/v1/webhooks/payment` | Webhook Signature/Token | Callback pembayaran dari payment gateway (alias: `POST /api/v1/webhooks/xendit`). |

---

## 12. Admin Pusat (`/api/v1/admin`)

Seluruh endpoint di bawah ini memerlukan **Bearer Token** dengan `system_role = admin`.

| Method | Path | Keterangan |
| :--- | :--- | :--- |
| `GET` | `/api/v1/admin/verifications` | Daftar pengajuan verifikasi KYC masjid (query: `status`; alias: `GET /api/v1/admin/kyc-queue`). |
| `GET` | `/api/v1/admin/verifications/:id` | Detail pengajuan verifikasi KYC. |
| `GET` | `/api/v1/admin/verifications/:id/document` | Unduh dokumen KYC pengajuan. |
| `POST` | `/api/v1/admin/verifications/:id/approve` | Setujui pengajuan verifikasi KYC. |
| `POST` | `/api/v1/admin/verifications/:id/reject` | Tolak pengajuan verifikasi KYC. |
| `POST` | `/api/v1/admin/mosques/:id/verify` | Verifikasi masjid secara langsung. |
| `GET` | `/api/v1/admin/mosques` | Daftar seluruh masjid (query: `status`, `q`, `limit`, `offset`). |
| `POST` | `/api/v1/admin/mosques/:id/suspend` | Tangguhkan (suspend) masjid. |
| `POST` | `/api/v1/admin/mosques/:id/unsuspend` | Pulihkan status masjid yang ditangguhkan. |
| `GET` | `/api/v1/admin/users` | Daftar pengguna (query: `q`, `role`, `status`, `limit`, `offset`). |
| `PATCH` | `/api/v1/admin/users/:id/status` | Ubah status pengguna (`active` / `blocked`). |
| `GET` | `/api/v1/admin/webhooks` | Log webhook pembayaran (query: `status`, `provider`). |
| `POST` | `/api/v1/admin/webhooks/:id/replay` | Jalankan ulang (replay) webhook yang gagal/tertunda. |
| `GET` | `/api/v1/admin/moderation/events` | Daftar event untuk moderasi. |
| `POST` | `/api/v1/admin/moderation/events/:id/flag` | Tandai event (`flagged`). |
| `POST` | `/api/v1/admin/moderation/events/:id/remove` | Hapus event dari publik (`removed`). |
| `POST` | `/api/v1/admin/moderation/events/:id/restore` | Pulihkan event (`ok`). |
| `GET` | `/api/v1/admin/stats` | Statistik ringkas platform (masjid, pengguna, dll.). |

---

## Menguji API dengan Koleksi Bruno

Koleksi lengkap beserta contoh payload dan assertion tersedia di [`backend/bruno`](../backend/bruno):

```bash
cd backend/bruno
bru run --env local
```
*(Untuk testing lokal, pastikan `CAPTCHA_ENABLED=false` pada environment backend jika menjalankan request tanpa token reCAPTCHA.)*
