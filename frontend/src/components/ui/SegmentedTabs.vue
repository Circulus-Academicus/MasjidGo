<script setup lang="ts">
import AppIcon from '@/components/ui/AppIcon.vue'
import type { IconName } from '@/components/ui/icons'

type TabOption = {
  value: string
  label: string
  icon?: IconName
  count?: number
}

const props = withDefaults(
  defineProps<{
    modelValue: string
    options: TabOption[]
    ariaLabel?: string
    /** `onDark` untuk dipasang di atas latar primary-dark (banner halaman). */
    tone?: 'default' | 'onDark'
  }>(),
  {
    tone: 'default',
  },
)

const emit = defineEmits<{
  'update:modelValue': [value: string]
}>()

function tabClass(active: boolean) {
  if (props.tone === 'onDark') {
    return active
      ? 'bg-white text-primary-dark shadow-sm'
      : 'text-white/85 hover:bg-white/10 hover:text-white'
  }

  return active ? 'bg-surface text-primary shadow-sm' : 'text-text-secondary hover:text-text'
}

function countClass(active: boolean) {
  if (props.tone === 'onDark') {
    return active ? 'bg-primary-soft text-primary-dark' : 'bg-white/15 text-white'
  }

  return active ? 'bg-primary-soft text-primary' : 'bg-surface text-text-muted'
}
</script>

<template>
  <div
    class="grid gap-1 rounded-xl p-1"
    :class="tone === 'onDark' ? 'bg-white/10' : 'bg-surface-muted'"
    :style="{ gridTemplateColumns: `repeat(${options.length}, minmax(0, 1fr))` }"
    role="tablist"
    :aria-label="ariaLabel"
  >
    <button
      v-for="option in options"
      :key="option.value"
      type="button"
      role="tab"
      :aria-selected="modelValue === option.value"
      class="flex items-center justify-center gap-2 rounded-lg px-3 py-2.5 text-sm font-semibold transition"
      :class="tabClass(modelValue === option.value)"
      @click="emit('update:modelValue', option.value)"
    >
      <AppIcon v-if="option.icon" :name="option.icon" :size="16" class="hidden sm:block" />
      {{ option.label }}

      <span
        v-if="option.count !== undefined"
        class="rounded-full px-1.5 py-0.5 text-[10px] font-bold"
        :class="countClass(modelValue === option.value)"
      >
        {{ option.count }}
      </span>
    </button>
  </div>
</template>
