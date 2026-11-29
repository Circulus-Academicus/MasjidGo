# MasjidGo — Portal Jamaah (frontend)

Aplikasi web untuk jamaah: menjelajahi masjid, mengambil tiket kajian dan kupon Jumat Berkah,
berdonasi lewat QRIS, tasbih & dzikir harian, kompas kiblat, serta mengajukan pendaftaran masjid.
Cakupan repositori ini hanya **sisi jamaah** (dashboard takmir dan admin ada di luar).

> **Status:** data masih dummy (belum terhubung backend). Alur data dirancang agar penggantinya
> tinggal satu lapis, lihat [Alur data](#alur-data).

## Teknologi

Vue 3 · TypeScript · Vite · Pinia · Vue Router · Tailwind CSS 4 · Vitest

## Menjalankan

Prasyarat: Node `^22.18` atau `>=24.12`, dan [Bun](https://bun.sh) untuk memasang dependensi.

```sh
bun install
cp .env.example .env     # isi VITE_TAKMIR_URL bila dashboard takmir sudah ada
bun run dev
```

| Perintah | Fungsi |
|---|---|
| `bun run dev` | Server pengembangan |
| `bun run build` | Type-check lalu build produksi ke `dist/` |
| `bun run test` | Jalankan tes sekali (`test:watch` untuk mode pantau) |
| `bun run lint` | oxlint + ESLint (dengan perbaikan otomatis) |
| `bun run format` | Rapikan kode dengan Prettier |

## Variabel lingkungan

| Nama | Keterangan |
|---|---|
| `VITE_TAKMIR_URL` | Alamat dashboard takmir. Tombol "Buka dashboard takmir" di Profil membuka alamat ini; bila kosong, tombolnya nonaktif. |

Nilai `VITE_*` **tertanam saat build**, jadi ubah lalu build ulang.

## Struktur

```
src/
├── views/          Halaman (satu per rute)
├── components/     Komponen, dikelompokkan per fitur (jamaah/, layout/, ui/, ...)
├── stores/         State Pinia: auth, events, tickets, tasbih, mosqueApplication
├── services/       Batas ke API (sekarang dummy)
├── mocks/          Data dummy
├── composables/    Logika yang dipakai ulang (useQibla, useDropdownMenu, ...)
├── utils/          Fungsi murni + tesnya di utils/__tests__/
├── types/          Tipe TypeScript bersama
├── constants/      Navigasi dan tautan
└── router/         Rute + guard login
```

## Alur data

```
View/komponen → store (Pinia) → service → (sekarang: dummy) → API backend
```

- **View** tidak mengimpor data dummy langsung; data diambil dari store.
- **Service** (`src/services/`) adalah satu-satunya tempat yang perlu diganti dengan `fetch`
  ke API. Hasilnya berbentuk `{ ok: true, data } | { ok: false, message }`.
- **Sesi** disimpan di perangkat (`localStorage`/`sessionStorage`); kata sandi tidak pernah disimpan.
- Halaman bertanda `requiresAuth` di router butuh login; `guestOnly` untuk halaman masuk/daftar.

## Tes

Tes saat ini mencakup fungsi murni di `src/utils/` (validasi, tanggal, status kegiatan, waktu salat,
arah kiblat). Tes store dan komponen belum ada.

```sh
bun run test
```

## Docker

```sh
docker build --build-arg VITE_TAKMIR_URL=https://takmir.example.com -t masjidgo-frontend .
docker run -p 8080:80 masjidgo-frontend
```

Dependensi dipasang dari `bun.lock` (`--frozen-lockfile`), jadi **commit `bun.lock` setiap
mengubah `package.json`**. Permintaan `/api/*` diteruskan nginx ke `http://backend:8080`
(nama layanan Docker `backend`); selama backend belum ada, permintaan itu membalas 502 dan
aplikasi tetap berjalan.

## Catatan pengerjaan

Daftar revisi dan statusnya ada di [`REVISI.md`](./REVISI.md).
