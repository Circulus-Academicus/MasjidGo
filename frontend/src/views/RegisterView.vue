<script setup lang="ts">
import { computed, reactive, ref } from 'vue'
import { RouterLink, useRoute, useRouter } from 'vue-router'

import AuthLayout from '@/components/layout/AuthLayout.vue'
import BaseInput from '@/components/layout/BaseInput.vue'
import PasswordInput from '@/components/layout/PasswordInput.vue'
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
  email: '',
  phone: '',
  password: '',
  confirmPassword: '',
  agreeToTerms: false,
})

const isSubmitting = ref(false)
const errorMessage = ref('')

const isNameValid = computed(() => form.name.trim().length >= 3)
const isEmailValid = computed(() => isValidEmail(form.email))
const isPhoneValid = computed(() => isValidPhone(form.phone))
const isPasswordValid = computed(() => isValidNewPassword(form.password))
const passwordsMatch = computed(
  () => form.confirmPassword.length > 0 && form.password === form.confirmPassword,
)
const canSubmit = computed(
  () =>
    isNameValid.value &&
    isEmailValid.value &&
    isPhoneValid.value &&
    isPasswordValid.value &&
    passwordsMatch.value &&
    form.agreeToTerms &&
    !isSubmitting.value,
)

const redirectTo = computed(() => getSafeRedirect(route.query.redirect))
const carryRedirect = computed(() => (route.query.redirect ? { redirect: redirectTo.value } : {}))

async function submitRegister() {
  if (!canSubmit.value) {
    show(
      `Lengkapi data, samakan kata sandi (min. ${MIN_PASSWORD_LENGTH} karakter), dan centang persetujuan ya.`,
      'warning',
    )
    return
  }

  isSubmitting.value = true
  errorMessage.value = ''

  const result = await auth.register({
    name: form.name.trim(),
    email: form.email.trim(),
    phone: form.phone.trim(),
    password: form.password,
  })

  isSubmitting.value = false

  if (!result.ok) {
    errorMessage.value = result.message
    return
  }

  show('Akun berhasil dibuat. Selamat bergabung.', 'success')
  router.push(redirectTo.value)
}
</script>

<template>
  <AuthLayout
    title="Buat akun baru"
    subtitle="Simpan tiket dan ikuti kegiatan masjid dengan lebih mudah."
  >
    <form class="mt-5 space-y-3.5" novalidate @submit.prevent="submitRegister">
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
        id="register-email"
        v-model="form.email"
        type="email"
        label="Email"
        icon="mail"
        autocomplete="email"
        placeholder="nama@email.com"
        :error="form.email && !isEmailValid ? 'Format email belum valid.' : undefined"
      />

      <BaseInput
        id="register-phone"
        v-model="form.phone"
        type="tel"
        label="Nomor HP / WhatsApp"
        icon="phone"
        autocomplete="tel"
        placeholder="08123456789"
        :error="form.phone && !isPhoneValid ? 'Format nomor HP belum valid.' : undefined"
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

      <label
        class="flex cursor-pointer items-start gap-2.5 pt-0.5 text-xs leading-relaxed text-text-secondary"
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
        class="btn btn-primary btn-lg mt-1 w-full bg-primary-dark font-bold text-white shadow-xs transition hover:bg-primary-hover disabled:opacity-50"
        :disabled="!canSubmit"
      >
        {{ isSubmitting ? 'Memproses…' : 'Buat akun' }}
        <AppIcon v-if="!isSubmitting" name="arrowRight" :size="17" />
      </button>
    </form>

    <div class="mt-5 border-t border-border/80 pt-4 text-center text-sm text-text-secondary">
      Sudah punya akun?
      <RouterLink
        :to="{ path: '/masuk', query: carryRedirect }"
        class="ml-1 font-bold text-primary-dark underline-offset-4 transition hover:text-primary-hover hover:underline"
      >
        Masuk
      </RouterLink>
    </div>
  </AuthLayout>
</template>
