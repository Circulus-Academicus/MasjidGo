<script setup lang="ts">
import { computed, reactive, ref } from 'vue'
import { RouterLink, useRoute, useRouter } from 'vue-router'

import AuthLayout from '@/components/layout/AuthLayout.vue'
import BaseInput from '@/components/layout/BaseInput.vue'
import PasswordInput from '@/components/layout/PasswordInput.vue'
import RecaptchaField from '@/components/layout/RecaptchaField.vue'
import AppIcon from '@/components/ui/AppIcon.vue'
import { useToast } from '@/composables/useToast'
import { useAuthStore } from '@/stores/auth'
import {
  MIN_PASSWORD_LENGTH,
  getSafeRedirect,
  isValidEmail,
  isValidNewPassword,
  isValidPhone,
} from '@/utils/validators'

const route = useRoute()
const router = useRouter()
const auth = useAuthStore()
const { show } = useToast()

const form = reactive({
  name: '',
  phone: '',
  email: '',
  password: '',
  confirmPassword: '',
  agreeToTerms: false,
})

const captchaToken = ref('')
const captchaRef = ref<InstanceType<typeof RecaptchaField> | null>(null)
const isSubmitting = ref(false)
const errorMessage = ref('')

const isNameValid = computed(() => form.name.trim().length >= 3)
const isPhoneValid = computed(() => isValidPhone(form.phone))
const isEmailValid = computed(() => isValidEmail(form.email))
const isPasswordValid = computed(() => isValidNewPassword(form.password))
const passwordsMatch = computed(
  () => form.confirmPassword.length > 0 && form.password === form.confirmPassword,
)
const canSubmit = computed(
  () =>
    isNameValid.value &&
    isPhoneValid.value &&
    isEmailValid.value &&
    isPasswordValid.value &&
    passwordsMatch.value &&
    form.agreeToTerms &&
    captchaToken.value.length > 0 &&
    !isSubmitting.value,
)

const redirectTo = computed(() => getSafeRedirect(route.query.redirect))
const carryRedirect = computed(() => (route.query.redirect ? { redirect: redirectTo.value } : {}))

async function submitRegister() {
  if (!canSubmit.value) {
    show(
      `Lengkapi data, samakan kata sandi (min. ${MIN_PASSWORD_LENGTH} karakter), dan selesaikan captcha ya.`,
      'warning',
    )
    return
  }

  isSubmitting.value = true
  errorMessage.value = ''

  const result = await auth.register({
    name: form.name.trim(),
    phone: form.phone.trim(),
    email: form.email.trim(),
    password: form.password,
    captchaToken: captchaToken.value,
  })

  isSubmitting.value = false

  if (!result.ok) {
    errorMessage.value = result.message
    captchaRef.value?.reset()
    return
  }

  show('Akun dibuat. Periksa email untuk verifikasi.', 'success')

  const query: Record<string, string> = { email: result.data.email || form.email.trim() }
  if (result.data.dev_token) query.token = result.data.dev_token
  if (route.query.redirect) query.redirect = redirectTo.value

  router.push({ path: '/verifikasi-email', query })
}
</script>

<template>
  <AuthLayout
    title="Buat akun baru"
    subtitle="Simpan tiket dan ikuti kegiatan masjid dengan lebih mudah."
  >
    <form class="mt-6 space-y-3.5" novalidate @submit.prevent="submitRegister">
      <BaseInput
        id="register-name"
        v-model="form.name"
        label="Nama lengkap"
        icon="user"
        autocomplete="name"
        placeholder="Nama sesuai identitas"
        :error="form.name && !isNameValid ? 'Nama lengkap minimal 3 karakter.' : undefined"
      />

      <BaseInput
        id="register-phone"
        v-model="form.phone"
        type="tel"
        label="Nomor telepon / WhatsApp"
        icon="phone"
        autocomplete="tel"
        placeholder="+62 812-3456-7890"
        :error="form.phone && !isPhoneValid ? 'Nomor telepon belum valid.' : undefined"
      />

      <BaseInput
        id="register-email"
        v-model="form.email"
        type="email"
        label="Email"
        icon="mail"
        autocomplete="email"
        placeholder="nama@email.com"
        :error="form.email && !isEmailValid ? 'Format email belum valid.' : undefined"
      />

      <PasswordInput
        id="register-password"
        v-model="form.password"
        label="Kata sandi"
        :hint="`Min. ${MIN_PASSWORD_LENGTH} karakter`"
        autocomplete="new-password"
        :placeholder="`Minimal ${MIN_PASSWORD_LENGTH} karakter`"
        :error="
          form.password && !isPasswordValid
            ? `Kata sandi minimal ${MIN_PASSWORD_LENGTH} karakter.`
            : undefined
        "
      />

      <PasswordInput
        id="register-confirm"
        v-model="form.confirmPassword"
        label="Ulangi kata sandi"
        autocomplete="new-password"
        placeholder="Masukkan ulang kata sandi"
        :error="form.confirmPassword && !passwordsMatch ? 'Kata sandi belum sama.' : undefined"
      />

      <RecaptchaField ref="captchaRef" v-model="captchaToken" />

      <label
        class="flex cursor-pointer items-start gap-2.5 pt-0.5 text-xs leading-relaxed font-medium text-text-secondary"
      >
        <input
          v-model="form.agreeToTerms"
          type="checkbox"
          class="mt-0.5 h-4 w-4 shrink-0 rounded border-border-strong accent-primary-dark"
        />
        <span>Saya menyetujui ketentuan penggunaan dan kebijakan privasi MasjidGo.</span>
      </label>

      <p v-if="errorMessage" class="callout callout-warning text-xs" role="alert">
        {{ errorMessage }}
      </p>

      <button
        type="submit"
        class="btn btn-primary btn-lg mt-2 w-full bg-primary-dark text-sm font-bold tracking-tight text-white shadow-sm transition hover:bg-primary-hover disabled:opacity-50"
        :disabled="!canSubmit"
      >
        {{ isSubmitting ? 'Memproses…' : 'Buat akun' }}
        <AppIcon v-if="!isSubmitting" name="arrowRight" :size="17" />
      </button>
    </form>

    <div class="mt-6 border-t border-border/80 pt-5 text-center text-xs text-text-secondary">
      <p>
        Sudah punya akun?
        <RouterLink
          :to="{ path: '/masuk', query: carryRedirect }"
          class="ml-1 font-semibold text-primary-dark underline-offset-4 transition hover:text-primary-hover hover:underline"
        >
          Masuk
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