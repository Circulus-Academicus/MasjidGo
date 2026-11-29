<script setup lang="ts">
import { computed, ref, watch } from 'vue'

import AppModal from '@/components/ui/AppModal.vue'
import ChangePasswordForm from './ChangePasswordForm.vue'
import HelpPanel from './HelpPanel.vue'
import NotificationSettingsPanel from './NotificationSettingsPanel.vue'
import ProfileEditForm from './ProfileEditForm.vue'
import type { SettingKey } from './ProfileMenuList.vue'

type ProfileFields = {
  name: string
  phone: string
  city: string
}

const props = defineProps<{
  activeKey: SettingKey | null
  profile: ProfileFields
}>()

defineEmits<{
  close: []
  saveProfile: [payload: ProfileFields]
  saveNotifications: []
}>()

// Panel terakhir tetap tampil selama animasi tutup, tidak berkedip jadi panel lain.
const lastKey = ref<SettingKey>('edit')
const panel = computed(() => props.activeKey ?? lastKey.value)

// Naik setiap kali dialog dibuka agar panel form dibuat ulang dengan data segar.
const session = ref(0)

watch(
  () => props.activeKey,
  (key) => {
    if (!key) return

    lastKey.value = key
    session.value += 1
  },
  { immediate: true },
)
</script>

<template>
  <AppModal :open="activeKey !== null" title="Pengaturan akun" @close="$emit('close')">
    <ProfileEditForm
      v-if="panel === 'edit'"
      :key="`edit-${session}`"
      :profile="profile"
      @save="$emit('saveProfile', $event)"
      @close="$emit('close')"
    />

    <ChangePasswordForm
      v-else-if="panel === 'sandi'"
      :key="`sandi-${session}`"
      @close="$emit('close')"
    />

    <NotificationSettingsPanel
      v-else-if="panel === 'notifikasi'"
      :key="`notifikasi-${session}`"
      @save="$emit('saveNotifications')"
      @close="$emit('close')"
    />

    <HelpPanel v-else @close="$emit('close')" />
  </AppModal>
</template>
