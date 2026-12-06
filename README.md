# MasjidGo

Platform digital terpadu untuk menghubungkan **Jamaah**, **Takmir (Pengurus Masjid)**, dan **Admin Pusat** dalam satu ekosistem manajemen masjid modern—mencakup pencarian masjid berbasis lokasi, jadwal salat & arah kiblat, tiket kajian & kupon Jumat Berkah berbasis QR dinamis, transparansi kas masjid, hingga donasi QRIS terintegrasi.

---

## Daftar Isi

1. [Ringkasan Proyek & Arsitektur Sistem](#1-ringkasan-proyek--arsitektur-sistem)
2. [Prasyarat & Struktur Direktori](#2-prasyarat--struktur-direktori)
3. [Panduan Instalasi & Menjalankan di Lokal](#3-panduan-instalasi--menjalankan-di-lokal-local-development)
4. [Panduan Penggunaan & Alur Fitur Utama](#4-panduan-penggunaan--alur-fitur-utama)
5. [Panduan Deployment ke Server Produksi](#5-panduan-deployment-ke-server-produksi)

---

## 1. Ringkasan Proyek & Arsitektur Sistem

MasjidGo membagi pengalaman pengguna ke dalam **3 portal utama** dalam satu aplikasi web SPA (Single-Page Application) yang berkomunikasi dengan REST API berbasis Go Fiber:

| Portal | Rute Utama Frontend | Deskripsi & Peran |
| :--- | :--- | :--- |
| **Portal Jamaah** | `/` | Portal publik & jamaah terautentikasi: eksplorasi masjid terdekat di peta, jadwal salat, kompas kiblat, dzikir, klaim tiket kajian & kupon Jumat Berkah (QR dinamis), serta donasi program masjid via QRIS. |
| **Portal Takmir** | `/takmir/*` | Dashboard operasional pengurus masjid (`owner`, `treasurer`, `committee`): pendaftaran & verifikasi KYC masjid, kelola jadwal kajian, distribusi kupon Jumat Berkah, scanner QR kamera, kampanye donasi, petugas salat, panitia, serta pembukuan kas & ekspor/impor Excel. |
| **Portal Admin Pusat** | `/admin/*` | Panel pengawasan platform (`system_role: admin`): verifikasi & pratinjau dokumen SK KYC masjid, moderasi konten kajian, manajemen status masjid & pengguna, serta pemantauan dan *replay* log webhook pembayaran. |

### Tech Stack

- **Frontend:** Vue 3 (`^3.5.42`), TypeScript, Vite (`^8.2.2`), Bun, Tailwind CSS v4, Pinia, Vue Router, Leaflet (peta interaktif & pemilihan pin koordinat), `jsQR` (pemindai QR berbasis kamera), Lucide Icons.
- **Backend:** Go (`1.26.0`), Go Fiber v2 (`github.com/gofiber/fiber/v2`), `pgx/v5`, `golang-jwt/jwt/v5`, `excelize/v2`, AWS SDK Go v2 (untuk kompatibilitas S3).
- **Database:** PostgreSQL 16 (lokal via Docker atau Neon PostgreSQL di produksi) dengan `AutoMigrate` bawaan (`backend/migrations/*.sql`).
- **Cache & Keamanan Sesi:** Redis 7 (lokal via Docker atau Upstash Redis di produksi) untuk *token blacklist*, *refresh token rotation*, rate-limit/cache, dan klaim kupon atomik via Lua script.
- **Object Storage:** S3-compatible / Backblaze B2 untuk penyimpanan berkas produksi (foto profil/sampul publik dan dokumen KYC privat dengan *presigned URL*), dengan fallback otomatis ke direktori lokal (`UPLOAD_DIR`) saat pengembangan.
- **Payment Gateway:** Xendit QR Codes API (Dynamic QRIS) beserta verifikasi webhook callback (`x-callback-token`).

---

## 2. Prasyarat & Struktur Direktori

### Prasyarat Runtime & Tools

| Tool / Runtime | Versi Minimum / Disarankan | Keterangan |
| :--- | :--- | :--- |
| **Go** | `1.26.0` | Menjalankan backend API (`./cmd/api`) dan seeder (`./cmd/seed`). |
| **Bun** | `1.x` | Mengelola dependensi (`bun.lock`) dan menjalankan dev server/build frontend. |
| **Node.js** | `^22.18.0` atau `>=24.12.0` | Diperlukan oleh Vite/tooling (`engines` di `frontend/package.json`). |
| **PostgreSQL** | `16` | Database utama (bisa via Docker Compose atau instalasi lokal). |
| **Redis** | `7` | Cache, session blacklist, refresh token rotation, dan atomic flash claim. |
| **Docker & Docker Compose** | Terbaru (Opsional) | Untuk menjalankan seluruh stack (`postgres`, `redis`, `backend`, `frontend`) secara terisolasi. |

### Struktur Direktori Proyek

```text
MasjidGo/
├── .env.example                 # Template variabel environment (root & Docker Compose)
├── docker-compose.yml           # Orkestrasi full-stack (Postgres, Redis, Backend, Frontend)
├── .github/workflows/
│   └── weekly-backup.yml        # GitHub Actions backup database mingguan ke Google Drive
├── docs/
│   ├── BACKUP.md                # Dokumentasi skrip backup & restore lokal
│   └── DEMO_GUIDE.md            # Daftar akun demo & skenario pengujian (area Surakarta)
├── scripts/
│   ├── backup.sh                # Skrip backup database, uploads, dan config lokal
│   └── restore.sh               # Skrip restore dengan verifikasi SHA-256
├── backend/
│   ├── Dockerfile               # Multi-stage build Go static binary -> Alpine non-root
│   ├── docker-compose.yml       # Compose khusus backend + Postgres + Redis
│   ├── go.mod / go.sum          # Modul Go (github.com/kelompok-k04/masjidgo-backend)
│   ├── config/config.go         # Loader konfigurasi environment (.env)
│   ├── cmd/
│   │   ├── api/main.go          # Entrypoint HTTP server Fiber, worker, & definisi seluruh rute
│   │   └── seed/main.go         # Seeder data demo idempoten
│   ├── migrations/              # Skema SQL PostgreSQL (000001 s.d. 000008) & embed.FS
│   ├── internal/
│   │   ├── domain/              # Entitas domain & sentinel errors
│   │   ├── repository/          # Implementasi PostgreSQL (pgxpool + AutoMigrate) & Redis
│   │   ├── usecase/             # Logika bisnis (Auth, Mosque, Event, Voucher, Donation, Ledger, Admin)
│   │   └── delivery/http/       # Fiber handlers & middlewares (JWT, CORS, Captcha, Idempotency, RoleGuard)
│   └── pkg/                     # Utilitas (xendit, storage S3/lokal, captcha, mailer, excel, hmac, validator)
└── frontend/
    ├── Dockerfile               # Multi-stage build Bun + Node -> Nginx Alpine
    ├── nginx.conf               # Konfigurasi Nginx SPA fallback & reverse proxy /api/
    ├── vercel.json              # Rewrite SPA untuk deployment di Vercel
    ├── package.json             # Dependensi & skrip build/lint/test frontend
    ├── vite.config.ts           # Konfigurasi Vite + proxy /api -> http://localhost:8082
    └── src/
        ├── main.ts              # Bootstrap Vue 3 + Pinia + Vue Router
        ├── router/index.ts      # Rute Portal Jamaah, Auth, dan integrasi portalRoutes
        ├── portal/
        │   ├── routes.ts        # Rute Portal Admin (/admin/*) & Portal Takmir (/takmir/*)
        │   ├── views/           # Halaman Portal Admin Pusat
        │   ├── tk/              # Halaman & komponen Portal Takmir
        │   └── components/      # Layout & komponen bersama portal
        ├── views/               # Halaman Portal Jamaah & Auth
        ├── components/          # Komponen UI, peta Leaflet, kompas kiblat, donasi, layout
        ├── stores/              # Pinia stores (termasuk auth state)
        ├── services/            # Klien HTTP API (apiClient.ts menggunakan VITE_API_BASE_URL)
        ├── composables/         # Composable Vue (toast, idle timeout, dll.)
        └── utils/               # Helper akses, format, dan unit test
```

---

## 3. Panduan Instalasi & Menjalankan di Lokal (Local Development)

### A. Clone Repositori & Siapkan Environment

```bash
git clone <url-repositori-masjidgo>
cd MasjidGo

# Salin template environment di root proyek
cp .env.example .env
```

> **Catatan:** `backend/config/config.go` otomatis mencari berkas `.env` di direktori saat ini (`.env`), satu tingkat di atas (`../.env`), atau dua tingkat di atas (`../../.env`), sehingga satu file `.env` di root proyek dapat langsung dibaca saat menjalankan `go run` dari folder `backend/`. Untuk pengembangan frontend menggunakan Vite di folder `frontend/`, Anda juga dapat menyalin atau menempatkan variabel `VITE_*` di `frontend/.env` bila diperlukan (secara default Vite dev server sudah mem-proxy `/api` ke `http://localhost:8082`).

### B. Daftar Variabel Environment (`.env`)

Berikut adalah seluruh variabel environment yang digunakan di kode aktual (`backend/config/config.go`, `.env.example`, `docker-compose.yml`, dan `frontend/src/`):

#### 1. Core, Port Docker, & CORS

| Variabel | Contoh / Default | Fungsi |
| :--- | :--- | :--- |
| `COMPOSE_PROJECT_NAME` | `masjidgo` | Nama proyek Docker Compose. |
| `BACKEND_PORT` | `8082` | Port host yang dipetakan ke port `8080` container backend. |
| `FRONTEND_PORT` | `3000` | Port host yang dipetakan ke port `80` container frontend. |
| `DB_PORT` | `5433` | Port host untuk PostgreSQL (`5432` di dalam Docker). |
| `REDIS_PORT` | `6380` | Port host untuk Redis (`6379` di dalam Docker). |
| `PORT` | `8080` | Port internal tempat server Go Fiber berjalan. |
| `APP_ENV` | `development` | Mode lingkungan aplikasi (`development` atau `production`). |
| `BASE_URL` | `http://localhost:8082` | URL publik/lokal backend API. |
| `FRONTEND_URL` | `http://localhost:3000` | URL frontend utama (otomatis dimasukkan ke daftar CORS `AllowOrigins`). |
| `TAKMIR_URL` | *(opsional)* | URL terpisah portal takmir (jika di-host terpisah), juga didaftarkan ke CORS. |
| `CORS_ORIGINS` | `https://app.masjidgo.id` | Daftar tambahan origin yang diizinkan CORS (dipisah koma `,`). |
| `SYSTEM_USER_ID` | `00000000-0000-7000-8000-000000000001` | UUID sistem default untuk entri otomatis (seperti pencatatan kas dari donasi). |

#### 2. Database (PostgreSQL)

| Variabel | Contoh / Default | Fungsi |
| :--- | :--- | :--- |
| `DB_DSN` | `postgres://user:pass@host:5432/db?sslmode=require` | Connection string lengkap PostgreSQL. Jika diisi, menimpa `DB_HOST`, `DB_PORT`, `DB_USER`, `DB_PASSWORD`, `DB_NAME`, dan `DB_SSLMODE`. |
| `DB_HOST` | `localhost` | Host PostgreSQL (otomatis `postgres` di Docker Compose). |
| `DB_USER` | `appuser` | Username PostgreSQL. |
| `DB_PASSWORD` | `secretpassword` | Password PostgreSQL. |
| `DB_NAME` | `appdb` | Nama database PostgreSQL. |
| `DB_SSLMODE` | `disable` | Mode SSL koneksi PostgreSQL (`disable` di lokal, `require` di Neon/produksi). |

#### 3. Cache & Session Security (Redis)

| Variabel | Contoh / Default | Fungsi |
| :--- | :--- | :--- |
| `REDIS_URL` | `rediss://default:<token>@<host>:6379` | URL koneksi lengkap Redis (disarankan untuk Upstash/produksi). Menimpa `REDIS_HOST`/`REDIS_PORT`. |
| `REDIS_ADDR` | `localhost:6380` | Alamat `host:port` Redis (opsional; jika kosong dibentuk dari `REDIS_HOST:REDIS_PORT`). |
| `REDIS_HOST` | `localhost` | Host Redis (`redis` di dalam Docker Compose). |
| `REDIS_PASSWORD` | *(kosong)* | Password autentikasi Redis. |
| `REDIS_DB` | `0` | Indeks database Redis. |
| `REDIS_TLS` | `false` | Set `true` atau `1` untuk mengaktifkan TLS v1.2+ (wajib jika endpoint Redis membutuhkan TLS). |

#### 4. Keamanan JWT & Object Storage (S3 / Lokal)

| Variabel | Contoh / Default | Fungsi |
| :--- | :--- | :--- |
| `JWT_SECRET` | `masjidgo-secret-super-key-2026` | Kunci rahasia penandatanganan JWT access & refresh token. **Wajib diganti di produksi.** |
| `UPLOAD_DIR` | `./uploads` | Direktori penyimpanan lokal fallback jika S3 belum dikonfigurasi. |
| `S3_ENDPOINT` | `https://s3.us-west-004.backblazeb2.com` | Endpoint S3-compatible (Backblaze B2 / AWS S3 / MinIO). |
| `S3_REGION` | `us-west-004` | Region bucket S3. |
| `S3_BUCKET` | `masjidgo-storage` | Nama bucket S3. Jika `S3_BUCKET` dan `S3_ENDPOINT` terisi, mode S3 aktif. |
| `S3_ACCESS_KEY_ID` | `<key_id>` | Access Key ID untuk S3 / Backblaze B2 Application Key. |
| `S3_SECRET_ACCESS_KEY` | `<app_key>` | Secret Access Key untuk S3 / Backblaze B2. |

#### 5. Payment Gateway (Xendit QRIS)

| Variabel | Contoh / Default | Fungsi |
| :--- | :--- | :--- |
| `PAYMENT_PROVIDER` | `xendit` | Provider gateway pembayaran aktif. |
| `XENDIT_SECRET_KEY` | `xnd_development_...` | Secret API key Xendit (`xnd_development_...` untuk Test Mode, `xnd_production_...` untuk Live). |
| `XENDIT_WEBHOOK_TOKEN` | `<verification_token>` | Callback verification token dari dashboard Xendit untuk validasi header `x-callback-token`. |

#### 6. Anti-Bot (Google reCAPTCHA) & Mailer (SMTP)

| Variabel | Contoh / Default | Fungsi |
| :--- | :--- | :--- |
| `CAPTCHA_ENABLED` | `true` | Mengaktifkan (`true`/`1`) atau menonaktifkan verifikasi CAPTCHA di backend. |
| `CAPTCHA_PROVIDER` | `recaptcha` | Provider CAPTCHA (`recaptcha` atau `turnstile`). |
| `CAPTCHA_SECRET_KEY` | `<recaptcha_secret_key>` | Secret key Google reCAPTCHA sisi server. |
| `SMTP_HOST` | `smtp.gmail.com` | Host server SMTP untuk email verifikasi, reset password, dan notifikasi. |
| `SMTP_PORT` | `587` | Port server SMTP. |
| `SMTP_USER` | `<email_smtp>` | Username autentikasi SMTP. |
| `SMTP_PASS` | `<password_smtp>` | Password / App Password SMTP. |
| `SMTP_FROM` | `no-reply@masjidgo.id` | Alamat pengirim email sistem. |

#### 7. Frontend (`frontend/` & Build Args)

| Variabel | Contoh / Default | Fungsi |
| :--- | :--- | :--- |
| `VITE_API_BASE_URL` | `/api/v1` | Base URL API yang dipanggil oleh `apiClient.ts`. Di lokal gunakan `/api/v1` (melewati proxy Vite/Nginx); di Vercel arahkan ke `https://<backend-domain>/api/v1`. |
| `VITE_CAPTCHA_ENABLED` | `true` | Mengaktifkan widget Google reCAPTCHA di form frontend (`false` untuk menonaktifkan). |
| `VITE_RECAPTCHA_SITE_KEY` | `<recaptcha_site_key>` | Site key publik Google reCAPTCHA untuk komponen `RecaptchaField.vue`. |
| `VITE_TAKMIR_URL` | *(kosong)* | Opsional, URL dashboard takmir eksternal jika dipisahkan. |

---

### C. Menjalankan Tanpa Docker (Native Go + Bun)

Pastikan layanan PostgreSQL dan Redis sudah berjalan dan sesuai dengan pengaturan di `.env`.

#### 1. Migrasi Database & Seed Data Demo

Skema database (`backend/migrations/000001` hingga `000008`) dijalankan otomatis melalui `AutoMigrate` saat seeder atau server dijalankan. Untuk mengisi data awal demo (area Surakarta/Solo beserta akun Admin, Takmir, dan Jamaah):

```bash
cd backend
go run ./cmd/seed
```

*(Lihat [`docs/DEMO_GUIDE.md`](docs/DEMO_GUIDE.md) untuk daftar lengkap akun demo dan kata sandinya).*

#### 2. Menjalankan Backend (Go Fiber)

```bash
cd backend
go mod download
go run ./cmd/api
```

Secara default (jika `PORT=8080`), API dapat diakses di `http://localhost:8080`, dengan health check di `GET http://localhost:8080/health`. Jika Anda ingin memakai proxy bawaan Vite (`http://localhost:8082`), jalankan dengan `PORT=8082 go run ./cmd/api` atau sesuaikan `PORT` di `.env`.

#### 3. Menjalankan Frontend (Bun + Vite)

Buka terminal baru:

```bash
cd frontend
bun install
bun run dev
```

Frontend akan berjalan di `http://localhost:3000` (sesuai `frontend/vite.config.ts`).

Perintah frontend lainnya yang tersedia di `frontend/package.json`:

```bash
bun run type-check   # Cek tipe TypeScript (vue-tsc --build)
bun run build        # Type-check + build produksi ke folder dist/
bun run test         # Menjalankan unit test dengan Vitest
bun run lint         # Menjalankan oxlint dan eslint
```

---

### D. Menjalankan via Docker Compose (Opsi Cepat)

Tersedia `docker-compose.yml` di root repositori untuk menjalankan seluruh layanan (`postgres`, `redis`, `backend`, `frontend`):

```bash
# Pastikan file .env sudah dibuat dari .env.example
docker compose up -d --build
```

Untuk menjalankan seeder ke database Docker yang sudah aktif:

```bash
cd backend
DB_PORT=5433 go run ./cmd/seed
```

*(Sesuaikan `DB_PORT` dengan nilai di `.env`, default `5433` pada `.env.example` atau `5434` jika tidak diset).*

Jika hanya ingin menjalankan **PostgreSQL + Redis + Backend** via Docker:

```bash
cd backend
docker compose up -d --build
```

---

## 4. Panduan Penggunaan & Alur Fitur Utama

### A. Portal Jamaah (`/`)

- **Eksplorasi Masjid Terdekat (`/jelajahi` & `/masjid/:id`):** Pencarian masjid berdasarkan nama, kota, atau koordinat GPS pengguna menggunakan peta interaktif Leaflet. Menampilkan informasi profil masjid, jadwal kajian aktif, kampanye donasi, petugas salat, serta ringkasan transparansi kas publik.
- **Jadwal Salat, Kiblat & Dzikir (`/kiblat`, `/dzikir`):** Perhitungan waktu salat harian, arah kiblat berbasis koordinat, dan panduan dzikir/tasbih.
- **Tiket Kajian & Kupon Jumat Berkah (`/tiket`, `/kajian/:id`, `/jumat-berkah/:id`, `/profil/tiket`):** Jamaah yang login dapat mendaftar kajian (RSVP) maupun mengklaim kupon Jumat Berkah. Setiap klaim menghasilkan **kode QR dinamis** yang divalidasi dengan HMAC dan diverifikasi saat check-in/penukaran di lokasi masjid.
- **Donasi Program Masjid via QRIS (`/donasi`, `/donasi/:id`, `/profil/donasi`):** Mendukung donasi terautentikasi maupun anonim (dilindungi CAPTCHA & `Idempotency-Key`). Sistem menghasilkan QRIS dinamis melalui Xendit yang dapat langsung dibayar dari e-wallet atau mobile banking.

### B. Portal Takmir (`/takmir/*`)

- **Pendaftaran Masjid & Verifikasi KYC (`/profil/daftarkan-masjid` & `/takmir/kyc`):** Pengurus mendaftarkan masjid baru dengan memilih titik lokasi pin pada peta Leaflet dan mengunggah dokumen SK Takmir/legalitas masjid (disimpan ke folder privat `private/kyc/`).
- **Manajemen Kajian (`/takmir/kajian`):** Membuat, mengubah, dan menutup jadwal kajian beserta kuota peserta serta melihat daftar pendaftar.
- **Distribusi Jumat Berkah (`/takmir/jumat-berkah`):** Membuat kampanye kupon konsumsi (baik terhubung ke kajian tertentu maupun *standalone*) dengan kuota terkontrol secara atomik di Redis.
- **Pemindai QR Kamera (`/takmir/scan`):** Memindai QR tiket kajian (`POST /api/v1/scan/checkin`) atau kupon Jumat Berkah (`POST /api/v1/scan/redeem`) langsung dari kamera perangkat panitia.
- **Kampanye Donasi (`/takmir/donasi`):** Membuat program donasi masjid, mengatur target dana, serta mengunggah foto sampul kampanye.
- **Kas & Laporan Keuangan (`/takmir/kas`):** Mencatat pemasukan/pengeluaran operasional masjid, mengunduh template Excel (`GET /api/v1/mosques/:id/ledger/template`), melakukan impor massal Excel (`POST /api/v1/mosques/:id/ledger/import`), membuat jurnal pembalik (*reversal*), serta memantau laporan keuangan. Donasi QRIS yang sukses otomatis tercatat ke buku kas oleh sistem.
- **Petugas Salat & Panitia (`/takmir/petugas`, `/takmir/panitia`):** Mengatur jadwal imam/muadzin/khatib, pengajuan tukar jadwal petugas, serta mengundang dan mengatur peran anggota panitia masjid (`owner`, `treasurer`, `committee`).

### C. Portal Admin Pusat (`/admin/*`)

- **Verifikasi KYC Masjid (`/admin/kyc`, `/admin/kyc/:id`):** Meninjau daftar pengajuan masjid (`pending`), melihat pratinjau/mengunduh dokumen SK KYC secara aman, lalu menyetujui (`approve`) atau menolak (`reject`) dengan catatan.
- **Moderasi Konten (`/admin/moderasi`):** Memantau jadwal kajian dan menandai (`flag`), menghapus (`remove`), atau memulihkan (`restore`) konten yang melanggar ketentuan.
- **Manajemen Masjid & Pengguna (`/admin/masjid`):** Melihat daftar seluruh masjid, menangguhkan (`suspend`) atau mengaktifkan kembali (`unsuspend`) masjid, serta mengelola status pengguna.
- **Pemantauan Log Webhook (`/admin/webhook`):** Melihat riwayat webhook pembayaran yang masuk dari Xendit beserta status pemrosesannya, dan melakukan *replay* manual jika terjadi kegagalan sementara.

### D. Simulasi Pembayaran QRIS (Test Mode)

Untuk menguji alur pembayaran donasi tanpa transaksi uang asli:

1. **Siapkan API Key Test Mode Xendit:**
   - Masuk ke Dashboard Xendit dan aktifkan mode **Test Mode**.
   - Ambil Secret Key yang berawalan `xnd_development_...` dan isi ke `XENDIT_SECRET_KEY`.
   - Ambil Callback Verification Token dan isi ke `XENDIT_WEBHOOK_TOKEN`.
2. **Konfigurasi URL Webhook di Dashboard Xendit:**
   - Arahkan webhook QR Codes / Payments ke endpoint backend Anda:
     - `https://<domain-backend-anda>/api/v1/webhooks/xendit` *(atau `/api/v1/webhooks/payment`)*.
   - Untuk pengujian lokal sebelum deploy, Anda dapat mengekspos port backend menggunakan tunnel (seperti `ngrok` atau `cloudflared`) agar webhook dari Xendit dapat mencapai `localhost`.
3. **Memicu Simulasi Pembayaran:**
   - Buat donasi melalui frontend (`/donasi/:id`) atau `POST /api/v1/donations`.
   - Untuk mempercepat pengujian di Test Mode, frontend/API menyediakan endpoint simulasi:
     ```bash
     curl -X POST http://localhost:8082/api/v1/donations/<DONATION_ID>/simulate
     ```
   - Backend akan memanggil API simulasi Xendit (`/qr_codes/{id}/payments/simulate` ketika `XENDIT_SECRET_KEY` diawali `xnd_development_`) sehingga status donasi berubah menjadi `paid` dan saldo kampanye serta kas masjid otomatis bertambah.

---

## 5. Panduan Deployment ke Server Produksi

### A. Backend (Render / Docker VPS)

#### Opsi 1: Deploy ke Render (Native Go Web Service)

1. Buat **Web Service** baru di Render dan hubungkan ke repositori ini.
2. Atur **Root Directory** ke `backend`.
3. Atur **Build Command**:
   ```bash
   go build -ldflags="-w -s" -o server ./cmd/api
   ```
4. Atur **Start Command**:
   ```bash
   ./server
   ```
5. Atur **Health Check Path** ke `/health` (merespons `200 OK` dengan JSON `{"status":"ok","app":"MasjidGo API"}`).
6. Isi seluruh **Environment Variables** produksi (lihat bagian Neon, Upstash, Backblaze B2, Xendit, reCAPTCHA, SMTP, serta pastikan `APP_ENV=production`, `BASE_URL=https://<nama-service>.onrender.com`, dan `FRONTEND_URL=https://<domain-vercel-anda>`).

#### Opsi 2: Deploy via Docker (`backend/Dockerfile`)

`backend/Dockerfile` sudah menggunakan *multi-stage build* (Alpine Linux non-root user) dengan binary statis:

```bash
cd backend
docker build -t masjidgo-backend .
docker run -d -p 8080:8080 --env-file ../.env masjidgo-backend
```

---

### B. Database & Cache (Neon PostgreSQL & Upstash Redis)

1. **Neon PostgreSQL:**
   - Buat database baru di [Neon](https://neon.tech) dan salin *connection string* (`postgres://...?sslmode=require`).
   - Masukkan ke variabel **`DB_DSN`** pada environment backend.
   - Saat backend pertama kali menyala (`main.go` -> `NewPostgresPool` -> `AutoMigrate`), seluruh tabel dan migrasi (`000001`–`000008`) akan diterapkan otomatis.
2. **Upstash Redis:**
   - Buat database Redis di [Upstash](https://upstash.com) dan salin URL koneksi (`rediss://default:<password>@<endpoint>:<port>`).
   - Masukkan ke variabel **`REDIS_URL`** dan set **`REDIS_TLS=true`** agar klien `go-redis` menggunakan TLS v1.2+.

---

### C. Object Storage (Backblaze B2 S3)

Di produksi (seperti Render yang filesystem-nya *ephemeral*), aktifkan mode S3 menggunakan Backblaze B2 agar unggahan foto profil/sampul dan dokumen SK KYC tersimpan permanen:

1. Buat **Bucket** di Backblaze B2 (misalnya `masjidgo-storage`) dan catat **S3 Endpoint** serta **Region** bucket tersebut.
2. Buat **Application Key** yang memiliki izin baca/tulis ke bucket tersebut.
3. Isi variabel environment backend berikut:
   ```env
   S3_ENDPOINT=https://s3.us-west-004.backblazeb2.com
   S3_REGION=us-west-004
   S3_BUCKET=masjidgo-storage
   S3_ACCESS_KEY_ID=<application_key_id>
   S3_SECRET_ACCESS_KEY=<application_key>
   ```
4. **Struktur Penyimpanan:**
   - Foto profil, sampul masjid, dan sampul kampanye donasi disimpan di path publik (`public/...`).
   - Dokumen SK KYC takmir disimpan di path privat (`private/kyc/...`) dan diakses oleh Admin Pusat/Pemilik melalui *presigned URL* berbatas waktu atau endpoint terproteksi backend.
5. **Konfigurasi CORS Bucket:**
   - Atur aturan CORS pada bucket Backblaze B2 agar mengizinkan origin frontend produksi (`https://<domain-vercel-anda>`) untuk operasi `GET` (dan `PUT`/`POST` jika diperlukan) agar gambar publik dapat dimuat tanpa blokir browser.

---

### D. Frontend (Vercel)

1. Impor repositori ke [Vercel](https://vercel.com).
2. Atur **Root Directory** ke `frontend`.
3. Konfigurasi Build & Output Settings:
   - **Install Command:** `bun install`
   - **Build Command:** `bun run build`
   - **Output Directory:** `dist`
4. Konfigurasi **Environment Variables** di Vercel:
   - `VITE_API_BASE_URL` = `https://<url-backend-render-anda>/api/v1`
   - `VITE_CAPTCHA_ENABLED` = `true`
   - `VITE_RECAPTCHA_SITE_KEY` = `<site_key_recaptcha_anda>`
   - `VITE_TAKMIR_URL` = *(kosongkan jika menggunakan satu domain yang sama)*
5. Routing SPA sudah ditangani oleh [`frontend/vercel.json`](frontend/vercel.json) yang mengarahkan seluruh rute (`/(.*)`) ke `/index.html`.
6. Pastikan domain Vercel Anda sudah didaftarkan di `FRONTEND_URL` atau `CORS_ORIGINS` pada environment backend agar permintaan API lintas origin diizinkan.

---

### E. Automated Backup (GitHub Actions & Skrip Lokal)

Repositori ini dilengkapi mekanisme backup otomatis melalui [`.github/workflows/weekly-backup.yml`](.github/workflows/weekly-backup.yml):

- **Jadwal Otomatis:** Berjalan setiap hari **Minggu pukul 02:00 WIB** (`cron: '0 19 * * 6'` UTC) dan dapat dijalankan manual via `workflow_dispatch`.
- **Alur Kerja:**
  1. Menginstal `postgresql-client` dan `rclone`.
  2. Melakukan `pg_dump --no-owner --no-acl` terhadap database produksi, mengompresinya menjadi `.sql.gz`, dan membuat checksum `.sha256`.
  3. Mengunggah hasil backup ke Google Drive (`gdrive:MasjidGo-Backups/`) menggunakan `rclone`.
  4. Menghapus backup di Google Drive yang berusia lebih dari 90 hari (`--min-age 90d`).
- **GitHub Secrets yang Dibutuhkan:**
  - `PROD_DB_DSN`: Connection string PostgreSQL produksi (misal dari Neon).
  - `RCLONE_CONF`: Isi lengkap konfigurasi `~/.config/rclone/rclone.conf` untuk remote `gdrive`.

Untuk backup dan restore lokal secara manual menggunakan `scripts/backup.sh` dan `scripts/restore.sh`, lihat panduan lengkapnya di [`docs/BACKUP.md`](docs/BACKUP.md).
