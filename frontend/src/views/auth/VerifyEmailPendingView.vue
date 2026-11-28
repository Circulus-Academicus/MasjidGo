<script setup lang="ts">
import { ref, onMounted, onUnmounted } from 'vue'
import { useRoute, RouterLink } from 'vue-router'
import { Mail, Clock, RefreshCw, AlertCircle, CheckCircle2 } from 'lucide-vue-next'
import { authService } from '@/services/authService'
import CaptchaWidget from '@/components/CaptchaWidget.vue'
import { ApiClientError } from '@/services/api'

const route = useRoute()
const email = ref((route.query.email as string) || '')
const countdown = ref(60)
const isResending = ref(false)
const resendSuccess = ref(false)
const errorMessage = ref('')
const captchaToken = ref('')
let timer: number | null = null

function startCountdown() {
  countdown.value = 60
  if (timer) clearInterval(timer)
  timer = window.setInterval(() => {
    if (countdown.value > 0) {
      countdown.value -= 1
    } else if (timer) {
      clearInterval(timer)
    }
  }, 1000)
}

onMounted(() => {
  startCountdown()
})

onUnmounted(() => {
  if (timer) clearInterval(timer)
})

async function handleResend() {
  if (countdown.value > 0 || !email.value) return

  try {
    isResending.value = true
    errorMessage.value = ''
    resendSuccess.value = false

    await authService.resendVerification(email.value.trim(), captchaToken.value || undefined)
    resendSuccess.value = true
    startCountdown()
  } catch (err: unknown) {
    if (err instanceof ApiClientError) {
      errorMessage.value = err.message
    } else {
      errorMessage.value = 'Gagal mengirim ulang email aktivasi. Silakan coba kembali.'
    }
  } finally {
    isResending.value = false
  }
}
</script>

<template>
  <div class="min-h-screen bg-page flex flex-col justify-center items-center p-4">
    <div class="w-full max-w-md bg-surface border border-line rounded-2xl shadow-card overflow-hidden p-6 text-center">
      <!-- Icon Header -->
      <div class="w-16 h-16 rounded-2xl bg-primary-50 border border-primary-200 text-primary-700 mx-auto flex items-center justify-center mb-4">
        <Mail class="w-8 h-8" />
      </div>

      <h2 class="text-lg font-bold text-content-primary">Periksa Email Anda</h2>
      <p class="text-xs text-content-secondary mt-1.5 leading-relaxed">
        Tautan aktivasi akun telah dikirim ke:
      </p>
      <p class="text-sm font-bold text-primary-700 mt-1 tabular-nums break-all">
        {{ email || 'email yang Anda daftarkan' }}
      </p>

      <!-- 24 Hours Info Card -->
      <div class="my-5 p-3.5 bg-slate-50 border border-line rounded-xl text-left flex items-start gap-3">
        <Clock class="w-5 h-5 text-secondary-600 shrink-0 mt-0.5" />
        <div class="text-xs text-content-secondary">
          <p class="font-bold text-content-primary">Tautan Berlaku 24 Jam</p>
          <p class="mt-0.5">
            Klik tautan verifikasi pada pesan email untuk mengaktifkan akun dan langsung masuk ke MasjidGo.
          </p>
        </div>
      </div>

      <!-- Resend Status Alerts -->
      <div v-if="resendSuccess" class="mb-4 p-3 bg-emerald-50 border border-emerald-200 rounded-xl text-xs text-primary-800 flex items-center gap-2">
        <CheckCircle2 class="w-4 h-4 text-semantic-success shrink-0" />
        <span>Tautan aktivasi baru berhasil dikirimkan ke kotak masuk Anda.</span>
      </div>

      <div v-if="errorMessage" class="mb-4 p-3 bg-red-50 border border-red-200 rounded-xl text-xs text-semantic-danger flex items-center gap-2">
        <AlertCircle class="w-4 h-4 shrink-0" />
        <span>{{ errorMessage }}</span>
      </div>

      <CaptchaWidget @verified="(t) => (captchaToken = t)" />

      <!-- Resend Action -->
      <div class="mt-4 pt-4 border-t border-line">
        <p class="text-xs text-content-secondary mb-2">Tidak menerima email verifikasi?</p>
        <button
          type="button"
          @click="handleResend"
          :disabled="countdown > 0 || isResending"
          class="w-full py-2.5 px-4 rounded-xl border border-line bg-surface hover:bg-slate-50 text-xs font-bold text-content-primary transition flex items-center justify-center gap-2 disabled:opacity-50"
        >
          <RefreshCw class="w-4 h-4" :class="{ 'animate-spin': isResending }" />
          <span v-if="countdown > 0" class="tabular-nums">
            Kirim Ulang Tautan ({{ countdown }} detik)
          </span>
          <span v-else>
            {{ isResending ? 'Mengirim...' : 'Kirim Ulang Tautan Sekarang' }}
          </span>
        </button>
      </div>

      <div class="mt-5">
        <RouterLink to="/auth" class="text-xs font-semibold text-content-secondary hover:text-content-primary underline">
          &larr; Kembali ke Halaman Masuk
        </RouterLink>
      </div>
    </div>
  </div>
</template>
