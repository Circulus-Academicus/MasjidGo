<script setup lang="ts">
import { onBeforeUnmount, onMounted } from 'vue'
import { X } from '@lucide/vue'
const props = defineProps<{ open: boolean; title: string; subtitle?: string }>()
const emit = defineEmits<{ close: [] }>()
const onKey = (e: KeyboardEvent) => e.key === 'Escape' && props.open && emit('close')
onMounted(() => window.addEventListener('keydown', onKey))
onBeforeUnmount(() => window.removeEventListener('keydown', onKey))
</script>
<template>
  <div v-if="open" class="overlay drawer-overlay" @mousedown="emit('close')">
    <aside class="drawer" role="dialog" aria-modal="true" :aria-label="title" @mousedown.stop>
      <div class="drawer-head">
        <div>
          <h2>{{ title }}</h2>
          <p v-if="subtitle">{{ subtitle }}</p>
        </div>
        <button class="icon-btn" aria-label="Tutup panel" @click="emit('close')">
          <X :size="20" />
        </button>
      </div>
      <div class="drawer-body"><slot /></div>
      <div v-if="$slots.footer" class="drawer-footer"><slot name="footer" /></div>
    </aside>
  </div>
</template>
