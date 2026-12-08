# Arsitektur, Alur Sistem & Logika Kode MasjidGo

Dokumen ini menjelaskan arsitektur backend MasjidGo, urutan eksekusi request, serta logika bisnis utama berdasarkan implementasi di [`backend/`](../backend).

---

## 1. Arsitektur Clean Architecture

Backend dibangun menggunakan Go (Fiber v2), PostgreSQL (`pgxpool`), Redis, dan Object Storage (S3/Backblaze B2 dengan fallback ke direktori lokal `UPLOAD_DIR`):

```
backend/
├── cmd/api/main.go                  # Entry point, DI, routing, background workers
├── config/config.go                 # Loader environment & konfigurasi
└── internal/
    ├── domain/                      # Entity, Request/Response DTO, Error & Repository interface
    ├── repository/
    │   ├── postgres/                # Implementasi query PostgreSQL
    │   └── redis/                   # Cache, Lua script atomic, blacklist JWT, idempotency lock
    ├── usecase/                     # Logika bisnis inti (orkestrasi repo + redis + storage)
    └── delivery/http/
        ├── middleware/              # JWT, RoleGuard, CAPTCHA, Idempotency-Key, CORS, ErrorHandler
        └── handler/                 # Parsing HTTP, validasi struct, pemanggilan usecase
```

### Alur Eksekusi Request HTTP

```mermaid
flowchart LR
    Client["Client / Frontend / Bruno"] --> Fiber["Fiber App (recover, logger, CORS)"]
    Fiber --> MW["Middleware (CAPTCHA / JWT / RoleGuard / Idempotency-Key)"]
    MW --> Handler["HTTP Handler (BodyParser + validator)"]
    Handler --> Usecase["Usecase (Logika Bisnis)"]
    Usecase --> PG["PostgreSQL"]
    Usecase --> Redis["Redis"]
    Usecase --> Store["Storage (S3 / UPLOAD_DIR)"]
    Usecase -.-> Err["CustomErrorHandler"]
```

Setiap error yang dikembalikan oleh handler atau usecase diteruskan ke `middleware.CustomErrorHandler` ([`main.go`](../backend/cmd/api/main.go#L137)) agar format JSON error selalu konsisten (`{ "error": { "code", "message", "details" } }`).

---

## 2. Startup & Background Worker

Pada saat aplikasi dijalankan di [`backend/cmd/api/main.go`](../backend/cmd/api/main.go#L26-L133):
1. Memuat konfigurasi via `config.LoadConfig()`.
2. Membuka koneksi `pgxpool` ke PostgreSQL dan client Redis (jika Redis gagal terhubung, server tetap berjalan dengan fallback).
3. Menginisialisasi seluruh repository, `JWTManager`, usecase, object storage (`S3` atau `UPLOAD_DIR`), dan HTTP handler.
4. Menjalankan goroutine **Background Worker** dengan dua ticker:
   - **Setiap 30 detik:** `notifUc.ProcessQueuedNotifications()` memproses antrean notifikasi berstatus `queued` dan mengubahnya ke `sent`.
   - **Setiap 1 jam:** `notifUc.GenerateDutyReminders()` memeriksa jadwal petugas (`duty_rosters`) dan membuat pengingat otomatis tanpa duplikasi (`ExistsDutyReminder`).

---

## 3. Alur Autentikasi, JWT & Logout

- **Registrasi & Verifikasi (`auth_usecase.go`):**
  - Endpoint `register`, `resend-verification`, dan `login` melewati `middleware.CaptchaMiddleware()` jika `CAPTCHA_ENABLED=true`.
  - Setelah registrasi, token verifikasi disimpan dan dikirim (pada mode dev/non-SMTP dapat dikembalikan sebagai `dev_token`).
- **JWT & Blacklist (`middleware/jwt.go` & `auth_usecase.go`):**
  - `Protected()` membaca header `Authorization: Bearer <token>`, memverifikasi signature JWT, serta mengecek ke Redis apakah token sudah masuk blacklist.
  - `OptionalAuth()` mengisi `userID` dan `userRole` jika token valid, namun tetap mengizinkan request lewat sebagai publik bila tidak ada token.
  - `Logout()` ([`auth_usecase.go`](../backend/internal/usecase/auth_usecase.go#L297-L312)) memasukkan `access_token` dan `refresh_token` ke Redis blacklist sesuai sisa TTL-nya. `RefreshToken()` akan menolak token yang ada di blacklist.

---

## 4. Alur Masjid, Verifikasi KYC & RBAC Multi-Pengurus

1. **Pembuatan Masjid:** User login memanggil `POST /api/v1/mosques`. Pembuat otomatis tercatat sebagai anggota masjid dengan role `owner`.
2. **Pengajuan KYC:** Hanya `owner` yang dapat memanggil `POST /api/v1/mosques/:id/verification` dengan menyertakan `sk_document_url` (hasil upload) dan `dmi_number`.
3. **Approval Admin Pusat:**
   - Endpoint `/api/v1/admin/*` dilindungi oleh `middleware.RequireAdmin()` (`system_role = admin`).
   - Saat admin menyetujui verifikasi (`approve` / `verify`), status masjid berubah menjadi `verified` dan sistem otomatis membuat notifikasi untuk `owner` masjid ([`admin_usecase.go`](../backend/internal/usecase/admin_usecase.go#L77)).
   - Masjid yang belum `verified` tidak muncul di listing publik, tidak dapat membuat event/kajian, kampanye donasi aktif, maupun ringkasan kas publik.
4. **Role Guard Masjid (`RequireMosqueRole`):**
   - `owner`: akses penuh termasuk KYC, kelola anggota (`invite`, `update role`, `remove`), update masjid, kas, event, donasi.
   - `treasurer`: kelola kas (`ledger/import`, `reversal`), kampanye donasi, dan update masjid.
   - `committee`: kelola event/kajian, voucher Jumat Berkah, upload cover, dan jadwal petugas (`duty-rosters`).

---

## 5. Alur Kajian (RSVP), Flash-Claim Voucher & Scanner QR

### A. Flash-Claim Voucher Jumat Berkah (Anti-Oversell dengan Redis Lua)

```mermaid
sequenceDiagram
    participant J as Jamaah
    participant UC as VoucherUsecase
    participant R as Redis (Lua)
    participant DB as PostgreSQL

    J->>UC: POST /vouchers/campaigns/:id/claims
    UC->>DB: Cek status campaign & claim_opens_at
    UC->>R: InitCampaignQuota (jika belum ada)
    UC->>R: FlashClaim Lua Script (atomic check & decrement)
    alt Sudah pernah klaim (-1) / Kuota habis (0)
        R-->>UC: -1 atau 0
        UC-->>J: Error (ALREADY_CLAIMED / QUOTA_EXHAUSTED)
    else Berhasil
        R-->>UC: 1
        UC->>DB: Insert voucher_claims + voucher_secret (UUIDv7 + random 32B)
        alt Insert DB gagal
            UC->>R: RollbackFlashClaim
        else Insert DB sukses
            UC->>R: SetVoucherSecret (TTL 24h)
            UC-->>J: 201 Created (claim_id)
        end
    end
```

Logika ini ada di [`VoucherUsecase.FlashClaim`](../backend/internal/usecase/voucher_usecase.go#L186-L267).

### B. Dynamic QR & Scanner (`checkin` / `redeem`)
1. Jamaah meminta QR dinamis melalui `GET /registrations/:id/qr` atau `GET /vouchers/claims/:id/qr`. Token berbentuk `<id>.<time_window>.<hmac_signature>` berbasis `ticket_secret` / `voucher_secret`.
2. Petugas masjid memindai QR ke `POST /api/v1/scan/checkin` atau `POST /api/v1/scan/redeem` ([`scanner_usecase.go`](../backend/internal/usecase/scanner_usecase.go#L81-L244)):
   - Memastikan pemindai adalah staff masjid pemilik event/voucher (`ensureMosqueStaff`).
   - Mengambil secret dari Redis cache (fallback ke PostgreSQL lalu cache ulang 24 jam).
   - Memvalidasi signature & window waktu dengan `hmac.ValidateDynamicToken`.
   - Mengunci idempotency di Redis (`SetNXCheckin` / `SetNXRedeem` dengan TTL 48 jam) agar QR yang sama tidak bisa dipakai dua kali secara bersamaan.
   - Mengubah status di PostgreSQL menjadi `checked_in` atau `redeemed`.

---

## 6. Alur Donasi, Idempotency & Auto-Ledger

```mermaid
sequenceDiagram
    participant D as Donatur
    participant MW as RequireIdempotencyKey
    participant UC as DonationUsecase
    participant PG as PostgreSQL (Donations & Ledger)
    participant GW as Payment Gateway (Webhook)

    D->>MW: POST /api/v1/donations (Idempotency-Key)
    MW->>UC: CreateDonation
    UC->>PG: Cek GetDonationByIdempotencyKey
    alt Key sudah ada
        UC-->>D: Kembalikan transaksi yang sudah ada (tanpa duplikasi)
    else Key baru
        UC->>PG: Simpan donation (pending) & payment_transaction (fee 0.7%)
        UC-->>D: 201 Created (donation_id, qr_string, gateway_ref)
    end

    GW->>UC: POST /api/v1/webhooks/payment
    UC->>UC: Verifikasi signature/token & catat webhook_event
    UC->>PG: settleDonation -> Update status paid & increment collected_amount
    UC->>PG: Buat LedgerEntry otomatis (direction=in, source=donation, amount=netAmount)
```

Logika kunci di [`donation_usecase.go`](../backend/internal/usecase/donation_usecase.go):
- **Donasi Anonim:** Jika tidak login (`userID == nil`), `CreateDonation` wajib memverifikasi `CaptchaToken`.
- **Idempotency:** Header `Idempotency-Key` wajib ada; pengiriman ulang dengan key yang sama akan mengembalikan data donasi sebelumnya.
- **Settlement & Buku Kas Otomatis:** Baik lewat `HandlePaymentWebhook` maupun `SimulateDonation`, fungsi `settleDonation()` hanya memproses donasi yang belum `paid`, menaikkan `collected_amount` kampanye, lalu mencatat pemasukan bersih (`netAmount`) ke tabel `ledger_entries` atas nama `SYSTEM_USER_ID`.

---

## 7. Alur Buku Kas (Append-Only Ledger & Reversal)

Untuk menjaga integritas audit keuangan masjid ([`ledger_usecase.go`](../backend/internal/usecase/ledger_usecase.go)):
- Entri kas dapat dimasukkan secara massal dari file Excel via `POST /api/v1/mosques/:id/ledger/import` menggunakan format dari `GET /api/v1/mosques/:id/ledger/template`.
- Data kas bersifat **append-only** (tidak ada endpoint `DELETE` atau `PATCH` untuk mengedit nominal entri kas).
- Koreksi kesalahan dilakukan melalui `POST /api/v1/mosques/:id/ledger/:lid/reversal` (`CreateReversal`), yang membuat entri baru dengan arah berlawanan (`in` ↔ `out`) dan referensi ke entri aslinya.
- Ringkasan publik (`GET /api/v1/mosques/:id/ledger/summary`) hanya terbuka untuk masjid yang sudah `verified`.

---

## 8. Alur Jadwal Petugas (Duty Roster) & Tukar Jadwal

1. Pengurus (`owner` / `committee`) menetapkan jadwal petugas (Imam, Khatib, Muadzin, dll.) melalui `PUT /api/v1/mosques/:id/duty-rosters`.
2. Petugas yang berhalangan dapat mengajukan tukar jadwal via `POST /api/v1/duty-rosters/:id/swaps`.
3. Pengurus atau pihak terkait memproses persetujuan/penolakan melalui `PATCH /api/v1/duty-swaps/:id`.
4. Background worker secara berkala (tiap 1 jam) membuat notifikasi pengingat tugas ke petugas terkait.
