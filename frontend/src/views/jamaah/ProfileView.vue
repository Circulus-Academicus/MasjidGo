<script setup lang="ts">
import { ref, onMounted } from 'vue'
import { useRouter, RouterLink } from 'vue-router'
import {
  User as UserIcon,
  Bell,
  HeartHandshake,
  LogOut,
  CheckCircle2,
  AlertCircle,
  CheckCheck,
  ChevronRight,
  Shield,
  KeyRound,
  Lock,
  Eye,
  EyeOff,
} from 'lucide-vue-next'
import JamaahLayout from '@/layouts/JamaahLayout.vue'
import { useAuthStore } from '@/stores/auth'
import { useNotificationStore } from '@/stores/notifications'
import { authService } from '@/services/authService'
import { ApiClientError } from '@/services/api'
import { donationService } from '@/services/donationService'
import { formatRupiah, formatDateTimeIndo } from '@/utils/format'
import type { Donation } from '@/types'

const router = useRouter()
const authStore = useAuthStore()
const notifStore = useNotificationStore()

const donations = ref<Donation[]>([])
const activeSection = ref<'notif' | 'donasi'>('notif')
const isLoadingDonations = ref(false)

async function loadHistory() {
  if (authStore.isAuthenticated) {
    await notifStore.fetchNotifications()
    try {
      isLoadingDonations.value = true
      const list = await donationService.getMyDonations()
      donations.value = Array.isArray(list) ? list : []
    } catch {
      donations.value = []
    } finally {
      isLoadingDonations.value = false
    }
  }
}

async function handleLogout() {
  await authStore.logout()
  router.push('/')
}

const oldPassword = ref('')
const newPassword = ref('')
const confirmPassword = ref('')
const showOldPassword = ref(false)
const showNewPassword = ref(false)
const showConfirmPassword = ref(false)
const isChangingPassword = ref(false)
const passwordSuccess = ref('')
const passwordError = ref('')

async function handleChangePassword() {
  passwordSuccess.value = ''
  passwordError.value = ''

  if (!oldPassword.value || !newPassword.value || !confirmPassword.value) {
    passwordError.value = 'Semua kolom kata sandi wajib diisi.'
    return
  }

  if (newPassword.value.length < 8) {
    passwordError.value = 'Sandi baru minimal 8 karakter.'
    return
  }

  if (newPassword.value !== confirmPassword.value) {
    passwordError.value = 'Konfirmasi sandi baru tidak cocok.'
    return
  }

  if (newPassword.value === oldPassword.value) {
    passwordError.value = 'Sandi baru tidak boleh sama dengan sandi lama.'
    return
  }

  try {
    isChangingPassword.value = true
    const res = await authService.changePassword({
      old_password: oldPassword.value,
      new_password: newPassword.value,
    })
    passwordSuccess.value = res.message || 'Kata sandi berhasil diperbarui.'
    oldPassword.value = ''
    newPassword.value = ''
    confirmPassword.value = ''
  } catch (err: unknown) {
    if (err instanceof ApiClientError) {
      passwordError.value = err.message
    } else {
      passwordError.value = 'Gagal mengubah kata sandi. Silakan coba kembali.'
    }
  } finally {
    isChangingPassword.value = false
  }
}

onMounted(() => {
  loadHistory()
})
</script>

<template>
  <JamaahLayout>
    <div class="p-4 space-y-4">
      <!-- User Profile Card -->
      <div v-if="authStore.isAuthenticated" class="bg-surface border border-line rounded-2xl p-4 shadow-card">
        <div class="flex items-center gap-3">
          <div class="w-12 h-12 rounded-full bg-primary-100 text-primary-800 flex items-center justify-center font-bold text-base border border-primary-200">
            {{ authStore.user?.name ? authStore.user.name.charAt(0).toUpperCase() : 'U' }}
          </div>
          <div class="flex-1 min-w-0">
            <h2 class="text-sm font-bold text-content-primary truncate">{{ authStore.user?.name }}</h2>
            <p class="text-xs text-content-secondary tabular-nums">{{ authStore.user?.phone }}</p>
            <div class="flex items-center gap-2 mt-1">
              <span
                v-if="authStore.isEmailVerified"
                class="text-[10px] font-semibold text-semantic-success flex items-center gap-1 bg-emerald-50 px-2 py-0.5 rounded border border-emerald-200"
              >
                <CheckCircle2 class="w-3 h-3" />
                <span>Email Terverifikasi</span>
              </span>
              <span
                v-else
                class="text-[10px] font-semibold text-amber-800 flex items-center gap-1 bg-amber-50 px-2 py-0.5 rounded border border-amber-200"
              >
                <AlertCircle class="w-3 h-3" />
                <span>Email Belum Diverifikasi</span>
              </span>
            </div>
          </div>
        </div>

        <!-- Takmir Quick Switcher Link if user manages mosque -->
        <div v-if="authStore.isTakmir" class="mt-4 pt-3 border-t border-line flex items-center justify-between">
          <div class="text-xs">
            <p class="font-bold text-content-primary">Portal Pengurus DKM</p>
            <p class="text-[11px] text-content-secondary">Kelola kegiatan & kas masjid Anda</p>
          </div>
          <RouterLink
            to="/takmir"
            class="px-3 py-1.5 bg-primary-700 text-white font-bold text-xs rounded-lg hover:bg-primary-800 transition flex items-center gap-1 shadow-sm"
          >
            <span>Buka Takmir</span>
            <ChevronRight class="w-3.5 h-3.5" />
          </RouterLink>
        </div>

        <div v-if="authStore.isAdmin" class="mt-2 pt-2 border-t border-line flex items-center justify-between">
          <div class="text-xs">
            <p class="font-bold text-content-primary">Admin Pusat</p>
            <p class="text-[11px] text-content-secondary">Tata Kelola & Verifikasi KYC</p>
          </div>
          <RouterLink
            to="/admin"
            class="px-3 py-1.5 bg-slate-900 text-white font-bold text-xs rounded-lg hover:bg-slate-800 transition flex items-center gap-1 shadow-sm"
          >
            <Shield class="w-3.5 h-3.5" />
            <span>Panel Admin</span>
          </RouterLink>
        </div>
      </div>

      <!-- Guest Login Prompt -->
      <div v-else class="p-6 bg-surface border border-line rounded-2xl text-center shadow-card">
        <UserIcon class="w-10 h-10 text-content-muted mx-auto mb-2" />
        <h3 class="text-sm font-bold text-content-primary">Masuk atau Buat Akun</h3>
        <p class="text-xs text-content-secondary mt-1 max-w-xs mx-auto">
          Dapatkan akses riwayat donasi, simpan tiket kajian, dan notifikasi jadwal sholat.
        </p>
        <RouterLink
          to="/auth"
          class="mt-4 inline-block px-5 py-2.5 bg-primary-700 text-white font-bold text-xs rounded-xl hover:bg-primary-800 transition shadow-sm"
        >
          Masuk / Daftar Akun
        </RouterLink>
      </div>

      <!-- Banner: Daftarkan Masjid Sekarang (Wizard Takmir) -->
      <section
        class="bg-gradient-to-r from-emerald-800 to-primary-700 text-white rounded-2xl p-4 shadow-card border border-emerald-900 flex items-center justify-between"
      >
        <div class="pr-3">
          <span class="text-[10px] font-bold uppercase tracking-wider bg-white/20 px-2 py-0.5 rounded">
            Khusus Pengurus DKM
          </span>
          <h3 class="text-sm font-bold mt-1">Daftarkan Masjid Sekarang</h3>
          <p class="text-[11px] text-emerald-100 mt-0.5">
            Akses scanner tiket, kupon konsumsi, dan buku kas standar PSAK 100% gratis.
          </p>
        </div>

        <RouterLink
          to="/takmir/onboarding"
          class="px-3 py-2 bg-white text-primary-900 font-black text-xs rounded-xl shadow shrink-0 hover:bg-emerald-50 transition"
        >
          Mulai KYC &rarr;
        </RouterLink>
      </section>

      <!-- Section: Ubah Kata Sandi -->
      <section v-if="authStore.isAuthenticated" class="bg-surface border border-line rounded-2xl p-4 shadow-card">
        <div class="flex items-center gap-2 mb-3">
          <KeyRound class="w-4 h-4 text-primary-700" />
          <h3 class="text-xs font-bold text-content-primary">Ubah Kata Sandi</h3>
        </div>

        <form @submit.prevent="handleChangePassword" class="space-y-3">
          <div>
            <label for="old-password" class="block text-xs font-semibold text-content-secondary mb-1">
              Sandi Lama
            </label>
            <div class="relative">
              <Lock class="w-4 h-4 text-content-muted absolute left-3 top-3 pointer-events-none" />
              <input
                id="old-password"
                v-model="oldPassword"
                :type="showOldPassword ? 'text' : 'password'"
                placeholder="Masukkan sandi lama"
                autocomplete="current-password"
                required
                class="w-full pl-9 pr-10 py-2 text-xs border border-line rounded-lg focus:border-primary-600 focus:outline-none bg-page text-content-primary"
              />
              <button
                type="button"
                @click="showOldPassword = !showOldPassword"
                class="absolute right-3 top-2.5 text-content-muted hover:text-content-primary p-0.5"
                :aria-label="showOldPassword ? 'Sembunyikan sandi lama' : 'Tampilkan sandi lama'"
              >
                <EyeOff v-if="showOldPassword" class="w-4 h-4" />
                <Eye v-else class="w-4 h-4" />
              </button>
            </div>
          </div>

          <div>
            <label for="new-password" class="block text-xs font-semibold text-content-secondary mb-1">
              Sandi Baru
            </label>
            <div class="relative">
              <Lock class="w-4 h-4 text-content-muted absolute left-3 top-3 pointer-events-none" />
              <input
                id="new-password"
                v-model="newPassword"
                :type="showNewPassword ? 'text' : 'password'"
                placeholder="Minimal 8 karakter"
                autocomplete="new-password"
                minlength="8"
                required
                class="w-full pl-9 pr-10 py-2 text-xs border border-line rounded-lg focus:border-primary-600 focus:outline-none bg-page text-content-primary"
              />
              <button
                type="button"
                @click="showNewPassword = !showNewPassword"
                class="absolute right-3 top-2.5 text-content-muted hover:text-content-primary p-0.5"
                :aria-label="showNewPassword ? 'Sembunyikan sandi baru' : 'Tampilkan sandi baru'"
              >
                <EyeOff v-if="showNewPassword" class="w-4 h-4" />
                <Eye v-else class="w-4 h-4" />
              </button>
            </div>
            <p class="text-[10px] text-content-muted mt-1">Minimal 8 karakter.</p>
          </div>

          <div>
            <label for="confirm-password" class="block text-xs font-semibold text-content-secondary mb-1">
              Konfirmasi Sandi Baru
            </label>
            <div class="relative">
              <Lock class="w-4 h-4 text-content-muted absolute left-3 top-3 pointer-events-none" />
              <input
                id="confirm-password"
                v-model="confirmPassword"
                :type="showConfirmPassword ? 'text' : 'password'"
                placeholder="Ulangi sandi baru"
                autocomplete="new-password"
                minlength="8"
                required
                class="w-full pl-9 pr-10 py-2 text-xs border border-line rounded-lg focus:border-primary-600 focus:outline-none bg-page text-content-primary"
              />
              <button
                type="button"
                @click="showConfirmPassword = !showConfirmPassword"
                class="absolute right-3 top-2.5 text-content-muted hover:text-content-primary p-0.5"
                :aria-label="showConfirmPassword ? 'Sembunyikan konfirmasi sandi baru' : 'Tampilkan konfirmasi sandi baru'"
              >
                <EyeOff v-if="showConfirmPassword" class="w-4 h-4" />
                <Eye v-else class="w-4 h-4" />
              </button>
            </div>
          </div>

          <!-- Notifikasi Sukses / Gagal -->
          <div
            v-if="passwordSuccess"
            class="p-3 bg-emerald-50 border border-emerald-200 rounded-xl text-xs text-semantic-success flex items-start gap-2"
          >
            <CheckCircle2 class="w-4 h-4 shrink-0 mt-0.5 text-semantic-success" />
            <span class="flex-1 font-medium">{{ passwordSuccess }}</span>
          </div>

          <div
            v-if="passwordError"
            class="p-3 bg-red-50 border border-red-200 rounded-xl text-xs text-semantic-danger flex items-start gap-2"
          >
            <AlertCircle class="w-4 h-4 shrink-0 mt-0.5 text-semantic-danger" />
            <span class="flex-1 font-medium">{{ passwordError }}</span>
          </div>

          <button
            type="submit"
            :disabled="isChangingPassword"
            class="w-full py-2.5 bg-primary-700 hover:bg-primary-800 text-white font-bold text-xs rounded-xl transition shadow-sm disabled:opacity-50"
          >
            {{ isChangingPassword ? 'Memproses...' : 'Ubah Kata Sandi' }}
          </button>
        </form>
      </section>

      <!-- Segmented Tab: Notifikasi vs Riwayat Donasi -->
      <div class="border-b border-line bg-slate-50 rounded-xl p-1 grid grid-cols-2 text-xs font-bold border">
        <button
          type="button"
          @click="activeSection = 'notif'"
          :class="[
            'py-2 rounded-lg transition flex items-center justify-center gap-1.5',
            activeSection === 'notif' ? 'bg-white text-primary-800 shadow-sm' : 'text-content-secondary hover:text-content-primary',
          ]"
        >
          <Bell class="w-4 h-4" />
          <span>Notifikasi In-App</span>
          <span
            v-if="notifStore.unreadCount > 0"
            class="px-1.5 py-0.2 rounded-full bg-semantic-danger text-white text-[10px] font-bold tabular-nums"
          >
            {{ notifStore.unreadCount }}
          </span>
        </button>

        <button
          type="button"
          @click="activeSection = 'donasi'"
          :class="[
            'py-2 rounded-lg transition flex items-center justify-center gap-1.5',
            activeSection === 'donasi' ? 'bg-white text-primary-800 shadow-sm' : 'text-content-secondary hover:text-content-primary',
          ]"
        >
          <HeartHandshake class="w-4 h-4" />
          <span>Riwayat Donasi</span>
        </button>
      </div>

      <!-- Section 1: In-App Notifications -->
      <div v-if="activeSection === 'notif'" class="space-y-3">
        <div class="flex items-center justify-between text-xs px-1">
          <span class="font-bold text-content-primary">Kotak Masuk Pemberitahuan</span>
          <button
            v-if="notifStore.notifications.length > 0"
            type="button"
            @click="notifStore.markAllAsRead"
            class="text-[11px] font-semibold text-primary-700 hover:underline flex items-center gap-1"
          >
            <CheckCheck class="w-3.5 h-3.5" />
            <span>Tandai Semua Dibaca</span>
          </button>
        </div>

        <div v-if="notifStore.notifications.length === 0" class="p-8 bg-surface border border-line rounded-2xl text-center">
          <Bell class="w-8 h-8 text-content-muted mx-auto mb-2" />
          <p class="text-xs text-content-secondary">Belum ada notifikasi baru.</p>
        </div>

        <div v-else class="space-y-2">
          <div
            v-for="n in notifStore.notifications"
            :key="n.id"
            @click="notifStore.markAsRead(n.id)"
            :class="[
              'p-3 rounded-xl border text-xs transition cursor-pointer',
              !n.read_at
                ? 'bg-emerald-50/60 border-emerald-200'
                : 'bg-surface border-line text-content-secondary',
            ]"
          >
            <div class="flex items-center justify-between mb-1">
              <span class="font-bold text-content-primary">{{ n.payload.title || 'Pemberitahuan Sistem' }}</span>
              <span class="text-[10px] text-content-muted tabular-nums">{{ formatDateTimeIndo(n.scheduled_at) }}</span>
            </div>
            <p class="text-content-secondary">{{ n.payload.message || 'Pemberitahuan akun baru.' }}</p>
          </div>
        </div>
      </div>

      <!-- Section 2: Donation History -->
      <div v-else class="space-y-3">
        <div v-if="isLoadingDonations" class="space-y-2">
          <div v-for="i in 3" :key="i" class="h-16 bg-slate-100 rounded-xl animate-pulse"></div>
        </div>

        <div v-else-if="donations.length === 0" class="p-8 bg-surface border border-line rounded-2xl text-center">
          <HeartHandshake class="w-8 h-8 text-content-muted mx-auto mb-2" />
          <p class="text-xs text-content-secondary">Belum ada riwayat donasi yang tercatat.</p>
        </div>

        <div v-else class="space-y-2">
          <div
            v-for="d in donations"
            :key="d.id"
            class="p-3 bg-surface border border-line rounded-xl text-xs space-y-1 shadow-card"
          >
            <div class="flex items-center justify-between">
              <span class="font-bold text-content-primary">{{ d.campaign?.mosque?.name || 'Masjid Resmi' }}</span>
              <span class="font-black text-primary-700 tabular-nums">{{ formatRupiah(d.amount) }}</span>
            </div>
            <div class="flex items-center justify-between text-[11px] text-content-secondary">
              <span class="tabular-nums">{{ formatDateTimeIndo(d.created_at) }}</span>
              <span
                :class="[
                  'px-2 py-0.5 rounded font-bold uppercase text-[9px]',
                  d.status === 'paid' ? 'bg-emerald-100 text-emerald-800' : 'bg-amber-100 text-amber-800',
                ]"
              >
                {{ d.status }}
              </span>
            </div>
          </div>
        </div>
      </div>

      <!-- Logout Button (if logged in) -->
      <div v-if="authStore.isAuthenticated" class="pt-4">
        <button
          type="button"
          @click="handleLogout"
          class="w-full py-2.5 rounded-xl border border-red-200 bg-red-50 text-semantic-danger font-bold text-xs hover:bg-red-100 transition flex items-center justify-center gap-2"
        >
          <LogOut class="w-4 h-4" />
          <span>Keluar dari Akun</span>
        </button>
      </div>
    </div>
  </JamaahLayout>
</template>
