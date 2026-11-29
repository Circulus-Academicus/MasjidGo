<script setup lang="ts">
import AppIcon from '@/components/ui/AppIcon.vue'
import { formatRupiah } from '@/utils/format'

defineProps<{
  amount: number
  isAnonymous: boolean
}>()

const emit = defineEmits<{
  done: []
}>()
</script>

<template>
  <div class="p-6 text-center" aria-live="polite">
    <div
      class="mx-auto flex h-14 w-14 items-center justify-center rounded-full bg-primary-soft text-primary"
    >
      <AppIcon name="checkCircle" :size="30" />
    </div>
    <h2 class="mt-4 text-xl font-bold text-text">Jazakallahu khairan</h2>
    <p class="mt-2 text-sm leading-relaxed text-text-secondary">
      Donasi sebesar <span class="font-semibold text-text">{{ formatRupiah(amount) }}</span> via
      <span class="font-semibold text-text">QRIS</span>
      <span v-if="isAnonymous">
        sebagai <strong class="text-text">Hamba Allah (Anonim)</strong>
      </span>
      sudah dicatat dan sedang menunggu verifikasi pembayaran.
    </p>
    <button type="button" class="btn btn-primary btn-lg mt-5 w-full" @click="emit('done')">
      Selesai
    </button>
  </div>
</template>
