<script setup lang="ts">
import { ref } from 'vue'

import BaseInput from '@/components/layout/BaseInput.vue'
import AppIcon from '@/components/ui/AppIcon.vue'

const model = defineModel<string>({ default: '' })

defineProps<{
  id: string
  label: string
  autocomplete?: string
  placeholder?: string
  hint?: string
  error?: string
}>()

const isVisible = ref(false)
</script>

<template>
  <BaseInput
    :id="id"
    v-model="model"
    :type="isVisible ? 'text' : 'password'"
    :label="label"
    icon="lock"
    :autocomplete="autocomplete"
    :placeholder="placeholder"
    :hint="hint"
    :error="error"
  >
    <template #trailing>
      <button
        type="button"
        class="rounded-md p-1 text-text-muted transition hover:bg-primary-soft/70 hover:text-primary-dark"
        :aria-label="isVisible ? 'Sembunyikan kata sandi' : 'Tampilkan kata sandi'"
        @click="isVisible = !isVisible"
      >
        <AppIcon :name="isVisible ? 'eyeOff' : 'eye'" :size="17" />
      </button>
    </template>
  </BaseInput>
</template>
