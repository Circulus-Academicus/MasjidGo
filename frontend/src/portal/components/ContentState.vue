<script setup lang="ts">
import { AlertCircle, FileText, RefreshCw } from '@lucide/vue'
import UiCard from './UiCard.vue'
import UiButton from './UiButton.vue'
defineProps<{ state: 'data' | 'loading' | 'empty' | 'error' }>()
defineEmits<{ retry: [] }>()
</script>
<template>
  <UiCard v-if="state === 'loading'">
    <div class="skeleton-wrap">
      <div class="skeleton filters" />
      <div class="skeleton line wide" />
      <div v-for="i in 6" :key="i" class="skeleton row" />
    </div>
  </UiCard>
  <UiCard v-else-if="state === 'empty' || state === 'error'">
    <div class="state-box">
      <div :class="state === 'error' ? 'state-icon error' : 'state-icon'">
        <AlertCircle v-if="state === 'error'" :size="28" />
        <FileText v-else :size="28" />
      </div>
      <h2>{{ state === 'error' ? 'Data belum berhasil dimuat' : 'Belum ada data di sini' }}</h2>
      <p>
        {{
          state === 'error'
            ? 'Terjadi kendala saat mengambil data. Silakan coba kembali.'
            : 'Data baru akan muncul di halaman ini.'
        }}
      </p>
      <UiButton @click="$emit('retry')"
        ><template #icon><RefreshCw :size="16" /></template
        >{{ state === 'error' ? 'Coba lagi' : 'Muat ulang' }}</UiButton
      >
    </div>
  </UiCard>
  <slot v-else />
</template>
