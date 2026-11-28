<script setup lang="ts">
import { CheckCircle2, X } from 'lucide-vue-next'
import { formatRupiah, formatDateTimeIndo } from '@/utils/format'
import type { Donation } from '@/types'

defineProps<{
  isOpen: boolean
  donation: Donation
}>()

const emit = defineEmits<{
  (e: 'close'): void
}>()
</script>

<template>
  <div
    v-if="isOpen"
    class="fixed inset-0 z-50 flex items-center justify-center p-4 bg-slate-950/70"
    role="dialog"
    aria-modal="true"
  >
    <div class="bg-surface rounded-2xl border border-line max-w-sm w-full shadow-2xl overflow-hidden animate-in fade-in zoom-in-95">
      <!-- Receipt Header -->
      <div class="p-6 bg-primary-700 text-white text-center flex flex-col items-center">
        <div class="w-12 h-12 rounded-full bg-white/20 flex items-center justify-center mb-2">
          <CheckCircle2 class="w-8 h-8 text-white" />
        </div>
        <h3 class="text-lg font-bold">Donasi Berhasil Disalurkan</h3>
        <p class="text-xs text-primary-100 mt-1">100% dana langsung masuk ke QRIS resmi masjid</p>
      </div>

      <!-- Receipt Body -->
      <div class="p-5 text-xs space-y-3">
        <div class="text-center pb-3 border-b border-line">
          <p class="text-content-secondary">Nominal Donasi</p>
          <p class="text-2xl font-black text-primary-700 tabular-nums mt-0.5">
            {{ formatRupiah(donation.amount) }}
          </p>
        </div>

        <div class="flex justify-between py-1">
          <span class="text-content-secondary">Program Donasi</span>
          <span class="font-semibold text-content-primary text-right max-w-[180px] truncate">
            {{ donation.campaign?.title || 'Kas Operasional Masjid' }}
          </span>
        </div>

        <div class="flex justify-between py-1">
          <span class="text-content-secondary">Masjid Tujuan</span>
          <span class="font-semibold text-content-primary text-right max-w-[180px] truncate">
            {{ donation.campaign?.mosque?.name || 'Masjid Resmi' }}
          </span>
        </div>

        <div class="flex justify-between py-1">
          <span class="text-content-secondary">Waktu Pembayaran</span>
          <span class="font-medium text-content-primary tabular-nums">
            {{ formatDateTimeIndo(donation.paid_at || donation.created_at) }}
          </span>
        </div>

        <div class="flex justify-between py-1">
          <span class="text-content-secondary">Metode</span>
          <span class="font-semibold text-content-primary uppercase">
            {{ donation.channel }}
          </span>
        </div>

        <div class="flex justify-between py-1">
          <span class="text-content-secondary">No. Transaksi</span>
          <span class="font-mono text-[11px] text-content-secondary tabular-nums">
            {{ donation.id.substring(0, 18) }}...
          </span>
        </div>
      </div>

      <!-- Receipt Footer -->
      <div class="p-4 bg-slate-50 border-t border-line">
        <button
          type="button"
          @click="emit('close')"
          class="w-full py-2.5 bg-primary-700 hover:bg-primary-800 text-white font-semibold text-xs rounded-xl transition"
        >
          Selesai & Tutup Kuitansi
        </button>
      </div>
    </div>
  </div>
</template>
