# Dokumentasi Database MasjidGo (PostgreSQL & Redis)

Dokumen ini merangkum skema akhir database **PostgreSQL** (setelah migrasi `000001`–`000008` di [`backend/migrations/`](../backend/migrations) dan penyesuaian di [`migrate.go`](../backend/internal/repository/postgres/migrate.go)) serta seluruh struktur key **Redis** di [`redis.go`](../backend/internal/repository/redis/redis.go).

---

## Bagian 1: PostgreSQL

Ekstensi yang diaktifkan: `cube` dan `earthdistance` (untuk pencarian masjid berbasis radius koordinat dengan index GiST). Seluruh Primary Key `uuid` dibangkitkan di aplikasi menggunakan **UUIDv7**.

### Diagram Relasi (ERD Ringkas)

```mermaid
erDiagram
    users ||--o{ mosque_members : "pengurus"
    mosques ||--o{ mosque_members : "memiliki"
    mosques ||--o| mosque_verifications : "KYC 1:1"
    users ||--o{ mosque_verifications : "reviewed_by"

    mosques ||--o{ duty_rosters : "jadwal petugas"
    users ||--o{ duty_rosters : "petugas"
    duty_rosters ||--o{ duty_swaps : "tukar jadwal"
    users ||--o{ duty_swaps : "to_user_id"

    mosques ||--o{ events : "kajian"
    events ||--o{ event_registrations : "RSVP"
    users ||--o{ event_registrations : "jamaah"

    mosques ||--o{ voucher_campaigns : "Jumat Berkah"
    events ||--o{ voucher_campaigns : "opsional"
    voucher_campaigns ||--o{ voucher_claims : "klaim"
    users ||--o{ voucher_claims : "jamaah / redeemed_by"

    mosques ||--o{ donation_campaigns : "galang dana"
    donation_campaigns ||--o{ donations : "transaksi"
    users ||--o{ donations : "donatur (nullable)"
    donations ||--o| payment_transactions : "gateway 1:1"

    mosques ||--o{ ledger_entries : "buku kas"
    donations ||--o| ledger_entries : "auto-ledger"
    ledger_entries ||--o| ledger_entries : "reverses_id"
    users ||--o{ ledger_entries : "created_by"

    users ||--o{ notifications : "notifikasi"
```

---

### 1. Identitas & Masjid

#### `users`
| Kolom | Tipe | Constraint / Default | Keterangan |
| :--- | :--- | :--- | :--- |
| `id` | `uuid` | `PRIMARY KEY` | UUIDv7 |
| `phone` | `varchar(20)` | `NOT NULL UNIQUE` | Format E.164 (`+628...`), kecuali `system_role = 'system'` |
| `email` | `varchar(255)` | `UNIQUE` | Wajib untuk selain `system` |
| `name` | `varchar(150)` | `NOT NULL` | Nama pengguna |
| `password_hash` | `varchar(255)` | — | Bcrypt hash (wajib untuk selain `system`) |
| `system_role` | `varchar(20)` | `NOT NULL DEFAULT 'jamaah'` | `jamaah`, `admin`, `system` |
| `status` | `varchar(20)` | `NOT NULL DEFAULT 'active'` | `active`, `blocked` |
| `last_lat` | `double precision` | `CHECK (-90..90)` | Koordinat terakhir pengguna |
| `last_lng` | `double precision` | `CHECK (-180..180)` | Koordinat terakhir pengguna |
| `email_verified_at` | `timestamptz` | — | Waktu verifikasi email |
| `created_at` | `timestamptz` | `NOT NULL DEFAULT now()` | Waktu registrasi |

- **Seed bawaan:** Akun `system` (`id = 00000000-0000-7000-8000-000000000001`, `phone = 'system'`) untuk worker & auto-ledger.

#### `mosques`
| Kolom | Tipe | Constraint / Default | Keterangan |
| :--- | :--- | :--- | :--- |
| `id` | `uuid` | `PRIMARY KEY` | UUIDv7 |
| `name` | `varchar(150)` | `NOT NULL` | Nama masjid |
| `slug` | `varchar(150)` | `NOT NULL UNIQUE` | Slug URL |
| `address` | `text` | `NOT NULL` | Alamat lengkap |
| `lat` | `double precision` | `NOT NULL CHECK (-90..90)` | Lintang (index GiST `ll_to_earth(lat, lng)`) |
| `lng` | `double precision` | `NOT NULL CHECK (-180..180)` | Bujur |
| `status` | `varchar(20)` | `NOT NULL DEFAULT 'pending'` | `pending`, `verified`, `suspended` |
| `qris_ref` | `varchar(100)` | — | Referensi QRIS masjid |
| `cover_image_url` | `text` | — | Path/URL foto sampul masjid |
| `created_at` | `timestamptz` | `NOT NULL DEFAULT now()` | — |

#### `mosque_members`
| Kolom | Tipe | Constraint / Default | Keterangan |
| :--- | :--- | :--- | :--- |
| `id` | `uuid` | `PRIMARY KEY` | — |
| `mosque_id` | `uuid` | `NOT NULL REFERENCES mosques(id)` | `UNIQUE (mosque_id, user_id)` |
| `user_id` | `uuid` | `NOT NULL REFERENCES users(id)` | — |
| `member_role` | `varchar(30)` | `NOT NULL` | `owner`, `treasurer`, `committee` |
| `created_at` | `timestamptz` | `NOT NULL DEFAULT now()` | — |

#### `mosque_verifications`
Relasi **1:1** dengan `mosques`.
| Kolom | Tipe | Constraint / Default | Keterangan |
| :--- | :--- | :--- | :--- |
| `id` | `uuid` | `PRIMARY KEY` | — |
| `mosque_id` | `uuid` | `NOT NULL UNIQUE REFERENCES mosques(id)` | — |
| `sk_document_url` | `text` | `NOT NULL` | Path relatif privat (bukan URL penuh, tanpa `..`) |
| `dmi_number` | `varchar(100)` | — | Nomor SK/DMI |
| `status` | `varchar(20)` | `NOT NULL DEFAULT 'submitted'` | `submitted`, `approved`, `rejected` |
| `reviewed_by` | `uuid` | `REFERENCES users(id)` | Admin peninjau (wajib jika `approved`/`rejected`) |
| `review_note` | `text` | — | Catatan penolakan (wajib jika `rejected`) |
| `reviewed_at` | `timestamptz` | — | Waktu review |

---

### 2. Petugas Sholat

#### `duty_rosters`
| Kolom | Tipe | Constraint / Default | Keterangan |
| :--- | :--- | :--- | :--- |
| `id` | `uuid` | `PRIMARY KEY` | — |
| `mosque_id` | `uuid` | `NOT NULL REFERENCES mosques(id)` | — |
| `user_id` | `uuid` | `NOT NULL REFERENCES users(id)` | — |
| `duty` | `varchar(30)` | `NOT NULL` | `imam`, `khotib`, `muazin` |
| `prayer` | `varchar(30)` | `NOT NULL` | `subuh`, `dzuhur`, `ashar`, `maghrib`, `isya`, `jumat` |
| `duty_date` | `date` | `NOT NULL` | Tanggal tugas |
| `status` | `varchar(20)` | `NOT NULL DEFAULT 'scheduled'` | `scheduled`, `confirmed`, `swapped` |

- **Unique:** `(mosque_id, duty, prayer, duty_date, user_id)`

#### `duty_swaps`
| Kolom | Tipe | Constraint / Default | Keterangan |
| :--- | :--- | :--- | :--- |
| `id` | `uuid` | `PRIMARY KEY` | — |
| `roster_id` | `uuid` | `NOT NULL REFERENCES duty_rosters(id)` | Maksimal 1 pengajuan `pending` per `roster_id` |
| `to_user_id` | `uuid` | `NOT NULL REFERENCES users(id)` | Pengganti yang diajukan |
| `status` | `varchar(20)` | `NOT NULL DEFAULT 'pending'` | `pending`, `approved`, `rejected` |

---

### 3. Kajian (Event) & Voucher Jumat Berkah

#### `events`
| Kolom | Tipe | Constraint / Default | Keterangan |
| :--- | :--- | :--- | :--- |
| `id` | `uuid` | `PRIMARY KEY` | — |
| `mosque_id` | `uuid` | `NOT NULL REFERENCES mosques(id)` | — |
| `title` | `varchar(200)` | `NOT NULL` | Judul kajian |
| `speaker` | `varchar(150)` | `NOT NULL` | Pemateri/ustadz |
| `starts_at` | `timestamptz` | `NOT NULL` | Waktu mulai |
| `quota` | `integer` | `NOT NULL CHECK (quota >= 0)` | Kuota peserta |
| `status` | `varchar(20)` | `NOT NULL DEFAULT 'draft'` | `draft`, `published`, `closed` |
| `moderation_status` | `varchar(20)` | `NOT NULL DEFAULT 'ok'` | `ok`, `flagged`, `removed` |

#### `event_registrations`
| Kolom | Tipe | Constraint / Default | Keterangan |
| :--- | :--- | :--- | :--- |
| `id` | `uuid` | `PRIMARY KEY` | — |
| `event_id` | `uuid` | `NOT NULL REFERENCES events(id)` | `UNIQUE (event_id, user_id)` |
| `user_id` | `uuid` | `NOT NULL REFERENCES users(id)` | — |
| `ticket_secret` | `varchar(64)` | `NOT NULL` | Secret HMAC untuk QR tiket dinamis |
| `status` | `varchar(20)` | `NOT NULL DEFAULT 'registered'` | `registered`, `checked_in`, `canceled` |
| `checked_in_at` | `timestamptz` | — | Terisi saat `status = 'checked_in'` |

#### `voucher_campaigns`
| Kolom | Tipe | Constraint / Default | Keterangan |
| :--- | :--- | :--- | :--- |
| `id` | `uuid` | `PRIMARY KEY` | — |
| `mosque_id` | `uuid` | `REFERENCES mosques(id)` | Ditambahkan pada migrasi `000007` |
| `event_id` | `uuid` | `REFERENCES events(id)` | Nullable (mendukung voucher standalone) |
| `title` | `varchar(200)` | `NOT NULL DEFAULT 'Kupon Konsumsi Jumat Berkah'` | Nama program voucher |
| `sponsor_name` | `varchar(150)` | — | Nama sponsor/donatur |
| `quota_total` | `integer` | `NOT NULL CHECK (quota_total > 0)` | Total kuota |
| `quota_claimed` | `integer` | `NOT NULL DEFAULT 0` | `0..quota_total` |
| `claim_opens_at` | `timestamptz` | `NOT NULL` | Waktu mulai klaim |
| `status` | `varchar(20)` | `NOT NULL DEFAULT 'scheduled'` | `scheduled`, `open`, `closed` |

#### `voucher_claims`
| Kolom | Tipe | Constraint / Default | Keterangan |
| :--- | :--- | :--- | :--- |
| `id` | `uuid` | `PRIMARY KEY` | — |
| `campaign_id` | `uuid` | `NOT NULL REFERENCES voucher_campaigns(id)` | `UNIQUE (campaign_id, user_id)` |
| `user_id` | `uuid` | `NOT NULL REFERENCES users(id)` | — |
| `voucher_secret` | `varchar(64)` | `NOT NULL` | Secret HMAC untuk QR redeem dinamis |
| `status` | `varchar(20)` | `NOT NULL DEFAULT 'claimed'` | `claimed`, `redeemed`, `expired` |
| `redeemed_by` | `uuid` | `REFERENCES users(id)` | Petugas yang memindai QR |
| `redeemed_at` | `timestamptz` | — | Waktu redeem |

---

### 4. Donasi, Pembayaran & Webhook

#### `donation_campaigns`
| Kolom | Tipe | Constraint / Default | Keterangan |
| :--- | :--- | :--- | :--- |
| `id` | `uuid` | `PRIMARY KEY` | — |
| `mosque_id` | `uuid` | `NOT NULL REFERENCES mosques(id)` | — |
| `title` | `varchar(200)` | `NOT NULL` | Judul kampanye donasi |
| `target_amount` | `bigint` | `NOT NULL CHECK (target_amount > 0)` | Target nominal |
| `collected_amount` | `bigint` | `NOT NULL DEFAULT 0` | Total terkumpul (`>= 0`) |
| `status` | `varchar(20)` | `NOT NULL DEFAULT 'active'` | `active`, `completed`, `closed` |
| `cover_image_url` | `text` | — | Path/URL foto sampul kampanye |

#### `donations`
| Kolom | Tipe | Constraint / Default | Keterangan |
| :--- | :--- | :--- | :--- |
| `id` | `uuid` | `PRIMARY KEY` | — |
| `campaign_id` | `uuid` | `NOT NULL REFERENCES donation_campaigns(id)` | — |
| `user_id` | `uuid` | `REFERENCES users(id)` | `NULL` jika donatur anonim |
| `amount` | `bigint` | `NOT NULL CHECK (amount > 0)` | Nominal donasi |
| `channel` | `varchar(50)` | `NOT NULL` | `qris`, `ewallet` |
| `status` | `varchar(20)` | `NOT NULL DEFAULT 'pending'` | `pending`, `paid`, `failed`, `expired` |
| `idempotency_key` | `varchar(100)` | `NOT NULL UNIQUE` | Kunci idempotency transaksi |
| `created_at` | `timestamptz` | `NOT NULL DEFAULT now()` | — |
| `paid_at` | `timestamptz` | — | Wajib terisi jika `status = 'paid'` |

#### `payment_transactions`
Relasi **1:1** dengan `donations`.
| Kolom | Tipe | Constraint / Default | Keterangan |
| :--- | :--- | :--- | :--- |
| `id` | `uuid` | `PRIMARY KEY` | — |
| `donation_id` | `uuid` | `NOT NULL UNIQUE REFERENCES donations(id)` | — |
| `gateway_provider` | `varchar(50)` | `NOT NULL` | `xendit`, `midtrans`, `mock` (`UNIQUE (gateway_provider, gateway_ref)`) |
| `gateway_ref` | `varchar(150)` | `NOT NULL` | Referensi transaksi dari gateway |
| `gross_amount` | `bigint` | `NOT NULL CHECK (gross_amount > 0)` | Nominal kotor |
| `fee_amount` | `bigint` | `NOT NULL CHECK (fee_amount >= 0)` | Biaya gateway |
| `net_amount` | `bigint` | `NOT NULL` | `CHECK (net_amount = gross_amount - fee_amount)` |

#### `webhook_events`
| Kolom | Tipe | Constraint / Default | Keterangan |
| :--- | :--- | :--- | :--- |
| `id` | `uuid` | `PRIMARY KEY` | — |
| `provider` | `varchar(50)` | `NOT NULL` | `UNIQUE (provider, event_id)` |
| `event_id` | `varchar(150)` | `NOT NULL` | ID event dari payment gateway |
| `payload_hash` | `varchar(64)` | `NOT NULL` | SHA-256 dari body mentah |
| `payload` | `jsonb` | `NOT NULL` | Payload lengkap untuk replay & debugging |
| `process_status` | `varchar(20)` | `NOT NULL DEFAULT 'received'` | `received`, `processed`, `failed` |
| `received_at` | `timestamptz` | `NOT NULL DEFAULT now()` | — |

---

### 5. Buku Kas & Notifikasi

#### `ledger_entries` (Append-Only)
Dilindungi trigger `ledger_entries_append_only` (`BEFORE UPDATE OR DELETE`) yang menolak segala mutasi langsung. Koreksi hanya boleh melalui entri baru dengan `source = 'reversal'`.

| Kolom | Tipe | Constraint / Default | Keterangan |
| :--- | :--- | :--- | :--- |
| `id` | `uuid` | `PRIMARY KEY` | — |
| `mosque_id` | `uuid` | `NOT NULL REFERENCES mosques(id)` | — |
| `direction` | `varchar(10)` | `NOT NULL` | `in`, `out` |
| `source` | `varchar(30)` | `NOT NULL` | `tromol` (`in`), `donation` (`in`), `expense` (`out`), `reversal` |
| `amount` | `bigint` | `NOT NULL CHECK (amount > 0)` | Nominal transaksi |
| `donation_id` | `uuid` | `REFERENCES donations(id)` | Wajib jika `source = 'donation'` (unique partial index) |
| `reverses_id` | `uuid` | `REFERENCES ledger_entries(id)` | Wajib jika `source = 'reversal'` (unique partial index) |
| `created_by` | `uuid` | `NOT NULL REFERENCES users(id)` | User takmir atau `SYSTEM_USER_ID` |
| `entry_date` | `date` | `NOT NULL` | Tanggal pencatatan |
| `note` | `text` | `NOT NULL` | Catatan transaksi |

#### `notifications`
| Kolom | Tipe | Constraint / Default | Keterangan |
| :--- | :--- | :--- | :--- |
| `id` | `uuid` | `PRIMARY KEY` | — |
| `user_id` | `uuid` | `NOT NULL REFERENCES users(id)` | Penerima notifikasi |
| `channel` | `varchar(20)` | `NOT NULL DEFAULT 'in_app'` | `in_app` |
| `template` | `varchar(100)` | `NOT NULL` | Nama template notifikasi |
| `status` | `varchar(20)` | `NOT NULL DEFAULT 'queued'` | `queued`, `sent`, `failed` |
| `scheduled_at` | `timestamptz` | `NOT NULL DEFAULT now()` | Jadwal pengiriman |
| `payload` | `jsonb` | `NOT NULL DEFAULT '{}'::jsonb` | Data konten notifikasi |
| `read_at` | `timestamptz` | — | `NULL` jika belum dibaca |

*(Catatan: Tabel `plans`, `subscriptions`, `partners`, `audit_logs`, `infaq_subscriptions`, dan `ledger_attachments` pernah ada di migrasi awal `000001` namun telah dihapus pada migrasi `000003`–`000006`.)*

---

## Bagian 2: Redis

Redis digunakan untuk operasi atomik flash-claim, caching secret QR dinamis, locking idempotency scanner, token verifikasi/reset, rate limit, dan blacklist JWT.

| Pola Key | Tipe Redis | Nilai | TTL | Kegunaan |
| :--- | :--- | :--- | :--- | :--- |
| `voucher:quota:{campaignID}` | `String` (integer) | Sisa kuota voucher | `7 hari` (via `InitCampaignQuota`) | Counter kuota kampanye voucher untuk operasi atomik `DECR` pada Lua script `FlashClaim`. |
| `voucher:claimed:{campaignID}` | `Set` | Kumpulan `userID` | Mengikuti masa kampanye | Mencatat user yang sudah klaim agar `SISMEMBER` mencegah klaim ganda. |
| `ticket:secret:{regID}` | `String` | `ticket_secret` (hex) | `24 jam` | Cache secret tiket kajian untuk verifikasi QR dinamis tanpa hit DB berulang. |
| `voucher:secret:{claimID}` | `String` | `voucher_secret` (hex) | `24 jam` | Cache secret voucher Jumat Berkah untuk verifikasi QR dinamis. |
| `checkin:{regID}` | `String` | `"1"` | `48 jam` | Lock idempotency (`SET NX`) agar satu tiket kajian tidak bisa check-in ganda secara bersamaan. |
| `redeem:{claimID}` | `String` | `"1"` | `48 jam` | Lock idempotency (`SET NX`) agar satu voucher tidak bisa di-redeem ganda secara bersamaan. |
| `email_verify:{token}` | `String` | `userID` | Sesuai pemanggil (usecase) | Menyimpan token verifikasi email sementara. |
| `email_resend_limit:{email}` | `String` | `"1"` | Sesuai pemanggil (usecase) | Rate limiter (`SET NX`) untuk kirim ulang email verifikasi. |
| `password_reset:{token}` | `String` | `userID` | Sesuai pemanggil (usecase) | Menyimpan token lupa/reset kata sandi sementara. |
| `password_reset_limit:{email}` | `String` | `"1"` | Sesuai pemanggil (usecase) | Rate limiter (`SET NX`) untuk permintaan reset kata sandi. |
| `blacklist:token:{sha256(jwt)}` | `String` | `"1"` | Sisa masa berlaku JWT | Blacklist `access_token` dan `refresh_token` yang dicabut saat `/auth/logout`. |
