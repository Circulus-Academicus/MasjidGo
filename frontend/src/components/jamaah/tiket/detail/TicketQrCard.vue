<script setup lang="ts">
import { computed, onBeforeUnmount, onMounted, ref, watch } from 'vue'

import AppIcon from '@/components/ui/AppIcon.vue'
import { fetchTicketQr } from '@/services/ticketService'
import type { Ticket } from '@/types/jamaah'

const props = defineProps<{
  ticket: Ticket
}>()

const token = ref('')
const isLoading = ref(false)
const errorMessage = ref('')
const refreshSeconds = ref(30)

let timer: ReturnType<typeof setInterval> | undefined

const isInactive = computed(
  () => props.ticket.status === 'Dibatalkan' || props.ticket.status === 'Selesai',
)

const isCheckedIn = computed(() => Boolean(props.ticket.checkedInAt))

const qrImage = computed(() => {
  if (!token.value) return ''

  return `https://api.qrserver.com/v1/create-qr-code/?size=224x224&margin=8&data=${encodeURIComponent(
    token.value,
  )}`
})

function clearTimer() {
  if (timer) {
    clearInterval(timer)
    timer = undefined
  }
}

async function loadQr() {
  if (isInactive.value || isCheckedIn.value) return

  clearTimer()
  isLoading.value = true
  errorMessage.value = ''

  const result = await fetchTicketQr(props.ticket)

  isLoading.value = false

  if (!result.ok) {
    errorMessage.value = result.message
    return
  }

  token.value = result.data.token
  refreshSeconds.value = Math.max(result.data.refresh_interval || 30, 5)

  timer = setInterval(() => {
    void loadQr()
  }, refreshSeconds.value * 1000)
}

watch(
  () => props.ticket.id,
  () => {
    token.value = ''
    clearTimer()
    void loadQr()
  },
)

onMounted(() => {
  void loadQr()
})

onBeforeUnmount(clearTimer)
</script>

<template>
  <section class="card card-pad text-center">
    <h2 class="text-sm font-bold text-text">Kode QR tiket</h2>

    <p class="mt-1 text-xs leading-relaxed text-text-secondary">
      Tunjukkan kode ini kepada panitia untuk verifikasi kehadiran.
    </p>

    <div
      v-if="isCheckedIn"
      class="mx-auto mt-4 flex aspect-square w-full max-w-56 flex-col items-center justify-center rounded-lg border border-primary-muted bg-primary-soft p-4"
    >
      <AppIcon name="checkCircle" :size="48" class="text-primary" />
      <p class="mt-2 text-xs font-semibold text-primary-dark">Sudah diverifikasi</p>
      <p class="mt-1 text-[11px] leading-relaxed text-text-secondary">
        Tiket ini sudah dipindai oleh panitia.
      </p>
    </div>

    <div
      v-else-if="isInactive"
      class="mx-auto mt-4 flex aspect-square w-full max-w-56 flex-col items-center justify-center rounded-lg border border-border bg-surface-muted p-4"
    >
      <AppIcon name="close" :size="40" class="text-text-muted" />
      <p class="mt-2 text-xs font-semibold text-text-muted">Tiket tidak aktif</p>
    </div>

    <div
      v-else
      class="mx-auto mt-4 flex aspect-square w-full max-w-56 flex-col items-center justify-center overflow-hidden rounded-lg border border-primary-muted bg-surface p-3"
    >
      <img
        v-if="qrImage"
        :src="qrImage"
        alt="Kode QR tiket"
        class="h-full w-full object-contain"
        width="224"
        height="224"
      />

      <template v-else-if="isLoading">
        <AppIcon name="refresh" :size="36" class="animate-spin text-primary" />
        <p class="mt-2 text-[11px] font-semibold text-primary-dark">Menyiapkan QR…</p>
      </template>

      <template v-else>
        <AppIcon name="qr" :size="48" class="text-primary-muted" />
        <p class="mt-2 text-[11px] text-text-muted">QR belum tersedia</p>
      </template>
    </div>

    <p v-if="errorMessage" class="mt-3 text-xs text-danger" role="alert">
      {{ errorMessage }}
    </p>

    <p v-else-if="!isInactive && !isCheckedIn && qrImage" class="mt-3 text-[11px] text-text-muted">
      Diperbarui otomatis tiap {{ refreshSeconds }} detik. Jangan bagikan kode ini.
    </p>

    <button
      v-if="!isInactive && !isCheckedIn"
      type="button"
      class="btn btn-outline btn-sm mt-3"
      :disabled="isLoading"
      @click="loadQr"
    >
      <AppIcon name="refresh" :size="14" />
      Muat ulang QR
    </button>
  </section>
</template>
