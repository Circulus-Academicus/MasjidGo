# Deployment, Environment & Konfigurasi Backend MasjidGo

Dokumen ini menjelaskan cara menjalankan backend MasjidGo baik menggunakan Docker Compose maupun langsung di host, beserta daftar environment variable dari [`config.go`](../backend/config/config.go) dan [`docker-compose.yml`](../docker-compose.yml).

---

## 1. Arsitektur Container (`docker-compose.yml`)

Stack di [`docker-compose.yml`](../docker-compose.yml) terdiri dari layanan:
- **PostgreSQL** (`postgres`, port internal `5432`)
- **Redis** (`redis`, port internal `6379`)
- **Backend API** (`cek_app_backend`, port internal `8080` → host `${BACKEND_PORT:-8082}`)
  - Volume upload: `./backend/uploads:/var/www/uploads` dengan `UPLOAD_DIR="/var/www/uploads"`
- **Frontend** (Vue/Vite)

### Menjalankan dengan Docker Compose
```bash
# Jalankan seluruh stack
docker compose up -d --build

# Untuk testing API lokal (menonaktifkan reCAPTCHA sementara):
CAPTCHA_ENABLED=false docker compose up -d --force-recreate backend
```

> **Catatan Permission Upload:** Jika container berjalan sebagai non-root dan gagal menulis ke `/var/www/uploads`, pastikan folder `./backend/uploads` di host dapat ditulis:
> ```bash
> mkdir -p backend/uploads && chmod -R 777 backend/uploads
> ```

---

## 2. Menjalankan Langsung di Host (Development)

```bash
cd backend

# 1. Pastikan PostgreSQL & Redis berjalan, lalu jalankan seed data demo (opsional/idempoten)
go run ./cmd/seed

# 2. Jalankan server API (default port 8080)
go run ./cmd/api
```

---

## 3. Daftar Environment Variable

Seluruh konfigurasi dimuat oleh `config.LoadConfig()` ([`config.go`](../backend/config/config.go#L52-L161)) yang otomatis membaca `.env` jika tersedia.

### Server & URL
| Variabel | Default | Keterangan |
| :--- | :--- | :--- |
| `PORT` | `8080` | Port HTTP server Fiber. |
| `APP_ENV` | `development` | Mode aplikasi (`development` / `production`). |
| `BASE_URL` | `http://localhost:8080` | Base URL backend. |
| `FRONTEND_URL` | `http://localhost:3000` | Origin frontend utama untuk CORS & link email. |
| `TAKMIR_URL` | `""` | Origin tambahan portal takmir (opsional). |
| `CORS_ORIGINS` | `""` | Daftar origin tambahan dipisahkan koma. |
| `SYSTEM_USER_ID` | `00000000-0000-7000-8000-000000000001` | UUID akun sistem untuk pencatatan auto-ledger & worker. |

### Database & Redis
| Variabel | Default | Keterangan |
| :--- | :--- | :--- |
| `DB_DSN` | `""` | Connection string PostgreSQL penuh (jika diisi, mengabaikan `DB_HOST`..`DB_SSLMODE`). |
| `DB_HOST`, `DB_PORT` | `localhost`, `5432` | Host dan port PostgreSQL. |
| `DB_USER`, `DB_PASSWORD`, `DB_NAME` | `appuser`, `secretpassword`, `appdb` | Kredensial dan nama database PostgreSQL. |
| `DB_SSLMODE` | `disable` | Mode SSL PostgreSQL (`disable` / `require`). |
| `REDIS_URL` | `""` | Connection URL Redis (jika kosong, memakai `REDIS_HOST`/`REDIS_PORT`). |
| `REDIS_HOST`, `REDIS_PORT` | `localhost`, `6379` | Host dan port Redis. |
| `REDIS_PASSWORD`, `REDIS_DB`, `REDIS_TLS` | `""`, `0`, `false` | Auth, index DB, dan enkripsi TLS Redis. |

### Autentikasi & Anti-Bot
| Variabel | Default | Keterangan |
| :--- | :--- | :--- |
| `JWT_SECRET` | `masjidgo-secret-super-key-2026` | Secret penandatanganan JWT (wajib diganti di produksi). |
| `CAPTCHA_ENABLED` | `false` (di `docker-compose.yml`: `true`) | Aktifkan validasi CAPTCHA pada auth & donasi anonim. |
| `CAPTCHA_PROVIDER` | `turnstile` (di `.env`: `recaptcha`) | Provider anti-bot (`recaptcha` / `turnstile`). |
| `CAPTCHA_SECRET_KEY` | `""` | Secret key dari Google reCAPTCHA / Cloudflare Turnstile. |

### Storage, Email & Payment Gateway (dengan Fallback Lokal)
| Variabel | Default | Keterangan |
| :--- | :--- | :--- |
| `UPLOAD_DIR` | `./uploads` | Direktori penyimpanan lokal jika S3 tidak dikonfigurasi. |
| `S3_ENDPOINT`, `S3_REGION`, `S3_BUCKET`, `S3_ACCESS_KEY_ID`, `S3_SECRET_ACCESS_KEY` | `""` | Konfigurasi Object Storage S3-compatible / Backblaze B2. Jika kosong, otomatis memakai mode lokal `UPLOAD_DIR`. |
| `SMTP_HOST`, `SMTP_PORT`, `SMTP_USER`, `SMTP_PASS`, `SMTP_FROM` | `""`, `587`, `""`, `""`, `no-reply@masjidgo.id` | Konfigurasi email SMTP. Jika `SMTP_HOST` kosong, token verifikasi dikembalikan sebagai `dev_token` pada mode dev. |
| `PAYMENT_PROVIDER` | `xendit` | Provider pembayaran aktif. |
| `XENDIT_SECRET_KEY` | `""` | API key Xendit. Jika kosong, QRIS dibuat dalam mode simulasi lokal. |
| `XENDIT_WEBHOOK_TOKEN` | `""` | Token verifikasi webhook Xendit (`x-callback-token`). |
