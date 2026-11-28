<script setup lang="ts">
import { ref, onMounted } from 'vue'
import { useRoute, useRouter, RouterLink } from 'vue-router'
import { CheckCircle2, AlertCircle, RefreshCw } from 'lucide-vue-next'
import { authService } from '@/services/authService'
import { useAuthStore } from '@/stores/auth'
import { ApiClientError } from '@/services/api'

const route = useRoute()
const router = useRouter()
const authStore = useAuthStore()

const isLoading = ref(true)
const isSuccess = ref(false)
const errorMessage = ref('')

onMounted(async () => {
  const token = (route.query.token as string) || ''
  if (!token) {
    isLoading.value = false
    errorMessage.value = 'Tautan aktivasi tidak memiliki token yang valid.'
    return
  }

  try {
    const res = await authService.verifyEmail(token)
    authStore.setTokens(res.access_token, res.refresh_token)
    authStore.user = res.user
    await authStore.fetchMyMosques()

    isSuccess.value = true
    isLoading.value = false

    // Redirect to home after 1.5 seconds
    setTimeout(() => {
      router.push('/')
    }, 1500)
  } catch (err: unknown) {
    isLoading.value = false
    if (err instanceof ApiClientError) {
      errorMessage.value = err.message
    } else {
      errorMessage.value = 'Gagal memverifikasi token email. Tautan mungkin telah kedaluwarsa.'
    }
  }
})
</script>

<template>
  <div class="min-h-screen bg-page flex flex-col justify-center items-center p-4">
    <div class="w-full max-w-md bg-surface border border-line rounded-2xl shadow-card overflow-hidden p-6 text-center">
      <!-- Loading State -->
      <div v-if="isLoading" class="py-8 flex flex-col items-center">
        <RefreshCw class="w-10 h-10 text-primary-700 animate-spin mb-4" />
        <h3 class="text-base font-bold text-content-primary">Memverifikasi Akun Anda...</h3>
        <p class="text-xs text-content-secondary mt-1">Mohon tunggu sejenak selagi kami memvalidasi tautan.</p>
      </div>

      <!-- Success State -->
      <div v-else-if="isSuccess" class="py-6 flex flex-col items-center">
        <div class="w-14 h-14 rounded-full bg-emerald-100 text-semantic-success flex items-center justify-center mb-4">
          <CheckCircle2 class="w-8 h-8" />
        </div>
        <h3 class="text-base font-bold text-content-primary">Email Berhasil Diverifikasi!</h3>
        <p class="text-xs text-content-secondary mt-1">
          Selamat datang di MasjidGo. Anda sedang dialihkan ke beranda...
        </p>
      </div>

      <!-- Error State -->
      <div v-else class="py-6 flex flex-col items-center">
        <div class="w-14 h-14 rounded-full bg-red-100 text-semantic-danger flex items-center justify-center mb-4">
          <AlertCircle class="w-8 h-8" />
        </div>
        <h3 class="text-base font-bold text-content-primary">Aktivasi Gagal</h3>
        <p class="text-xs text-semantic-danger mt-1 max-w-xs">{{ errorMessage }}</p>

        <div class="mt-6 flex flex-col w-full gap-2">
          <RouterLink
            to="/auth"
            class="w-full py-2.5 bg-primary-700 text-white font-bold text-xs rounded-xl hover:bg-primary-800 transition"
          >
            Menuju Halaman Masuk
          </RouterLink>
          <RouterLink
            to="/verify-email/pending"
            class="w-full py-2 text-xs font-semibold text-content-secondary hover:text-content-primary transition"
          >
            Kirim Ulang Tautan Aktivasi &rarr;
          </RouterLink>
        </div>
      </div>
    </div>
  </div>
</template>
