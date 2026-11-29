<script setup lang="ts">
import { computed, ref } from 'vue'
import { RouterLink } from 'vue-router'

import AuthLayout from '@/components/layout/AuthLayout.vue'
import BaseInput from '@/components/layout/BaseInput.vue'
import AppIcon from '@/components/ui/AppIcon.vue'
import { useAuthStore } from '@/stores/auth'
import { isValidEmail } from '@/utils/validators'

const auth = useAuthStore()

const email = ref('')
const isSubmitting = ref(false)
const isSent = ref(false)
const errorMessage = ref('')

const isEmailValid = computed(() => isValidEmail(email.value))
const canSubmit = computed(() => isEmailValid.value && !isSubmitting.value)

async function submitForgot() {
  if (!canSubmit.value) return

  isSubmitting.value = true
  errorMessage.value = ''

  const result = await auth.requestPasswordReset(email.value)

  isSubmitting.value = false

  if (!result.ok) {
    errorMessage.value = result.message
    return
  }

  isSent.value = true
}
</script>

<template>
  <AuthLayout
    badge="Bantuan akun"
    title="Lupa kata sandi?"
    subtitle="Masukkan email akunmu. Kami akan mengirim tautan untuk mengatur ulang kata sandi."
  >
    <form v-if="!isSent" class="mt-6 space-y-4" novalidate @submit.prevent="submitForgot">
      <BaseInput
        id="forgot-email"
        v-model="email"
        type="email"
        label="Email"
        icon="mail"
        autocomplete="email"
        placeholder="nama@email.com"
        :error="email && !isEmailValid ? 'Format email belum valid.' : undefined"
      />

      <p v-if="errorMessage" class="callout callout-warning text-xs" role="alert">
        {{ errorMessage }}
      </p>

      <button
        type="submit"
        class="btn btn-primary btn-lg w-full bg-primary-dark font-bold text-white shadow-sm transition hover:bg-primary-hover disabled:opacity-50"
        :disabled="!canSubmit"
      >
        {{ isSubmitting ? 'Mengirim…' : 'Kirim tautan reset' }}
        <AppIcon v-if="!isSubmitting" name="arrowRight" :size="17" />
      </button>
    </form>

    <div v-else class="mt-6 space-y-4" aria-live="polite">
      <p class="callout callout-primary text-sm">
        <AppIcon name="mail" :size="18" class="mt-0.5 shrink-0" />
        <span>
          Jika <strong>{{ email }}</strong> terdaftar, tautan untuk mengatur ulang kata sandi sudah
          dikirim. Periksa kotak masuk dan folder spam.
        </span>
      </p>

      <!-- SIMULASI: hapus tombol ini saat backend sudah mengirim email sungguhan. -->
      <RouterLink to="/reset-password?token=demo-token" class="btn btn-outline btn-md w-full">
        Simulasi: buka tautan dari email
      </RouterLink>
    </div>

    <div class="mt-6 border-t border-border/80 pt-5 text-center text-sm text-text-secondary">
      Ingat kata sandimu?
      <RouterLink
        to="/masuk"
        class="ml-1 font-bold text-primary-dark underline-offset-4 transition hover:text-primary-hover hover:underline"
      >
        Masuk
      </RouterLink>
    </div>
  </AuthLayout>
</template>
