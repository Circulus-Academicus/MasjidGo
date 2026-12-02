<script setup lang="ts">
import { nextTick, onBeforeUnmount, onMounted, ref, watch } from 'vue'

import TkIcon from './TkIcon.vue'
import type { IconName } from './icons'

const props = withDefaults(
  defineProps<{
    open: boolean
    title: string
    description?: string
    icon?: IconName
    danger?: boolean
  }>(),
  { icon: 'alert' },
)
const emit = defineEmits<{ close: [] }>()
const box = ref<HTMLElement | null>(null)

const onKey = (e: KeyboardEvent) => e.key === 'Escape' && props.open && emit('close')
onMounted(() => window.addEventListener('keydown', onKey))
onBeforeUnmount(() => window.removeEventListener('keydown', onKey))

// Fokus ke isian pertama agar bisa langsung mengetik / ditekan keyboard.
watch(
  () => props.open,
  async (isOpen) => {
    if (!isOpen) return
    await nextTick()
    box.value?.querySelector<HTMLElement>('input:not([type=file]), select, textarea')?.focus()
  },
)
</script>

<template>
  <div v-if="open" class="modal-backdrop" @mousedown="emit('close')">
    <div
      ref="box"
      class="dialog tk-modal"
      role="dialog"
      aria-modal="true"
      :aria-label="title"
      @mousedown.stop
    >
      <div :class="['dialog-icon', { danger }]"><TkIcon :name="icon" /></div>
      <h2>{{ title }}</h2>
      <p v-if="description">{{ description }}</p>
      <div class="modal-body"><slot /></div>
      <div class="button-row"><slot name="footer" /></div>
    </div>
  </div>
</template>
