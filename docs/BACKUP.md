# Database & Project Backup (MasjidGo)

Dokumentasi mekanisme **Database & Project Backup** serta proses **pemulihan (restore)** untuk proyek MasjidGo.

## Komponen yang Dibackup

1. **Database PostgreSQL** (`db_<DB_NAME>_<TIMESTAMP>.dump`):
   - Menggunakan `pg_dump --format=custom --no-owner --no-acl` (terkompresi).
   - Otomatis mendeteksi container PostgreSQL yang berjalan melalui Docker Compose, atau fallback ke `pg_dump` lokal.
   - Integritas file dump langsung diverifikasi dengan `pg_restore --list`.
2. **Berkas Unggahan (`backend/uploads/`)** (`uploads_<TIMESTAMP>.tar.gz`):
   - Menyimpan dokumen KYC dan berkas unggahan aplikasi.
3. **Kode Sumber & Konfigurasi Proyek** (`project_files_<TIMESTAMP>.tar.gz` dan `env_config_<TIMESTAMP>.tar.gz`):
   - Mengarsipkan seluruh kode backend, frontend, `docker-compose.yml`, serta file `.env` (dengan izin terbatas `chmod 600`), mengecualikan `node_modules`, `dist`, dan `.git`.
4. **Verifikasi Integritas (`SHA256SUMS`)**:
   - Setiap direktori backup menghasilkan checksum SHA-256 agar integritas berkas dapat dipastikan sebelum restore.
5. **Kebijakan Retensi**:
   - Secara default menyimpan 10 backup terbaru (`BACKUP_KEEP_COUNT=10` atau `--keep N`).

## Cara Menjalankan Backup

```bash
# Backup penuh (database + project + uploads + .env)
./scripts/backup.sh

# Backup tanpa menyertakan file .env dan menyimpan maksimal 7 backup terakhir
./scripts/backup.sh --no-env --keep 7
```

### Otomatisasi dengan Cron (Harian Pukul 02:00)

```cron
0 2 * * * cd /home/nufail/Project/MasjidGo && ./scripts/backup.sh >> /home/nufail/Project/MasjidGo/backups/cron.log 2>&1
```

## Cara Menjalankan Restore

```bash
# Restore dari backup terbaru (konfirmasi interaktif)
./scripts/restore.sh --latest

# Restore hanya database ke database uji coba (non-interaktif)
./scripts/restore.sh --latest --db-only --target-db appdb_restore_test --yes

# Restore hanya file proyek & uploads dari direktori tertentu
./scripts/restore.sh backups/20261201_113500 --files-only --yes
```

Sebelum restore dijalankan, `restore.sh` otomatis menjalankan `sha256sum -c SHA256SUMS` untuk memastikan berkas backup tidak korup atau dimodifikasi.
