<script setup lang="ts">
import { computed, ref, watch } from 'vue'

import DonationSuccess from '@/components/donations/DonationSuccess.vue'
import QrisPayment from '@/components/donations/QrisPayment.vue'
import AppIcon from '@/components/ui/AppIcon.vue'
import AppModal from '@/components/ui/AppModal.vue'
import { useToast } from '@/composables/useToast'
import { formatRupiah } from '@/utils/format'

const MIN_AMOUNT = 10_000
const DEFAULT_AMOUNT = 100_000
const amountOptions = [50_000, 100_000, 250_000, 500_000]

type Step = 'form' | 'qris' | 'success'

const props = defineProps<{
  open: boolean
  donationId: number
  programTitle: string
  organizerName: string
}>()

const emit = defineEmits<{ close: [] }>()
const { show } = useToast()

const step = ref<Step>('form')
const selectedAmount = ref(DEFAULT_AMOUNT)
const customAmount = ref<number | string>('')
const isAnonymous = ref(false)

watch(
  () => props.open,
  (isOpen) => {
    if (!isOpen) return

    step.value = 'form'
    selectedAmount.value = DEFAULT_AMOUNT
    customAmount.value = ''
    isAnonymous.value = false
  },
)

const hasCustomAmount = computed(
  () => customAmount.value !== '' && Number.isFinite(Number(customAmount.value)),
)

const finalAmount = computed(() =>
  hasCustomAmount.value ? Number(customAmount.value) : selectedAmount.value,
)

const canSubmit = computed(() => finalAmount.value >= MIN_AMOUNT)

// ID merchant contoh sampai terhubung ke penyedia QRIS asli.
const merchantId = computed(() => `ID1026000${props.donationId}889`)

function chooseAmount(amount: number) {
  selectedAmount.value = amount
  customAmount.value = ''
}

function goToPayment() {
  if (!canSubmit.value) return

  step.value = 'qris'
}

function confirmPayment() {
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
          :disabled="!canSubmit"
          @click="goToPayment"
        >
          Lanjut ke pembayaran QRIS
        </button>
      </template>

      <!-- Langkah 2: scan QRIS -->
      <template v-else>
        <div class="mt-4">
          <QrisPayment
            :amount="finalAmount"
            :organizer-name="organizerName"
            :merchant-id="merchantId"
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
        Simulasi pembayaran · QRIS contoh sebelum integrasi API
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
