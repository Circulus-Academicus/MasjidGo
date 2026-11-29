<script setup lang="ts">
import { computed, reactive, ref } from 'vue'
import { RouterLink, useRoute, useRouter } from 'vue-router'

import AuthLayout from '@/components/layout/AuthLayout.vue'
import PasswordInput from '@/components/layout/PasswordInput.vue'
import AppIcon from '@/components/ui/AppIcon.vue'
import { useToast } from '@/composables/useToast'
import { useAuthStore } from '@/stores/auth'
import { MIN_PASSWORD_LENGTH, isValidNewPassword } from '@/utils/validators'

const route = useRoute()
const router = useRouter()
const auth = useAuthStore()
const { show } = useToast()

const form = reactive({ password: '', confirmPassword: '' })
const isSubmitting = ref(false)
const errorMessage = ref('')

// Token berasal dari tautan email (?token=...).
const token = computed(() => (typeof route.query.token === 'string' ? route.query.token : ''))

const isPasswordValid = computed(() => isValidNewPassword(form.password))
const passwordsMatch = computed(
  () => form.confirmPassword.length > 0 && form.password === form.confirmPassword,
)
const canSubmit = computed(
  () => isPasswordValid.value && passwordsMatch.value && !isSubmitting.value,
)

async function submitReset() {
  if (!canSubmit.value) return

  isSubmitting.value = true
  errorMessage.value = ''

  const result = await auth.resetPassword(token.value, form.password)

  isSubmitting.value = false

  if (!result.ok) {
    errorMessage.value = result.message
    return
  }

  show('Kata sandi berhasil diatur ulang. Silakan masuk.', 'success')
  router.push('/masuk')
}
</script>

<template>
  <AuthLayout
    badge="Bantuan akun"
    title="Atur ulang kata sandi"
    subtitle="Buat kata sandi baru untuk akunmu."
  >
    <div v-if="!token" class="mt-6 space-y-4">
      <p class="callout callout-warning text-sm" role="alert">
        <AppIcon name="info" :size="18" class="mt-0.5 shrink-0" />
        <span>Tautan reset tidak valid atau sudah kedaluwarsa. Minta tautan baru untuk melanjutkan.</span>
      </p>

      <RouterLink to="/lupa-password" class="btn btn-primary btn-md w-full">
        Minta tautan baru
      </RouterLink>
    </div>

    <form v-else class="mt-6 space-y-4" novalidate @submit.prevent="submitReset">
      <PasswordInput
        id="reset-password"
        v-model="form.password"
        label="Kata sandi baru"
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
        id="reset-confirm"
        v-model="form.confirmPassword"
        label="Ulangi kata sandi baru"
        autocomplete="new-password"
        placeholder="Masukkan ulang kata sandi"
        :error="form.confirmPassword && !passwordsMatch ? 'Kata sandi belum sama.' : undefined"
      />

      <p v-if="errorMessage" class="callout callout-warning text-xs" role="alert">
        {{ errorMessage }}
      </p>

      <button
        type="submit"
        class="btn btn-primary btn-lg w-full bg-primary-dark font-bold text-white shadow-sm transition hover:bg-primary-hover disabled:opacity-50"
        :disabled="!canSubmit"
      >
        {{ isSubmitting ? 'Menyimpan…' : 'Simpan kata sandi baru' }}
      </button>
    </form>
  </AuthLayout>
</template>
