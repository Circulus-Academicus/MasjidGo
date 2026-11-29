<script setup lang="ts">
import { computed } from 'vue'

import AppIcon from '@/components/ui/AppIcon.vue'

const props = withDefaults(
  defineProps<{
    modelValue: string
    resultCount?: number
    placeholder?: string
    /** Kata benda untuk label, mis. "kajian" atau "kegiatan". */
    noun?: string
  }>(),
  {
    placeholder: 'Cari judul kajian, ustaz, atau masjid...',
    noun: 'kajian',
  },
)

const emit = defineEmits<{
  'update:modelValue': [value: string]
}>()

const inputValue = computed({
  get: () => props.modelValue,
  set: (value: string) => emit('update:modelValue', value),
})
</script>

<template>
  <div class="flex flex-col gap-2">
    <label for="cari-kajian" class="sr-only">Cari {{ noun }}</label>

    <div class="input-icon">
      <AppIcon name="search" :size="18" class="text-text-muted" />

      <input
        id="cari-kajian"
        v-model="inputValue"
        type="search"
        :placeholder="placeholder"
        class="w-full bg-transparent py-2.5 text-sm text-text outline-none placeholder:text-text-muted"
      />

      <button
        v-if="modelValue"
        type="button"
        class="rounded-full p-1 text-text-muted transition hover:bg-surface-muted hover:text-text"
        aria-label="Hapus pencarian"
        @click="emit('update:modelValue', '')"
      >
        <AppIcon name="close" :size="15" />
      </button>
    </div>

    <p v-if="resultCount !== undefined" class="text-xs text-text-muted">
      {{ resultCount }} {{ noun }} ditemukan
    </p>
  </div>
</template>
