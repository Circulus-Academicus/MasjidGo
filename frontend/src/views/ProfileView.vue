<script setup lang="ts">
import { computed, onMounted, ref } from 'vue'
import { useRouter } from 'vue-router'

import AppLayout from '@/components/layout/AppLayout.vue'
import AppIcon from '@/components/ui/AppIcon.vue'
import PageBanner from '@/components/ui/PageBanner.vue'
import type { IconName } from '@/components/ui/icons'
import ProfileIdentityCard from '@/components/jamaah/profile/ProfileIdentityCard.vue'
import MosqueApplicationCard from '@/components/jamaah/profile/MosqueApplicationCard.vue'
import ProfileMenuList, { type SettingKey } from '@/components/jamaah/profile/ProfileMenuList.vue'
import ProfileSettingModal from '@/components/jamaah/profile/ProfileSettingModal.vue'
import { useToast } from '@/composables/useToast'
import { fetchUserDonations } from '@/services/donationService'
import {
  PROFILE_PHOTO_ACCEPT,
  prepareProfilePhoto,
} from '@/services/profilePhotoService'
import { useAuthStore } from '@/stores/auth'
import { useTicketStore } from '@/stores/tickets'

const router = useRouter()
const { show } = useToast()
const ticketStore = useTicketStore()

ticketStore.ensureLoaded()

const auth = useAuthStore()
const profile = computed(() => auth.profile)
const activeModal = ref<SettingKey | null>(null)
const donationCount = ref<number | string>('–')
const photoInput = ref<HTMLInputElement | null>(null)
const isProcessingPhoto = ref(false)

const kajianCount = computed(() => {
  if (ticketStore.status !== 'success') return '–'

  return ticketStore.tickets.filter((ticket) => ticket.category === 'Kajian').length
})

const stats = computed<{ label: string; value: number | string; icon: IconName; amber?: boolean }[]>(() => [
  { label: 'Kajian diikuti', value: kajianCount.value, icon: 'bookOpen' },
  {
    label: 'Tiket aktif',
    value: ticketStore.status === 'success' ? ticketStore.activeCount : '–',
    icon: 'ticket',
  },
  { label: 'Program donasi', value: donationCount.value, icon: 'wallet', amber: true },
])

onMounted(async () => {
  const result = await fetchUserDonations()

  if (result.ok) donationCount.value = result.data.length
})

async function handleSaveProfile(payload: { name: string; phone: string; city: string }) {
  if (!payload.name.trim()) {
    show('Nama tidak boleh kosong ya.', 'warning')
    return
  }

  const result = await auth.updateProfile({
    name: payload.name.trim(),
    phone: payload.phone.trim() || profile.value.phone,
    city: payload.city.trim() || profile.value.city,
  })

  if (!result.ok) {
    show(result.message, 'warning')
    return
  }

  activeModal.value = null
  show('Perubahan profil berhasil disimpan.', 'success')
}

function handleSaveNotifications() {
  activeModal.value = null
  show('Pengaturan notifikasi disimpan.', 'success')
}

function requestPhotoChange() {
  if (isProcessingPhoto.value) return

  photoInput.value?.click()
}

async function handlePhotoSelected(event: Event) {
  const input = event.target as HTMLInputElement
  const file = input.files?.[0]

  input.value = ''

  if (!file) return

  isProcessingPhoto.value = true

  const result = await prepareProfilePhoto(file)

  isProcessingPhoto.value = false

  if (!result.ok) {
    show(result.message, 'warning')
    return
  }

  auth.updateAvatar(result.data)
  show('Foto profil berhasil diperbarui.', 'success')
}

function removePhoto() {
  auth.updateAvatar(null)
  show('Foto profil dihapus.', 'info')
}

function handleLogout() {
  auth.logout()
  show('Kamu sudah keluar dari akun.', 'info')
  router.push('/')
}
</script>

<template>
  <AppLayout>
    <div class="space-y-6">
      <!-- Header -->
      <PageBanner
        badge="Akun Jamaah"
        title="Profil saya"
        description="Kelola info akun, riwayat aktivitas, dan pengingatmu."
      >
        <template #actions>
          <button
            type="button"
            class="btn btn-outline btn-md w-fit border-white bg-white text-primary-dark hover:bg-primary-soft"
            @click="activeModal = 'edit'"
          >
            <AppIcon name="settings" :size="16" />
            Ubah profil
          </button>
        </template>
      </PageBanner>

      <!-- Ubah bagian grid utama ini -->
      <div class="grid min-w-0 gap-5 lg:grid-cols-3 lg:items-start">
        <ProfileIdentityCard
          class="min-w-0"
          :name="profile.name"
          :email="profile.email"
          :phone="profile.phone"
          :city="profile.city"
          :joined-at="profile.joinedAt"
          :avatar-url="profile.avatarUrl"
          @change-photo="requestPhotoChange"
          @remove-photo="removePhoto"
        />

        <div class="min-w-0 space-y-5 lg:col-span-2">
          <div class="grid grid-cols-3 gap-2 sm:gap-3">
            <div
              v-for="stat in stats"
              :key="stat.label"
              class="card min-w-0 p-3 sm:p-4"
              :class="stat.amber ? 'border-secondary/25' : 'border-primary-muted'"
            >
              <span
                class="flex h-7 w-7 items-center justify-center rounded-lg sm:h-8 sm:w-8"
                :class="stat.amber ? 'bg-secondary-soft text-secondary' : 'bg-primary-soft text-primary-dark'"
              >
                <AppIcon :name="stat.icon" :size="15" />
              </span>
              <p
                class="mt-2.5 text-xl font-extrabold sm:mt-3 sm:text-2xl"
                :class="stat.amber ? 'text-secondary' : 'text-primary-dark'"
              >
                {{ stat.value }}
              </p>
              <p class="mt-0.5 truncate text-[11px] leading-snug text-text-muted">{{ stat.label }}</p>
            </div>
          </div>

          <MosqueApplicationCard />

          <ProfileMenuList @select="activeModal = $event" @logout="handleLogout" />
        </div>
      </div>

      <ProfileSettingModal
        :active-key="activeModal"
        :profile="{ name: profile.name, phone: profile.phone, city: profile.city }"
        @close="activeModal = null"
        @save-profile="handleSaveProfile"
        @save-notifications="handleSaveNotifications"
      />

      <input
        ref="photoInput"
        type="file"
        :accept="PROFILE_PHOTO_ACCEPT"
        class="hidden"
        @change="handlePhotoSelected"
      />
    </div>
  </AppLayout>
</template>
