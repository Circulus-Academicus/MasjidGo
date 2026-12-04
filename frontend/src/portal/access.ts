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

export function portalAccessOf(user: JamaahProfile | null): PortalAccess {
  if (!user) return NO_ACCESS

  const fromServer = user as JamaahProfile & WithPortalFields
  const mosques = fromServer.mosques ?? []
  const admin = fromServer.systemRole === 'admin'
  const takmir = mosques.length > 0

  if (admin || takmir) return { admin, takmir, mosques }

  return NO_ACCESS
}

/** Dipakai komponen (mis. menu profil) untuk menampilkan tautan portal yang berhak dibuka. */
export function usePortalAccess() {
  const auth = useAuthStore()
  return computed(() => portalAccessOf(auth.user))
}
