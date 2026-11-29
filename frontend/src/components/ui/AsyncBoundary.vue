<script setup lang="ts">
import EmptyState from '@/components/ui/EmptyState.vue'
import SkeletonGrid from '@/components/ui/SkeletonGrid.vue'
import type { LoadStatus } from '@/utils/loadStatus'

defineProps<{
  status: LoadStatus
  error?: string
}>()

defineEmits<{
  retry: []
}>()
</script>

<template>
  <!-- Memuat: tampilkan kerangka (slot "loading", bawaannya deretan kartu). -->
  <div v-if="status === 'loading' || status === 'idle'" aria-busy="true">
    <slot name="loading">
      <SkeletonGrid />
    </slot>
  </div>

  <!-- Gagal: pesan galat + tombol coba lagi. -->
  <div v-else-if="status === 'error'" role="alert">
    <EmptyState
      icon="info"
      title="Gagal memuat data"
      :description="error || 'Terjadi kesalahan. Periksa koneksimu lalu coba lagi.'"
      action-label="Coba lagi"
      @action="$emit('retry')"
    />
  </div>

  <slot v-else />
</template>
