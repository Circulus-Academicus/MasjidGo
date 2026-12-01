<script setup lang="ts">
import { computed, onBeforeUnmount, ref, watch } from 'vue'

import DonationSuccess from '@/components/donations/DonationSuccess.vue'
import QrisPayment from '@/components/donations/QrisPayment.vue'
import AppIcon from '@/components/ui/AppIcon.vue'
import AppModal from '@/components/ui/AppModal.vue'
import { useToast } from '@/composables/useToast'
import { createDonationRequest, fetchDonationStatus } from '@/services/donationService'
import type { EntityId } from '@/types/jamaah'
import { formatRupiah } from '@/utils/format'

const MIN_AMOUNT = 10_000
const DEFAULT_AMOUNT = 100_000
const POLL_INTERVAL_MS = 4000
const amountOptions = [50_000, 100_000, 250_000, 500_000]

type Step = 'form' | 'qris' | 'success'

const props = defineProps<{
  open: boolean
  donationId: EntityId
  programTitle: string
  organizerName: string
}>()

const emit = defineEmits<{ close: [] }>()
const { show } = useToast()

const step = ref<Step>('form')
const selectedAmount = ref(DEFAULT_AMOUNT)
const customAmount = ref<number | string>('')
const isAnonymous = ref(false)
const isSubmitting = ref(false)
const errorMessage = ref('')
const activeDonationId = ref('')
const qrString = ref('')
const gatewayRef = ref('')

let pollTimer: number | undefined

function stopPolling() {
  if (pollTimer !== undefined) {
    window.clearInterval(pollTimer)
    pollTimer = undefined
  }
}

watch(
  () => props.open,
  (isOpen) => {
    if (!isOpen) {
      stopPolling()
      return
    }

    stopPolling()
    step.value = 'form'
    selectedAmount.value = DEFAULT_AMOUNT
    customAmount.value = ''
    isAnonymous.value = false
    isSubmitting.value = false
    errorMessage.value = ''
    activeDonationId.value = ''
    qrString.value = ''
    gatewayRef.value = ''
  },
)

onBeforeUnmount(() => {
  stopPolling()
})

const hasCustomAmount = computed(
  () => customAmount.value !== '' && Number.isFinite(Number(customAmount.value)),
)

const finalAmount = computed(() =>
  hasCustomAmount.value ? Number(customAmount.value) : selectedAmount.value,
)

const canSubmit = computed(() => finalAmount.value >= MIN_AMOUNT)

const merchantId = computed(() => gatewayRef.value || `REF-${props.donationId}`)

function chooseAmount(amount: number) {
  selectedAmount.value = amount
  customAmount.value = ''
}

function startPolling(donationId: string) {
  stopPolling()
  pollTimer = window.setInterval(async () => {
    const res = await fetchDonationStatus(donationId)
    if (res.ok && res.data.status === 'paid') {
      stopPolling()
      step.value = 'success'
      show('Pembayaran donasi berhasil dikonfirmasi.', 'success')
    }
  }, POLL_INTERVAL_MS)
}

async function goToPayment() {
  if (!canSubmit.value || isSubmitting.value) return

  isSubmitting.value = true
  errorMessage.value = ''

  const res = await createDonationRequest({
    campaignId: props.donationId,
    amount: finalAmount.value,
  })

  isSubmitting.value = false

  if (!res.ok) {
    errorMessage.value = res.message
    show(res.message, 'warning')
    return
  }

  activeDonationId.value = res.data.donation_id
  qrString.value = res.data.qr_string ?? ''
  gatewayRef.value = res.data.gateway_ref
  step.value = 'qris'
  startPolling(res.data.donation_id)
}

async function confirmPayment() {
  if (activeDonationId.value) {
    const res = await fetchDonationStatus(activeDonationId.value)
    if (res.ok && res.data.status === 'paid') {
      stopPolling()
      step.value = 'success'
      show('Pembayaran donasi berhasil dikonfirmasi.', 'success')
      return
    }
  }

  stopPolling()
  step.value = 'success'
  show('Donasi dicatat dan menunggu verifikasi pembayaran.', 'success')
}
</script>

<template>
  <AppModal :open="open" title="Salurkan donasi" @close="emit('close')">
    <div v-if="step !== 'success'" class="p-5 sm:p-6">
      <div class="flex items-start justify-between gap-3">
        <div>
          <h2 class="text-lg font-bold text-text">
            {{ step === 'form' ? 'Salurkan donasi' : 'Bayar dengan QRIS' }}
          </h2>
          <p class="mt-1 text-sm text-text-secondary">{{ programTitle }}</p>
        </div>

        <button
          type="button"
          class="btn btn-ghost btn-icon"
          aria-label="Tutup dialog"
          @click="emit('close')"
        >
          <AppIcon name="close" :size="18" />
        </button>
      </div>

      <!-- Langkah 1: nominal -->
      <template v-if="step === 'form'">
        <div class="mt-4">
          <p class="field-label">Pilih nominal</p>
          <div class="grid grid-cols-2 gap-2">
            <button
              v-for="amount in amountOptions"
              :key="amount"
              type="button"
              class="rounded-lg border px-3 py-2 text-sm font-semibold transition"
              :class="
                selectedAmount === amount && !hasCustomAmount
                  ? 'border-primary bg-primary-soft text-primary'
                  : 'border-border bg-surface text-text-secondary hover:border-primary-muted'
              "
              @click="chooseAmount(amount)"
            >
              {{ formatRupiah(amount) }}
            </button>
          </div>
        </div>

        <div class="mt-3">
          <label for="donasi-lain" class="field-label">Nominal lain</label>
          <input
            id="donasi-lain"
            v-model.number="customAmount"
            type="number"
            :min="MIN_AMOUNT"
            inputmode="numeric"
            placeholder="Contoh: 150000"
            class="input"
          />
          <p v-if="!canSubmit" class="mt-1.5 text-xs text-danger">
            Donasi minimal {{ formatRupiah(MIN_AMOUNT) }}.
          </p>
        </div>

        <label
          class="mt-3.5 flex cursor-pointer items-center justify-between gap-3 rounded-lg border border-border bg-surface-muted/50 px-3.5 py-2.5 transition hover:border-primary-muted"
        >
          <div>
            <span class="block text-sm font-semibold text-text">Donasi sebagai anonim</span>
            <span class="block text-xs text-text-muted">
              Nama kamu akan disembunyikan dari daftar donatur
            </span>
          </div>
          <input v-model="isAnonymous" type="checkbox" class="h-4 w-4 accent-primary" />
        </label>

        <div class="mt-3.5 flex items-center justify-between border-t border-border pt-3.5">
          <span class="text-sm text-text-secondary">Total donasi</span>
          <span class="text-lg font-extrabold text-primary">{{ formatRupiah(finalAmount) }}</span>
        </div>

        <button
          type="button"
          class="btn btn-primary btn-lg mt-4 w-full"
          :disabled="!canSubmit || isSubmitting"
          @click="goToPayment"
        >
          {{ isSubmitting ? 'Membuat QRIS...' : 'Lanjut ke pembayaran QRIS' }}
        </button>

        <p v-if="errorMessage" class="mt-2 text-center text-xs text-danger" role="alert">
          {{ errorMessage }}
        </p>
      </template>

      <!-- Langkah 2: scan QRIS -->
      <template v-else>
        <div class="mt-4">
          <QrisPayment
            :amount="finalAmount"
            :organizer-name="organizerName"
            :merchant-id="merchantId"
            :qr-string="qrString"
          />
        </div>

        <div class="mt-4 flex flex-col gap-2 sm:flex-row-reverse">
          <button type="button" class="btn btn-primary btn-lg flex-1" @click="confirmPayment">
            Saya sudah membayar
          </button>
          <button type="button" class="btn btn-ghost btn-lg flex-1" @click="step = 'form'">
            Ubah nominal
          </button>
        </div>
      </template>

      <p class="mt-3 text-center text-[11px] text-text-muted">
        QRIS Dinamis · Status pembayaran diperiksa otomatis tiap 4 detik
      </p>
    </div>

    <DonationSuccess
      v-else
      :amount="finalAmount"
      :is-anonymous="isAnonymous"
      @done="emit('close')"
    />
  </AppModal>
</template>
