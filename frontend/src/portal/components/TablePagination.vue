<script setup lang="ts">
import { ChevronLeft, ChevronRight } from '@lucide/vue'
import UiButton from './UiButton.vue'

defineProps<{ page: number; pageCount: number; total: number; from: number; to: number }>()
defineEmits<{ prev: []; next: [] }>()
</script>
<template>
  <div class="pagination">
    <span v-if="total">Menampilkan {{ from }}–{{ to }} dari {{ total }} data</span>
    <span v-else>Tidak ada data</span>
    <div>
      <UiButton variant="ghost" :disabled="page <= 1" @click="$emit('prev')"
        ><template #icon><ChevronLeft :size="15" /></template>Sebelumnya</UiButton
      >
      <span class="page-indicator">Halaman {{ page }} / {{ pageCount }}</span>
      <UiButton variant="secondary" :disabled="page >= pageCount" @click="$emit('next')"
        ><template #icon><ChevronRight :size="15" /></template>Berikutnya</UiButton
      >
    </div>
  </div>
</template>
