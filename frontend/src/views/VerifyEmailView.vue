<script setup lang="ts">
import { computed, onMounted, ref } from 'vue'
import { RouterLink, useRoute, useRouter } from 'vue-router'

import AuthLayout from '@/components/layout/AuthLayout.vue'
import BaseInput from '@/components/layout/BaseInput.vue'
import RecaptchaField from '@/components/layout/RecaptchaField.vue'
import AppIcon from '@/components/ui/AppIcon.vue'
import { useToast } from '@/composables/useToast'
import { useAuthStore } from '@/stores/auth'
import { getSafeRedirect, isValidEmail } from '@/utils/validators'

type State = 'idle' | 'verifying' | 'success' | 'error'

const route = useRoute()
const router = useRouter()
const auth = useAuthStore()
const { show } = useToast()

const token = computed(() => (typeof route.query.token === 'string' ? route.query.token : ''))
const redirectTo = computed(() =>
  getSafeRedirect(typeof route.query.redirect === 'string' ? route.query.redirect : undefined),
)

const email = ref(typeof route.query.email === 'string' ? route.query.email : '')
const captchaToken = ref('')
const captchaRef = ref<InstanceType<typeof RecaptchaField> | null>(null)
const state = ref<State>('idle')
const message = ref('')
const isResending = ref(false)

const isEmailValid = computed(() => isValidEmail(email.value))

async function verify(value: string) {
  if (!value) return

  state.value = 'verifying'
  message.value = ''

  const result = await auth.verifyEmail(value)

  if (result.ok) {
    state.value = 'success'
    message.value = result.data
    show('Email berhasil diverifikasi. Silakan masuk.', 'success')
    return
  }

  state.value = 'error'
  message.value = result.message
}

async function resend() {
  if (!isEmailValid.value) {
    show('Masukkan email yang valid dulu ya.', 'warning')
    return
  }

  if (!captchaToken.value) {
    show('Selesaikan captcha dulu ya.', 'warning')
    return
  }

  isResending.value = true
  message.value = ''

  const result = await auth.resendVerification(email.value.trim(), captchaToken.value)

  isResending.value = false

  if (!result.ok) {
    message.value = result.message
    captchaRef.value?.reset()
    return
  }

  message.value = result.data
  show('Email aktivasi telah dikirim ulang.', 'success')
  captchaRef.value?.reset()
}

onMounted(() => {
  void verify(token.value)
})
</script>

<template>
  <AuthLayout
    badge="Verifikasi akun"
    title="Verifikasi email"
    subtitle="Aktifkan akunmu dengan tautan yang kami kirim ke email."
  >
    <div v-if="state === 'verifying'" class="mt-6 space-y-4 text-center" aria-live="polite">
      <span
        class="mx-auto flex h-12 w-12 items-center justify-center rounded-full bg-primary-soft text-primary"
      >
        <AppIcon name="mail" :size="26" />
      </span>
      <p class="text-sm text-text-secondary">Memverifikasi emailmu…</p>
    </div>

    <div v-else-if="state === 'success'" class="mt-6 space-y-4 text-center" aria-live="polite">
      <span
        class="mx-auto flex h-14 w-14 items-center justify-center rounded-full bg-primary-soft text-primary"
      >
        <AppIcon name="checkCircle" :size="30" />
      </span>
      <h2 class="text-xl font-bold text-text">Email terverifikasi</h2>
      <p class="text-sm leading-relaxed text-text-secondary">
        {{ message || 'Akunmu sudah aktif. Silakan masuk untuk mulai menggunakan MasjidGo.' }}
      </p>

      <button
        type="button"
        class="btn btn-primary btn-lg w-full"
        @click="router.push({ path: '/masuk', query: { redirect: redirectTo } })"
      >
        Masuk sekarang
        <AppIcon name="arrowRight" :size="17" />
      </button>
    </div>

    <div v-else class="mt-6 space-y-4">
      <p v-if="state === 'error'" class="callout callout-warning text-xs" role="alert">
        {{ message }}
      </p>

      <p class="text-sm leading-relaxed text-text-secondary">
        Bila email verifikasi belum datang atau tautannya kedaluwarsa, masukkan email akunmu untuk
        mengirim ulang tautan aktivasi.
      </p>

      <BaseInput
        id="verify-email"
        v-model="email"
        type="email"
        label="Email akun"
        icon="mail"
        autocomplete="email"
        placeholder="nama@email.com"
        :error="email && !isEmailValid ? 'Format email belum valid.' : undefined"
      />

      <RecaptchaField ref="captchaRef" v-model="captchaToken" />

      <p v-if="message && state !== 'error'" class="callout callout-primary text-xs">
        {{ message }}
      </p>

      <button
        type="button"
        class="btn btn-primary btn-lg w-full"
        :disabled="isResending || !isEmailValid || !captchaToken"
        @click="resend"
      >
        {{ isResending ? 'Mengirim…' : 'Kirim ulang email verifikasi' }}
      </button>

      <p class="text-center text-sm text-text-secondary">
        Sudah verifikasi?
        <RouterLink to="/masuk" class="font-bold text-primary-dark hover:underline">
          Masuk
        </RouterLink>
      </p>
    </div>
  </AuthLayout>
</template>
