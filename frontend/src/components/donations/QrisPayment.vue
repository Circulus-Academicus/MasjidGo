<script setup lang="ts">
import { computed } from 'vue'

import AppIcon from '@/components/ui/AppIcon.vue'
import { formatRupiah } from '@/utils/format'

const props = defineProps<{
  amount: number
  organizerName: string
  qrString?: string
  reference?: string
  merchantId?: string
}>()

const displayReference = computed(
  () => props.reference || props.merchantId || '',
)

const qrImage = computed(() => {
  if (!props.qrString) return ''

  return `https://api.qrserver.com/v1/create-qr-code/?size=200x200&margin=8&data=${encodeURIComponent(
    props.qrString,
  )}`
})
</script>

<template>
  <div
    class="flex flex-col items-center rounded-lg border border-dashed border-primary-muted bg-primary-soft/40 p-4 text-center"
  >
    <div
      class="flex h-48 w-48 items-center justify-center overflow-hidden rounded-lg border border-border bg-surface p-2 text-primary"
    >
      <img
        v-if="qrImage"
        :src="qrImage"
        alt="Kode QRIS pembayaran donasi"
        class="h-full w-full object-contain"
        width="200"
        height="200"
      />
      <AppIcon v-else name="qr" :size="96" />
    </div>

    <p class="mt-3 text-xs font-bold text-primary-dark">
      {{ organizerName }}
    </p>

    <p
      v-if="displayReference"
      class="mt-0.5 font-mono text-[11px] text-text-muted"
    >
      Ref: {{ displayReference }}
    </p>

    <p class="mt-3 text-xl font-extrabold text-primary">
      {{ formatRupiah(amount) }}
    </p>

    <p class="mt-1 text-[11px] leading-relaxed text-text-secondary">
      Scan dengan aplikasi m-banking atau e-wallet yang mendukung QRIS.
    </p>
  </div>
</template>
