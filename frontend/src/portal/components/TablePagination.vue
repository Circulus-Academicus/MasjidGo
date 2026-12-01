<script setup lang="ts">
import { ChevronLeft, ChevronRight } from '@lucide/vue'
import UiButton from './UiButton.vue'
withDefaults(defineProps<{ count?: number }>(), { count: 5 })
</script>
<template>
  <div class="pagination">
    <span>Menampilkan {{ count }} data</span>
    <div>
      <UiButton variant="ghost"
        ><template #icon><ChevronLeft :size="15" /></template>Sebelumnya</UiButton
      >
      <UiButton variant="secondary"
        ><template #icon><ChevronRight :size="15" /></template>Berikutnya</UiButton
      >
    </div>
  </div>
</template>
