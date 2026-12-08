# Keamanan & Proteksi Sistem MasjidGo

Dokumen ini merangkum mekanisme keamanan yang diterapkan pada backend MasjidGo untuk keperluan audit dan presentasi teknis.

---

## 1. Autentikasi, JWT & Token Blacklist

- **Password Hashing:** Kata sandi pengguna di-hash menggunakan **bcrypt** sebelum disimpan ke PostgreSQL (`users.password_hash`).
- **Short-Lived Access Token & Refresh Token:**
  - `JWTAccessTTL`: **30 detik** ([`config.go`](../backend/config/config.go#L129)) — memperkecil risiko penyalahgunaan jika access token bocor.
  - `JWTRefreshTTL`: **30 hari** ([`config.go`](../backend/config/config.go#L130)) — digunakan untuk memperbarui access token melalui `POST /api/v1/auth/refresh`.
- **Revokasi Token via Redis Blacklist:**
  - Saat user memanggil `POST /api/v1/auth/logout`, hash SHA-256 dari `access_token` dan `refresh_token` disimpan di Redis (`blacklist:token:<sha256>`) hingga masa berlakunya habis ([`redis.go`](../backend/internal/repository/redis/redis.go#L220-L240)).
  - Middleware `jwtManager.Protected()` dan usecase `RefreshToken()` menolak token yang terdaftar di blacklist.
- **Akun Sistem Terisolasi:** Akun worker `system` (`00000000-0000-7000-8000-000000000001`) tidak memiliki password dan dilarang login melalui endpoint `/auth/*`.

---

## 2. Otorisasi Berlapis (RBAC)

Implementasi berada di [`role_guard.go`](../backend/internal/delivery/http/middleware/role_guard.go):

1. **Level Sistem (`system_role`):**
   - `jamaah` (pengguna biasa), `admin` (Admin Pusat), `system` (internal worker).
   - Seluruh endpoint `/api/v1/admin/*` dilindungi oleh `middleware.RequireAdmin()`.
2. **Level Masjid (`member_role` via `RequireMosqueRole`):**
   - `owner`: akses penuh (profil masjid, KYC, kelola pengurus, kas, event, donasi).
   - `treasurer`: kelola kas (`ledger/template`, `ledger/import`, `reversal`), kampanye donasi, update masjid.
   - `committee`: kelola event/kajian, voucher Jumat Berkah, upload cover, dan jadwal petugas (`duty-rosters`).
   - *Catatan:* `system_role = admin` dapat melewati pengecekan keanggotaan masjid untuk kebutuhan moderasi/support.

---

## 3. Proteksi Anti-Bot, Anti-Replay & Idempotency

| Mekanisme | Lokasi | Fungsi |
| :--- | :--- | :--- |
| **CAPTCHA** | [`captcha.go`](../backend/internal/delivery/http/middleware/captcha.go) | Memverifikasi token reCAPTCHA/Turnstile (`X-Captcha-Token` atau `captcha_token`) pada `register`, `resend-verification`, `login`, dan donasi anonim ketika `CAPTCHA_ENABLED=true`. |
| **Rate Limit Email** | [`redis.go`](../backend/internal/repository/redis/redis.go#L190-L218) | Membatasi pengiriman ulang verifikasi email dan reset password menggunakan `SET NX` (`email_resend_limit:*`, `password_reset_limit:*`). |
| **Idempotency Donasi** | [`idempotency.go`](../backend/internal/delivery/http/middleware/idempotency.go) | Header `Idempotency-Key` wajib pada `POST /api/v1/donations` (unique constraint di `donations.idempotency_key`) untuk mencegah transaksi ganda akibat retry jaringan. |
| **Dynamic QR HMAC** | [`hmac.go`](../backend/pkg/hmac/hmac.go), [`scanner_usecase.go`](../backend/internal/usecase/scanner_usecase.go) | Token QR tiket dan voucher ditandatangani HMAC dengan `ticket_secret` / `voucher_secret` serta window waktu agar QR tidak bisa dipalsukan atau di-screenshot jangka panjang. |
| **Scanner Lock (`SET NX`)** | [`redis.go`](../backend/internal/repository/redis/redis.go#L160-L168) | Kunci `checkin:{regID}` dan `redeem:{claimID}` (TTL 48 jam) mencegah double check-in / double redeem saat ada request bersamaan. |
| **Atomic Flash-Claim** | [`redis.go`](../backend/internal/repository/redis/redis.go#L17-L38) | Lua script Redis memastikan pengecekan kuota, pengecekan klaim ganda (`SISMEMBER`), dan pengurangan kuota (`DECR`) berjalan atomik. |

---

## 4. Keamanan Pembayaran, Upload & Integritas Data

- **Webhook Pembayaran:**
  - `HandlePaymentWebhook` memverifikasi signature/callback token (`X-Callback-Signature` / `x-callback-token`), menyimpan hash SHA-256 payload mentah di `webhook_events`, dan menjaga keunikan `(provider, event_id)` agar event tidak diproses ulang secara tidak sengaja.
- **Proteksi Path Traversal & Dokumen Privat:**
  - Constraint PostgreSQL `mosque_verif_path_chk` ([`000001_init_schema.up.sql`](../backend/migrations/000001_init_schema.up.sql#L69)) menolak URL absolut atau pola `..` pada `sk_document_url`.
  - Dokumen KYC disimpan di area privat dan hanya dapat diunduh melalui endpoint terproteksi (`owner` masjid atau `admin`), dengan dukungan presigned URL jika memakai S3.
  - Upload foto sampul membatasi ekstensi (`.jpg`, `.jpeg`, `.png`, `.webp`) dan ukuran maksimal **5 MB** (serta `BodyLimit` Fiber **10 MB**).
- **Integritas Buku Kas (Append-Only):**
  - Trigger PostgreSQL `ledger_entries_append_only` memblokir seluruh operasi `UPDATE` dan `DELETE` pada tabel `ledger_entries`. Koreksi nominal hanya dapat dilakukan lewat entri `reversal` agar jejak audit keuangan tidak bisa dimanipulasi.
- **CORS Terkontrol:**
  - [`cors.go`](../backend/internal/delivery/http/middleware/cors.go) hanya mengizinkan origin yang dikonfigurasi melalui `FRONTEND_URL`, `TAKMIR_URL`, dan `CORS_ORIGINS`.
