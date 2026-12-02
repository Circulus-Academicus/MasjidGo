<script setup lang="ts">
import { onBeforeUnmount, onMounted } from 'vue'
import { AlertCircle, ShieldCheck, X } from '@lucide/vue'
const props = defineProps<{
  open: boolean
  title: string
  description?: string
  danger?: boolean
}>()
const emit = defineEmits<{ close: [] }>()
const onKey = (e: KeyboardEvent) => e.key === 'Escape' && props.open && emit('close')
onMounted(() => window.addEventListener('keydown', onKey))
onBeforeUnmount(() => window.removeEventListener('keydown', onKey))
</script>
<template>
  <div v-if="open" class="overlay" @mousedown="emit('close')">
    <div class="dialog" role="dialog" aria-modal="true" :aria-label="title" @mousedown.stop>
      <div :class="['dialog-icon', { danger }]">
        <AlertCircle v-if="danger" :size="22" />
        <ShieldCheck v-else :size="22" />
      </div>
      <button class="dialog-close" aria-label="Tutup dialog" @click="emit('close')">
        <X :size="19" />
      </button>
      <h2>{{ title }}</h2>
      <p v-if="description">{{ description }}</p>
      <div v-if="$slots.default" class="dialog-body"><slot /></div>
      <div class="dialog-footer"><slot name="footer" /></div>
    </div>
  </div>
</template>
