import { computed } from 'vue'

import { useAuthStore } from '@/stores/auth'
import type { JamaahProfile } from '@/types/jamaah'

export type PortalRole = 'admin' | 'takmir'
export type MosqueMembership = {
  id: number | string
  name: string
  role: 'owner' | 'treasurer' | 'committee'
}

/**
 * Data peran yang nantinya datang dari backend lewat `GET /me` dan `GET /me/mosques`.
 * Tambahkan field ini ke `JamaahProfile` ketika API sudah tersedia.
 */
type WithPortalFields = { systemRole?: 'jamaah' | 'admin' | 'system'; mosques?: MosqueMembership[] }
export type PortalAccess = { admin: boolean; takmir: boolean; mosques: MosqueMembership[] }

const NO_ACCESS: PortalAccess = { admin: false, takmir: false, mosques: [] }

/**
 * MODE DEMO: selama login Jamaah masih dummy, peran ditebak dari email agar portal bisa dicoba.
 *   admin@...  -> Admin Pusat    takmir@...  -> Takmir (1 masjid contoh)
 * Hanya aktif saat `npm run dev` atau jika VITE_PORTAL_DEMO=true. Di build produksi MATI,
 * sehingga tanpa data peran dari server tidak ada yang bisa membuka portal.
 */
const DEMO_ENABLED = import.meta.env.DEV || import.meta.env.VITE_PORTAL_DEMO === 'true'

function demoAccess(email: string): PortalAccess {
  const name = email.trim().toLowerCase()
  if (name.startsWith('admin')) return { admin: true, takmir: false, mosques: [] }
  if (name.startsWith('takmir')) {
    return {
      admin: false,
      takmir: true,
      mosques: [{ id: 1, name: 'Masjid Agung Surakarta', role: 'owner' }],
    }
  }
  return NO_ACCESS
}

export function portalAccessOf(user: JamaahProfile | null): PortalAccess {
  if (!user) return NO_ACCESS

  const fromServer = user as JamaahProfile & WithPortalFields
  const mosques = fromServer.mosques ?? []
  const admin = fromServer.systemRole === 'admin'
  const takmir = mosques.length > 0

  if (admin || takmir) return { admin, takmir, mosques }

  return DEMO_ENABLED ? demoAccess(user.email) : NO_ACCESS
}

/** Dipakai komponen (mis. menu profil) untuk menampilkan tautan portal yang berhak dibuka. */
export function usePortalAccess() {
  const auth = useAuthStore()
  return computed(() => portalAccessOf(auth.user))
}
