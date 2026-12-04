<script setup lang="ts">
import AppIcon from '@/components/ui/AppIcon.vue'
import type { IconName } from '@/components/ui/icons'

type FilterOption = {
  label: string
  value: string
  icon?: IconName
}

defineProps<{
  modelValue: string
  /** Pilihan filter; bila kosong memakai filter jadwal kajian bawaan. */
  options?: FilterOption[]
  ariaLabel?: string
}>()

const emit = defineEmits<{
  'update:modelValue': [value: string]
}>()

const defaultFilters: FilterOption[] = [
  { label: 'Semua', value: 'semua' },
  { label: 'Hari Ini', value: 'hari-ini' },
  { label: 'Minggu Ini', value: 'minggu-ini' },
  { label: 'Terdekat', value: 'terdekat' },
  { label: 'Online', value: 'online', icon: 'grid' },
]
</script>

<template>
  <div
    class="flex items-center gap-2 overflow-x-auto pb-1 [scrollbar-width:none] [&::-webkit-scrollbar]:hidden"
    role="group"
    :aria-label="ariaLabel ?? 'Filter kajian'"
  >
    <button
      v-for="filter in options ?? defaultFilters"
      :key="filter.value"
      type="button"
      class="chip shrink-0 whitespace-nowrap"
      :class="modelValue === filter.value && 'chip-active'"
      :aria-pressed="modelValue === filter.value"
      @click="emit('update:modelValue', filter.value)"
    >
      <AppIcon v-if="filter.icon" :name="filter.icon" :size="14" />
      {{ filter.label }}
    </button>
  </div>
</template>