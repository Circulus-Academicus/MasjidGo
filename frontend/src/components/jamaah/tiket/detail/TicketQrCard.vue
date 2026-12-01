<script setup lang="ts">
import { onBeforeUnmount, onMounted, ref, watch } from 'vue'

import AppIcon from '@/components/ui/AppIcon.vue'
import { fetchTicketDynamicQR } from '@/services/ticketService'
import type { EntityId, TicketCategory } from '@/types/jamaah'

const props = defineProps<{
  ticketId: EntityId
  category: TicketCategory
}>()

const qrToken = ref('')
const expiresIn = ref(30)
const isLoading = ref(true)
const errorMessage = ref('')

let refreshTimer: number | undefined
let countdownTimer: number | undefined

function clearTimers() {
  if (refreshTimer !== undefined) {
    window.clearTimeout(refreshTimer)
    refreshTimer = undefined
  }
  if (countdownTimer !== undefined) {
    window.clearInterval(countdownTimer)
    countdownTimer = undefined
  }
}

async function loadQr() {
  clearTimers()
  isLoading.value = true
  errorMessage.value = ''

  const res = await fetchTicketDynamicQR(props.category, props.ticketId)
  isLoading.value = false

  if (!res.ok) {
    errorMessage.value = res.message
    return
  }

  qrToken.value = res.data.token
  const intervalSec = res.data.refresh_interval || 30
  expiresIn.value = res.data.expires_in_sec || intervalSec

  countdownTimer = window.setInterval(() => {
    if (expiresIn.value > 1) {
      expiresIn.value -= 1
    }
  }, 1000)

  refreshTimer = window.setTimeout(() => {
    void loadQr()
  }, intervalSec * 1000)
}

watch(
  () => [props.ticketId, props.category] as const,
  () => {
    void loadQr()
  },
)

onMounted(() => {
  void loadQr()
})

onBeforeUnmount(() => {
  clearTimers()
})
</script>

<template>
  <section class="card card-pad text-center">
    <h2 class="text-sm font-bold text-text">Kode QR tiket</h2>

    <p class="mt-1 text-xs leading-relaxed text-text-secondary">
      Tunjukkan kode ini kepada panitia untuk verifikasi kehadiran.
    </p>

    <div
      class="mx-auto mt-4 flex aspect-square w-full max-w-56 flex-col items-center justify-center rounded-lg border-2 border-dashed border-primary-muted bg-primary-soft p-4"
    >
      <AppIcon name="qr" :size="72" class="text-primary" />
      <p v-if="isLoading" class="mt-2 text-[11px] font-semibold text-primary-dark">
        Memuat token QR...
      </p>
      <p v-else-if="errorMessage" class="mt-2 text-[11px] text-warning">
        {{ errorMessage }}
      </p>
      <template v-else>
        <p class="mt-2 max-w-full truncate font-mono text-[11px] font-bold text-primary-dark">
          {{ qrToken }}
        </p>
        <p class="mt-1 text-[10px] text-text-muted">
          Berganti otomatis dalam {{ expiresIn }} detik
        </p>
      </template>
    </div>
  </section>
</template>
