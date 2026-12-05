<script setup lang="ts">
import { computed, reactive, ref } from 'vue'
import { RouterLink, useRoute, useRouter } from 'vue-router'

import AuthLayout from '@/components/layout/AuthLayout.vue'
import BaseInput from '@/components/layout/BaseInput.vue'
import PasswordInput from '@/components/layout/PasswordInput.vue'
import RecaptchaField from '@/components/layout/RecaptchaField.vue'
import AppIcon from '@/components/ui/AppIcon.vue'
import { useToast } from '@/composables/useToast'
import { portalAccessOf } from '@/portal/access'
import { useAuthStore } from '@/stores/auth'
import { getSafeRedirect, isValidEmail } from '@/utils/validators'

const route = useRoute()
const router = useRouter()
const auth = useAuthStore()
const { show } = useToast()

const form = reactive({
  email: '',
  password: '',
  rememberMe: true,
})

const captchaToken = ref('')
const captchaRef = ref<InstanceType<typeof RecaptchaField> | null>(null)
const isSubmitting = ref(false)
const errorMessage = ref('')
const needsVerification = ref(false)

const isEmailValid = computed(() => isValidEmail(form.email))
const canSubmit = computed(
  () =>
    isEmailValid.value &&
    form.password.length > 0 &&
    captchaToken.value.length > 0 &&
    !isSubmitting.value,
)

// Tujuan setelah masuk (mis. halaman yang tadi butuh login).
const redirectTo = computed(() => getSafeRedirect(route.query.redirect))
const carryRedirect = computed(() => (route.query.redirect ? { redirect: redirectTo.value } : {}))

const verifyLink = computed(() => ({
  path: '/verifikasi-email',
  query: form.email.trim() ? { email: form.email.trim() } : {},
}))

async function submitLogin() {
  if (!canSubmit.value) {
    show('Isi email, kata sandi, dan selesaikan captcha ya.', 'warning')
    return
  }

  isSubmitting.value = true
  errorMessage.value = ''
  needsVerification.value = false

  const result = await auth.login(
    form.email.trim(),
    form.password,
    form.rememberMe,
    captchaToken.value,
  )

  isSubmitting.value = false

  if (!result.ok) {
    errorMessage.value = result.message
    needsVerification.value = /verifik|verified|aktivasi/i.test(result.message)
    captchaRef.value?.reset()
    return
  }

  const access = portalAccessOf(result.data)
  const explicitRedirect = getSafeRedirect(route.query.redirect, '')
  const target =
    explicitRedirect ||
    (access.admin ? '/admin/dashboard' : access.takmir ? '/takmir/ringkasan' : '/')

  show('Masuk berhasil. Selamat datang kembali!', 'success')
  await router.push(target)
}
</script>

<template>
  <AuthLayout
    title="Masuk ke akunmu"
    subtitle="Lanjutkan pantau jadwal kajian, e-tiket, dan donasimu."
  >
    <form class="mt-6 space-y-4" novalidate @submit.prevent="submitLogin">
      <BaseInput
        id="login-email"
        v-model="form.email"
        type="email"
        label="Email"
        icon="mail"
        autocomplete="email"
        placeholder="nama@email.com"
        :error="form.email && !isEmailValid ? 'Format email belum valid.' : undefined"
      />

      <PasswordInput
        id="login-password"
        v-model="form.password"
        label="Kata sandi"
        autocomplete="current-password"
        placeholder="Masukkan kata sandi"
      />

      <RecaptchaField ref="captchaRef" v-model="captchaToken" />

      <p v-if="errorMessage" class="callout callout-warning text-xs" role="alert">
        {{ errorMessage }}
      </p>

      <p v-if="needsVerification" class="text-xs leading-relaxed text-text-secondary">
        Belum menerima email verifikasi?
        <RouterLink :to="verifyLink" class="font-semibold text-primary-dark hover:underline">
          Verifikasi atau kirim ulang
        </RouterLink>
      </p>

      <div class="flex items-center justify-between gap-3 pt-0.5 text-xs">
        <label class="flex cursor-pointer items-center gap-2 font-medium text-text-secondary">
          <input
            v-model="form.rememberMe"
            type="checkbox"
            class="h-4 w-4 rounded border-border-strong accent-primary-dark"
          />
          Ingat saya
        </label>

        <RouterLink
          to="/lupa-password"
          class="font-semibold text-primary-dark transition hover:text-primary-hover hover:underline"
        >
          Lupa password?
        </RouterLink>
      </div>

      <button
        type="submit"
        class="btn btn-primary btn-lg mt-2 w-full bg-primary-dark text-sm font-bold tracking-tight text-white shadow-sm transition hover:bg-primary-hover disabled:opacity-50"
        :disabled="!canSubmit"
      >
        {{ isSubmitting ? 'Memproses…' : 'Masuk' }}
        <AppIcon v-if="!isSubmitting" name="arrowRight" :size="17" />
      </button>
    </form>

    <div class="mt-6 border-t border-border/80 pt-5 text-center text-xs text-text-secondary">
      <p>
        Belum punya akun?
        <RouterLink
          :to="{ path: '/daftar', query: carryRedirect }"
          class="ml-1 font-semibold text-primary-dark underline-offset-4 transition hover:text-primary-hover hover:underline"
        >
          Daftar sekarang
        </RouterLink>
      </p>

      <p class="mt-3">
        <RouterLink
          to="/"
          class="inline-flex items-center gap-1 font-medium text-text-muted transition hover:text-text"
        >
          ← Kembali ke beranda
        </RouterLink>
      </p>
    </div>
  </AuthLayout>
</template>