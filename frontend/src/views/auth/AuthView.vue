<script setup lang="ts">
import { ref } from 'vue'
import { useRouter, useRoute, RouterLink } from 'vue-router'
import { AlertCircle, Lock, Mail, Phone, User, CheckCircle2 } from 'lucide-vue-next'
import { authService } from '@/services/authService'
import { useAuthStore } from '@/stores/auth'
import CaptchaWidget from '@/components/CaptchaWidget.vue'
import { ApiClientError } from '@/services/api'

const router = useRouter()
const route = useRoute()
const authStore = useAuthStore()

const currentTab = ref<'login' | 'register'>('login')
const isSubmitting = ref(false)
const errorMessage = ref('')
const unverifiedEmail = ref('')

// Login form
const loginIdentifier = ref('')
const loginPassword = ref('')
const loginCaptchaToken = ref('')

// Register form
const registerName = ref('')
const registerPhone = ref('+62')
const registerEmail = ref('')
const registerPassword = ref('')
const registerCaptchaToken = ref('')

async function handleLogin() {
  if (!loginIdentifier.value || !loginPassword.value) {
    errorMessage.value = 'Silakan isi email atau nomor ponsel dan kata sandi.'
    return
  }
  try {
    isSubmitting.value = true
    errorMessage.value = ''
    unverifiedEmail.value = ''

    const isEmail = loginIdentifier.value.includes('@')
    const payload = {
      email: isEmail ? loginIdentifier.value.trim() : undefined,
      phone: !isEmail ? loginIdentifier.value.trim() : undefined,
      password: loginPassword.value,
      captcha_token: loginCaptchaToken.value || undefined,
    }

    await authStore.login(payload)
    const redirect = (route.query.redirect as string) || '/'
    router.push(redirect)
  } catch (err: unknown) {
    if (err instanceof ApiClientError) {
      if (err.code === 'EMAIL_NOT_VERIFIED') {
        unverifiedEmail.value = loginIdentifier.value.includes('@') ? loginIdentifier.value.trim() : ''
        errorMessage.value = 'Email akun Anda belum diverifikasi. Silakan periksa kotak masuk atau kirim ulang tautan aktivasi.'
      } else {
        errorMessage.value = err.message
      }
    } else {
      errorMessage.value = 'Gagal masuk akun. Periksa koneksi internet Anda.'
    }
  } finally {
    isSubmitting.value = false
  }
}

async function handleRegister() {
  if (!registerName.value || !registerPhone.value || !registerEmail.value || !registerPassword.value) {
    errorMessage.value = 'Semua kolom pendaftaran wajib diisi.'
    return
  }
  if (!registerPhone.value.startsWith('+62')) {
    errorMessage.value = 'Nomor HP harus diawali dengan format +62.'
    return
  }

  try {
    isSubmitting.value = true
    errorMessage.value = ''

    await authService.register({
      name: registerName.value.trim(),
      phone: registerPhone.value.trim(),
      email: registerEmail.value.trim(),
      password: registerPassword.value,
      captcha_token: registerCaptchaToken.value || undefined,
    })

    // Forward to pending activation screen without saving JWT
    router.push({
      path: '/verify-email/pending',
      query: { email: registerEmail.value.trim() },
    })
  } catch (err: unknown) {
    if (err instanceof ApiClientError) {
      errorMessage.value = err.message
    } else {
      errorMessage.value = 'Pendaftaran akun gagal. Silakan coba kembali.'
    }
  } finally {
    isSubmitting.value = false
  }
}

function handleResendForUnverified() {
  if (unverifiedEmail.value) {
    router.push({
      path: '/verify-email/pending',
      query: { email: unverifiedEmail.value },
    })
  }
}
</script>

<template>
  <div class="min-h-screen bg-page flex flex-col justify-center items-center p-4">
    <div class="w-full max-w-md bg-surface border border-line rounded-2xl shadow-card overflow-hidden">
      <!-- Top Brand Header -->
      <div class="px-6 pt-6 pb-4 text-center border-b border-line bg-slate-50">
        <div class="w-10 h-10 rounded-xl bg-primary-700 text-white font-black text-lg mx-auto flex items-center justify-center mb-2 shadow-sm">
          M
        </div>
        <h2 class="text-lg font-bold text-content-primary">MasjidGo</h2>
        <p class="text-xs text-content-secondary mt-0.5">Satu Akun untuk Semua Layanan Masjid & Ibadah</p>

        <!-- Segmented Tab: Masuk vs Daftar -->
        <div class="grid grid-cols-2 p-1 bg-slate-200/80 rounded-xl mt-4 border border-line text-xs font-bold">
          <button
            type="button"
            @click="currentTab = 'login'; errorMessage = ''"
            :class="[
              'py-2 rounded-lg transition',
              currentTab === 'login' ? 'bg-white text-content-primary shadow-sm' : 'text-content-secondary hover:text-content-primary',
            ]"
          >
            Masuk
          </button>
          <button
            type="button"
            @click="currentTab = 'register'; errorMessage = ''"
            :class="[
              'py-2 rounded-lg transition',
              currentTab === 'register' ? 'bg-white text-content-primary shadow-sm' : 'text-content-secondary hover:text-content-primary',
            ]"
          >
            Daftar Akun
          </button>
        </div>
      </div>

      <!-- Error / Alert Banner -->
      <div v-if="errorMessage" class="p-4 mx-6 mt-4 bg-red-50 border border-red-200 rounded-xl text-xs text-semantic-danger flex items-start gap-2">
        <AlertCircle class="w-4 h-4 shrink-0 mt-0.5" />
        <div class="flex-1">
          <p>{{ errorMessage }}</p>
          <button
            v-if="unverifiedEmail"
            type="button"
            @click="handleResendForUnverified"
            class="mt-2 font-bold underline text-red-900 block"
          >
            Buka Halaman Kirim Ulang Verifikasi &rarr;
          </button>
        </div>
      </div>

      <!-- Form: Masuk -->
      <form v-if="currentTab === 'login'" @submit.prevent="handleLogin" class="p-6 space-y-4">
        <div>
          <label class="block text-xs font-semibold text-content-secondary mb-1">
            Email atau Nomor HP
          </label>
          <div class="relative">
            <Mail class="w-4 h-4 text-content-muted absolute left-3 top-3" />
            <input
              v-model="loginIdentifier"
              type="text"
              placeholder="nama@email.com atau +62812..."
              required
              class="w-full pl-9 pr-3 py-2 text-xs border border-line rounded-lg focus:border-primary-600 focus:outline-none bg-page"
            />
          </div>
        </div>

        <div>
          <label class="block text-xs font-semibold text-content-secondary mb-1">
            Kata Sandi
          </label>
          <div class="relative">
            <Lock class="w-4 h-4 text-content-muted absolute left-3 top-3" />
            <input
              v-model="loginPassword"
              type="password"
              placeholder="Masukkan kata sandi"
              required
              class="w-full pl-9 pr-3 py-2 text-xs border border-line rounded-lg focus:border-primary-600 focus:outline-none bg-page"
            />
          </div>
        </div>

        <CaptchaWidget @verified="(token) => (loginCaptchaToken = token)" />

        <button
          type="submit"
          :disabled="isSubmitting"
          class="w-full py-2.5 bg-primary-700 hover:bg-primary-800 text-white font-bold text-xs rounded-xl transition shadow-sm disabled:opacity-50"
        >
          {{ isSubmitting ? 'Memproses...' : 'Masuk Sekarang' }}
        </button>

        <p class="text-[11px] text-content-secondary text-center">
          Belum punya akun?
          <button
            type="button"
            @click="currentTab = 'register'"
            class="text-primary-700 font-bold underline"
          >
            Daftar di sini
          </button>
        </p>
      </form>

      <!-- Form: Daftar Akun Tunggal -->
      <form v-else @submit.prevent="handleRegister" class="p-6 space-y-3.5">
        <div>
          <label class="block text-xs font-semibold text-content-secondary mb-1">
            Nama Lengkap
          </label>
          <div class="relative">
            <User class="w-4 h-4 text-content-muted absolute left-3 top-3" />
            <input
              v-model="registerName"
              type="text"
              placeholder="Nama lengkap sesuai identitas"
              required
              class="w-full pl-9 pr-3 py-2 text-xs border border-line rounded-lg focus:border-primary-600 focus:outline-none bg-page"
            />
          </div>
        </div>

        <div>
          <label class="block text-xs font-semibold text-content-secondary mb-1">
            Nomor HP (+62)
          </label>
          <div class="relative">
            <Phone class="w-4 h-4 text-content-muted absolute left-3 top-3" />
            <input
              v-model="registerPhone"
              type="tel"
              placeholder="+628123456789"
              required
              class="w-full pl-9 pr-3 py-2 text-xs border border-line rounded-lg focus:border-primary-600 focus:outline-none bg-page tabular-nums"
            />
          </div>
        </div>

        <div>
          <label class="block text-xs font-semibold text-content-secondary mb-1">
            Alamat Email
          </label>
          <div class="relative">
            <Mail class="w-4 h-4 text-content-muted absolute left-3 top-3" />
            <input
              v-model="registerEmail"
              type="email"
              placeholder="nama@email.com"
              required
              class="w-full pl-9 pr-3 py-2 text-xs border border-line rounded-lg focus:border-primary-600 focus:outline-none bg-page"
            />
          </div>
        </div>

        <div>
          <label class="block text-xs font-semibold text-content-secondary mb-1">
            Kata Sandi (Min. 6 Karakter)
          </label>
          <div class="relative">
            <Lock class="w-4 h-4 text-content-muted absolute left-3 top-3" />
            <input
              v-model="registerPassword"
              type="password"
              placeholder="Buat kata sandi aman"
              required
              minlength="6"
              class="w-full pl-9 pr-3 py-2 text-xs border border-line rounded-lg focus:border-primary-600 focus:outline-none bg-page"
            />
          </div>
        </div>

        <CaptchaWidget @verified="(token) => (registerCaptchaToken = token)" />

        <button
          type="submit"
          :disabled="isSubmitting"
          class="w-full py-2.5 bg-primary-700 hover:bg-primary-800 text-white font-bold text-xs rounded-xl transition shadow-sm disabled:opacity-50"
        >
          {{ isSubmitting ? 'Mendaftarkan Akun...' : 'Daftar Sekarang' }}
        </button>

        <p class="text-[11px] text-content-secondary text-center">
          Sudah punya akun?
          <button
            type="button"
            @click="currentTab = 'login'"
            class="text-primary-700 font-bold underline"
          >
            Masuk di sini
          </button>
        </p>
      </form>

      <!-- Footer back link -->
      <div class="p-3 bg-slate-50 border-t border-line text-center">
        <RouterLink to="/" class="text-xs font-semibold text-content-secondary hover:text-content-primary">
          &larr; Lanjutkan sebagai Tamu (Mode Jamaah)
        </RouterLink>
      </div>
    </div>
  </div>
</template>
