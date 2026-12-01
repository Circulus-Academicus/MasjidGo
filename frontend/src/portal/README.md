# Portal Admin & Takmir (di dalam aplikasi frontend)

Kode portal hidup di `src/portal/` dan hanya tersambung ke aplikasi lewat **3 baris** di `src/router/index.ts`.

## Rute
| Rute | Untuk |
|---|---|
| `/masuk` | Login Jamaah (satu-satunya pintu masuk, milik aplikasi Jamaah) |
| `/admin/...` | Dashboard, KYC (daftar + detail), Moderasi, Masjid, Webhook |
| `/takmir/...` | Ringkasan, KYC, Kajian, Jumat Berkah, Scan, Kas, Petugas, Panitia, Donasi, Pengaturan, Lainnya |
| `/portal/masuk` | Dialihkan ke `/masuk` |

## Akses portal
Portal memakai akun Jamaah (`useAuthStore`). Peran dibaca di `access.ts`:
- **Admin**: `systemRole === 'admin'`
- **Takmir**: punya minimal satu masjid di `mosques` (dari `GET /me/mosques`)

Tautan **Portal Admin / Portal Takmir** muncul di menu profil Jamaah hanya untuk akun yang berhak.

**Mode demo** (login Jamaah masih dummy): saat `npm run dev` peran ditebak dari email.
`admin@...` = Admin, `takmir@...` = Takmir; password bebas. Di build produksi mode demo MATI
(aktifkan dengan `VITE_PORTAL_DEMO=true` bila perlu). Hapus blok `demoAccess` di `access.ts`
setelah backend mengirim `systemRole` dan `mosques`.

## Struktur
```
src/portal/
  routes.ts      # portalRoutes + installPortalGuards
  access.ts      # peran dari akun (admin / takmir) + mode demo
  identity.ts    # nama, inisial, masjid untuk header portal
  store.ts       # state dialog/drawer admin
  tkStore.ts     # state portal takmir
  data.ts        # data dummy admin
  assets/        # admin.css (.adm), takmir.css (.tk), portal.css (font)
  components/ views/   # portal admin
  tk/                  # portal takmir
postcss.config.js  # awalan .adm / .tk agar CSS portal tidak bentrok dengan CSS Jamaah
```

## Perubahan di `src/router/index.ts`
```ts
// 1) import (di atas, bersama import lain)
import { portalRoutes, installPortalGuards } from '@/portal/routes'

// 2) di dalam routes: [ ... ] tambahkan baris ini (sebelum rute '/:pathMatch(.*)*')
...portalRoutes,

// 3) setelah const router = createRouter({...}) dan sebelum export default router
installPortalGuards(router)
```

## Dependensi tambahan
```bash
bun add @lucide/vue
bun add -d postcss postcss-prefix-selector
```

## Catatan keamanan
Penjaga rute hanya kenyamanan UI. Hak akses sebenarnya wajib dicek di server
(`system_role` di JWT untuk admin; `mosque_members` / `GET /me/mosques` untuk takmir).
Peran di sisi klien hanya menentukan menu dan rute yang tampil. Jangan dipercaya sebagai otorisasi.
