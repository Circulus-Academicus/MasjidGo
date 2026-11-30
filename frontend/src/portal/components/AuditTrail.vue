<script setup lang="ts">
import { History } from '@lucide/vue'
withDefaults(defineProps<{ text?: string; actor?: string; time?: string; title?: string }>(), {
  text: 'Data pengajuan dibuat',
  actor: 'Ahmad Fauzi',
  time: '18 Jun 2025, 09.14',
  title: 'Jejak',
})
</script>
<template>
  <div class="trail">
    <div class="trail-icon"><History :size="17" /></div>
    <div>
      <strong>{{ title }}</strong>
      <p>
        <b>{{ actor }}</b> · {{ time }}
      </p>
      <span>{{ text }}</span>
    </div>
  </div>
</template>
