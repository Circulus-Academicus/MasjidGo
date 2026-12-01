<script setup lang="ts">
import AppIcon from '@/components/ui/AppIcon.vue'
import { formatRupiah } from '@/utils/format'

defineProps<{
  amount: number
  organizerName: string
  merchantId: string
  qrString?: string
}>()
</script>

<template>
  <div
    class="flex flex-col items-center rounded-lg border border-dashed border-primary-muted bg-primary-soft/40 p-4 text-center"
  >
    <div
      class="flex h-40 w-40 flex-col items-center justify-center rounded-lg border border-border bg-surface p-3 text-primary"
    >
      <AppIcon name="qr" :size="80" />
      <p
        v-if="qrString"
        class="mt-1.5 w-full truncate font-mono text-[9px] text-text-muted"
        :title="qrString"
      >
        {{ qrString }}
      </p>
    </div>

    <p class="mt-3 text-xs font-bold text-primary-dark">{{ organizerName }}</p>
    <p class="mt-0.5 font-mono text-[11px] text-text-muted">Ref: {{ merchantId }}</p>

    <p class="mt-3 text-xl font-extrabold text-primary">{{ formatRupiah(amount) }}</p>
    <p class="mt-1 text-[11px] leading-relaxed text-text-secondary">
      Scan dengan aplikasi m-banking atau e-wallet yang mendukung QRIS.
    </p>
  </div>
</template>
