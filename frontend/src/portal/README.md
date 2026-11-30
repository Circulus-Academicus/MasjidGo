# Portal Admin & Takmir (di dalam aplikasi frontend)

Kode portal hidup di `src/portal/` dan hanya tersambung ke aplikasi lewat **3 baris** di `src/router/index.ts`.

## Rute
| Rute | Untuk |
|---|---|
| `/portal/masuk` | Login portal (demo: pilih Admin Pusat / Takmir) |
| `/admin/...` | Dashboard, KYC (daftar + detail), Moderasi, Masjid, Webhook |
| `/takmir/...` | Ringkasan, KYC, Kajian, Jumat Berkah, Scan, Kas, Petugas, Panitia, Donasi, Pengaturan, Lainnya |

## Struktur
```
src/portal/
  routes.ts        # portalRoutes + installPortalGuards (penjaga rute)
  store.ts         # sesi demo + state dialog admin   (TODO: ganti dengan useAuthStore)
  tkStore.ts       # state portal takmir
  data.ts          # data dummy admin
  assets/          # admin.css (.adm), takmir.css (.tk), portal.css (font)
  components/ views/   # portal admin
  tk/                  # portal takmir
postcss.config.js  # memberi awalan .adm / .tk pada CSS portal agar tidak bentrok dengan CSS Jamaah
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
Login portal sekarang masih demo dan terpisah dari login Jamaah.
