import { computed } from 'vue'

import { useAuthStore } from '@/stores/auth'

import { usePortalAccess, type MosqueMembership } from './access'

const ROLE_LABEL: Record<MosqueMembership['role'], string> = {
  owner: 'Owner',
  treasurer: 'Bendahara',
  committee: 'Panitia',
}

/** Identitas yang ditampilkan di header portal, diambil dari akun Jamaah yang sedang masuk. */
export function usePortalIdentity() {
  const auth = useAuthStore()
  const access = usePortalAccess()

  const name = computed(() => auth.profile.name || 'Pengguna')
  const email = computed(() => auth.profile.email)
  const firstName = computed(() => name.value.split(' ')[0] ?? name.value)
  const initials = computed(() =>
    name.value
      .split(' ')
      .filter(Boolean)
      .slice(0, 2)
      .map((part) => part[0]?.toUpperCase() ?? '')
      .join(''),
  )
  const mosque = computed(() => access.value.mosques[0])
  const mosqueName = computed(() => mosque.value?.name ?? 'Belum ada masjid')
  const takmirRole = computed(() => (mosque.value ? ROLE_LABEL[mosque.value.role] : 'Takmir'))

  return { name, email, firstName, initials, mosqueName, takmirRole }
}
