<script setup lang="ts">
import AppIcon from '@/components/ui/AppIcon.vue'
import type { IconName } from '@/components/ui/icons'

const model = defineModel<string>({ default: '' })

withDefaults(
  defineProps<{
    id: string
    label: string
    icon: IconName
    type?: string
    placeholder?: string
    autocomplete?: string
    hint?: string
    error?: string
  }>(),
  {
    type: 'text',
    placeholder: '',
    autocomplete: undefined,
    hint: undefined,
    error: undefined,
  },
)
</script>

<template>
  <div>
    <div class="flex items-center justify-between">
      <label :for="id" class="field-label mb-1.5 font-semibold text-text">
        {{ label }}
      </label>
      <span v-if="hint" class="text-[11px] font-medium text-secondary">{{ hint }}</span>
    </div>

    <div class="input-icon bg-surface/75 focus-within:border-primary-dark focus-within:bg-surface">
      <AppIcon :name="icon" :size="17" class="text-primary-dark/80" />
      <input
        :id="id"
        v-model="model"
        :type="type"
        :autocomplete="autocomplete"
        :placeholder="placeholder"
        class="w-full bg-transparent py-2.5 text-sm text-text outline-none placeholder:text-text-muted"
      />
      <slot name="trailing" />
    </div>

    <p v-if="error" class="mt-1 text-xs text-danger">{{ error }}</p>
  </div>
</template>