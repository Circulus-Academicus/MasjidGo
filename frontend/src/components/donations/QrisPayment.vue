<script setup lang="ts">
import AppIcon from '@/components/ui/AppIcon.vue'
import { formatRupiah } from '@/utils/format'

defineProps<{
  amount: number
  organizerName: string
  merchantId: string
}>()
</script>

<template>
  <div
    class="flex flex-col items-center rounded-lg border border-dashed border-primary-muted bg-primary-soft/40 p-4 text-center"
  >
    <div
      class="flex h-40 w-40 items-center justify-center rounded-lg border border-border bg-surface text-primary"
    >
      <AppIcon name="qr" :size="96" />
    </div>

    <p class="mt-3 text-xs font-bold text-primary-dark">{{ organizerName }}</p>
    <p class="mt-0.5 font-mono text-[11px] text-text-muted">NMID: {{ merchantId }}</p>

    <p class="mt-3 text-xl font-extrabold text-primary">{{ formatRupiah(amount) }}</p>
    <p class="mt-1 text-[11px] leading-relaxed text-text-secondary">
      Scan dengan aplikasi m-banking atau e-wallet yang mendukung QRIS.
    </p>
  </div>
</template>
