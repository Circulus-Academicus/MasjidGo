<script setup lang="ts">
import { computed, reactive, ref } from 'vue'

import PasswordInput from '@/components/layout/PasswordInput.vue'
import ModalHeader from '@/components/ui/ModalHeader.vue'
import { useToast } from '@/composables/useToast'
import { useAuthStore } from '@/stores/auth'
import { MIN_PASSWORD_LENGTH, isValidNewPassword } from '@/utils/validators'

const emit = defineEmits<{
  close: []
}>()

const auth = useAuthStore()
const { show } = useToast()

const form = reactive({ current: '', next: '', confirm: '' })
const isSubmitting = ref(false)
const errorMessage = ref('')

const isNextValid = computed(() => isValidNewPassword(form.next))
const isDifferent = computed(() => form.next !== form.current)
const passwordsMatch = computed(() => form.confirm.length > 0 && form.next === form.confirm)
const canSubmit = computed(
  () =>
    form.current.length > 0 &&
    isNextValid.value &&
    isDifferent.value &&
    passwordsMatch.value &&
    !isSubmitting.value,
)

async function submit() {
  if (!canSubmit.value) return

  isSubmitting.value = true
  errorMessage.value = ''

  const result = await auth.changePassword(form.current, form.next)

  isSubmitting.value = false

  if (!result.ok) {
    errorMessage.value = result.message
    return
  }

  show('Kata sandi berhasil diganti.', 'success')
  emit('close')
}
</script>

<template>
  <form class="space-y-4 p-5 sm:p-6" novalidate @submit.prevent="submit">
    <ModalHeader title="Ganti kata sandi" @close="emit('close')" />

    <PasswordInput
      id="pw-current"
      v-model="form.current"
      label="Kata sandi saat ini"
      autocomplete="current-password"
      placeholder="Masukkan kata sandi saat ini"
    />

    <PasswordInput
      id="pw-new"
      v-model="form.next"
      label="Kata sandi baru"
      :hint="`Min. ${MIN_PASSWORD_LENGTH} karakter`"
      autocomplete="new-password"
      :placeholder="`Minimal ${MIN_PASSWORD_LENGTH} karakter`"
      :error="
        form.next && !isNextValid
          ? `Kata sandi minimal ${MIN_PASSWORD_LENGTH} karakter.`
          : form.next && form.current && !isDifferent
            ? 'Kata sandi baru harus berbeda dari yang saat ini.'
            : undefined
      "
    />

    <PasswordInput
      id="pw-confirm"
      v-model="form.confirm"
      label="Ulangi kata sandi baru"
      autocomplete="new-password"
      placeholder="Masukkan ulang kata sandi baru"
      :error="form.confirm && !passwordsMatch ? 'Kata sandi belum sama.' : undefined"
    />

    <p v-if="errorMessage" class="callout callout-warning text-xs" role="alert">
      {{ errorMessage }}
    </p>

    <div class="flex justify-end gap-2 pt-2">
      <button type="button" class="btn btn-ghost btn-md" @click="emit('close')">Batal</button>
      <button
        type="submit"
        class="btn btn-primary btn-md bg-primary-dark hover:bg-primary-hover"
        :disabled="!canSubmit"
      >
        {{ isSubmitting ? 'Menyimpan…' : 'Simpan kata sandi' }}
      </button>
    </div>
  </form>
</template>
