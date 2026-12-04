<script setup lang="ts">
import { computed, onBeforeUnmount, ref, watch } from 'vue'

import DonationSuccess from '@/components/donations/DonationSuccess.vue'
import QrisPayment from '@/components/donations/QrisPayment.vue'
import RecaptchaField from '@/components/layout/RecaptchaField.vue'
import AppIcon from '@/components/ui/AppIcon.vue'
import AppModal from '@/components/ui/AppModal.vue'
import { useToast } from '@/composables/useToast'
import {
  createDonation,
  fetchDonationStatus,
  simulateDonation,
  type DonationCheckout,
} from '@/services/donationService'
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

// Captcha selalu ditampilkan di popup donasi, termasuk untuk jamaah yang sudah
// masuk, agar setiap transaksi donasi terlindungi dari kiriman otomatis.
const isCaptchaEnabled = import.meta.env.VITE_CAPTCHA_ENABLED !== 'false'
const requiresCaptcha = computed(() => isCaptchaEnabled)

const step = ref<Step>('form')
const selectedAmount = ref(DEFAULT_AMOUNT)
const customAmount = ref<number | string>('')
const captchaToken = ref('')
const captchaRef = ref<InstanceType<typeof RecaptchaField> | null>(null)
const isSubmitting = ref(false)
const isSimulating = ref(false)
const errorMessage = ref('')
const checkout = ref<DonationCheckout | null>(null)

let pollTimer: number | undefined

function stopPolling() {
  if (pollTimer !== undefined) {
    window.clearInterval(pollTimer)
    pollTimer = undefined
  }
}

function showPaymentSuccess() {
  stopPolling()
  step.value = 'success'
  show('Pembayaran donasi berhasil dikonfirmasi.', 'success')
}

function startPolling(donationId: string) {
  stopPolling()

  pollTimer = window.setInterval(async () => {
    const result = await fetchDonationStatus(donationId)

    if (!result.ok) return

    if (result.data.status === 'paid') {
      showPaymentSuccess()
    } else if (
      result.data.status === 'failed' ||
      result.data.status === 'expired'
    ) {
      stopPolling()
      show('Pembayaran gagal atau QRIS telah kedaluwarsa.', 'warning')
    }
  }, POLL_INTERVAL_MS)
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
    captchaToken.value = ''
    captchaRef.value?.reset()
    isSubmitting.value = false
    isSimulating.value = false
    errorMessage.value = ''
    checkout.value = null
  },
)

onBeforeUnmount(stopPolling)

const hasCustomAmount = computed(
  () =>
    customAmount.value !== '' &&
    Number.isFinite(Number(customAmount.value)),
)

const finalAmount = computed(() =>
  hasCustomAmount.value ? Number(customAmount.value) : selectedAmount.value,
)

const paidAmount = computed(
  () => checkout.value?.amount ?? finalAmount.value,
)

const isAmountValid = computed(() => finalAmount.value >= MIN_AMOUNT)

const canSubmit = computed(
  () =>
    isAmountValid.value &&
    !isSubmitting.value &&
    (!requiresCaptcha.value || captchaToken.value.length > 0),
)

const merchantId = computed(
  () => checkout.value?.gatewayRef || `REF-${props.donationId}`,
)

function chooseAmount(amount: number) {
  selectedAmount.value = amount
  customAmount.value = ''
}

function backToForm() {
  stopPolling()
  checkout.value = null
  errorMessage.value = ''
  step.value = 'form'
}

async function goToPayment() {
  if (!isAmountValid.value || isSubmitting.value) return

  if (requiresCaptcha.value && !captchaToken.value) {
    show('Selesaikan captcha dulu ya.', 'warning')
    return
  }

  isSubmitting.value = true
  errorMessage.value = ''

  const result = await createDonation({
    campaignId: String(props.donationId),
    amount: finalAmount.value,
    captchaToken: requiresCaptcha.value ? captchaToken.value : undefined,
  })

  isSubmitting.value = false

  if (!result.ok) {
    errorMessage.value = result.message
    show(result.message, 'warning')
    if (requiresCaptcha.value) {
      captchaRef.value?.reset()
    }
    return
  }

  checkout.value = result.data
  step.value = 'qris'
  startPolling(result.data.donationId)
}

async function confirmPayment() {
  if (!checkout.value) return

  const result = await fetchDonationStatus(checkout.value.donationId)

  if (!result.ok) {
    show(result.message, 'warning')
    return
  }

  if (result.data.status === 'paid') {
    showPaymentSuccess()
    return
  }

  if (
    result.data.status === 'failed' ||
    result.data.status === 'expired'
  ) {
    stopPolling()
    show('Pembayaran gagal atau QRIS telah kedaluwarsa.', 'warning')
    return
  }

  show('Pembayaran belum dikonfirmasi. Silakan tunggu beberapa saat.', 'warning')
}

async function simulatePayment() {
  if (!checkout.value || isSimulating.value) return

  isSimulating.value = true
  const donationId = checkout.value.donationId
  const result = await simulateDonation(donationId)

  if (!result.ok) {
    isSimulating.value = false
    show(result.message, 'warning')
    return
  }

  for (let attempt = 0; attempt < 15; attempt++) {
    if (!props.open || step.value !== 'qris') {
      isSimulating.value = false
      return
    }

    const statusRes = await fetchDonationStatus(donationId)
    if (statusRes.ok) {
      if (statusRes.data.status === 'paid') {
        isSimulating.value = false
        showPaymentSuccess()
        return
      }
      if (
        statusRes.data.status === 'failed' ||
        statusRes.data.status === 'expired'
      ) {
        isSimulating.value = false
        stopPolling()
        show('Pembayaran gagal atau QRIS telah kedaluwarsa.', 'warning')
        return
      }
    }

    await new Promise((resolve) => window.setTimeout(resolve, 1000))
  }

  isSimulating.value = false
  show('Simulasi dikirim. Menunggu konfirmasi pembayaran…', 'info')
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
          <p v-if="!isAmountValid && !isSubmitting" class="mt-1.5 text-xs text-danger">
            Donasi minimal {{ formatRupiah(MIN_AMOUNT) }}.
          </p>
        </div>

        <div class="mt-3.5 flex items-center justify-between border-t border-border pt-3.5">
          <span class="text-sm text-text-secondary">Total donasi</span>
          <span class="text-lg font-extrabold text-primary">
            {{ formatRupiah(finalAmount) }}
          </span>
        </div>

        <RecaptchaField
          v-if="requiresCaptcha"
          ref="captchaRef"
          v-model="captchaToken"
          class="mt-3.5"
        />

        <button
          type="button"
          class="btn btn-primary btn-lg mt-4 w-full"
          :disabled="!canSubmit || isSubmitting"
          @click="goToPayment"
        >
          {{ isSubmitting ? 'Menyiapkan QRIS…' : 'Lanjut ke pembayaran QRIS' }}
        </button>

        <p v-if="errorMessage" class="mt-2 text-center text-xs text-danger" role="alert">
          {{ errorMessage }}
        </p>
      </template>

      <!-- Langkah 2: scan QRIS -->
      <template v-else>
        <div class="mt-4">
          <QrisPayment
            :amount="paidAmount"
            :organizer-name="organizerName"
            :qr-string="checkout?.qrString"
            :reference="checkout?.gatewayRef || merchantId"
          />
        </div>

        <div class="mt-4 flex flex-col gap-2 sm:flex-row-reverse">
          <button
            type="button"
            class="btn btn-primary btn-lg flex-1"
            :disabled="isSimulating"
            @click="confirmPayment"
          >
            Saya sudah membayar
          </button>
          <button
            type="button"
            class="btn btn-ghost btn-lg flex-1"
            :disabled="isSimulating"
            @click="backToForm"
          >
            Ubah nominal
          </button>
        </div>

        <button
          type="button"
          class="btn btn-secondary btn-md mt-2 w-full"
          :disabled="isSimulating"
          @click="simulatePayment"
        >
          {{
            isSimulating
              ? 'Mensimulasikan pembayaran…'
              : 'Simulasikan Pembayaran (Test Mode)'
          }}
        </button>
      </template>

      <p class="mt-3 text-center text-[11px] text-text-muted">
        Status pembayaran diperiksa otomatis tiap 4 detik.
      </p>
    </div>

    <DonationSuccess v-else :amount="paidAmount" @done="emit('close')" />
  </AppModal>
</template>
