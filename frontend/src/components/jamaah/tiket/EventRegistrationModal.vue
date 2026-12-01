<script setup lang="ts">
import { computed, ref, watch } from 'vue'

import AppIcon from '@/components/ui/AppIcon.vue'
import AppModal from '@/components/ui/AppModal.vue'
import { useAuthStore } from '@/stores/auth'
import type { EntityId, TicketCategory } from '@/types/jamaah'
import { isValidEmail } from '@/utils/validators'

type Attendee = { name: string; email: string }

const props = defineProps<{
  open: boolean
  kind: TicketCategory
  title: string
  date: string
  time: string
  location: string
  /** Sisa kursi (kajian) atau sisa kupon (Jumat Berkah). */
  remaining: number
  /** Terisi setelah tiket berhasil dibuat; menandai langkah sukses. */
  ticketId?: EntityId
}>()

const emit = defineEmits<{
  close: []
  submit: [attendee: Attendee]
  viewTicket: [ticketId: EntityId]
}>()

const copy = {
  Kajian: {
    modalTitle: 'Pendaftaran kajian',
    heading: 'Konfirmasi pendaftaran',
    intro: 'Lengkapi data berikut untuk mendaftar kajian.',
    remainingLabel: 'Sisa kursi',
    remainingUnit: 'kursi',
    agree: 'Saya bersedia mengikuti kajian sesuai jadwal dan memberikan data yang benar.',
    submit: 'Konfirmasi pendaftaran',
    successTitle: 'Pendaftaran berhasil',
    successText: 'Kamu terdaftar pada kajian',
  },
  'Jumat Berkah': {
    modalTitle: 'Ambil kupon Jumat Berkah',
    heading: 'Konfirmasi pengambilan kupon',
    intro: 'Lengkapi data berikut untuk mengambil kupon.',
    remainingLabel: 'Sisa kupon',
    remainingUnit: 'kupon',
    agree: 'Saya akan datang sesuai jadwal dan memberikan data yang benar.',
    submit: 'Ambil kupon',
    successTitle: 'Kupon berhasil diambil',
    successText: 'Kamu mendapatkan kupon untuk',
  },
} as const

const text = computed(() => copy[props.kind])

const auth = useAuthStore()

const fullName = ref(auth.profile.name)
const email = ref(auth.profile.email)
const agreeToTerms = ref(false)

const isSuccess = computed(() => props.ticketId !== undefined)
const isEmailValid = computed(() => isValidEmail(email.value))
const canSubmit = computed(
  () => fullName.value.trim().length >= 3 && isEmailValid.value && agreeToTerms.value,
)

watch(
  () => props.open,
  (isOpen) => {
    if (!isOpen) return

    fullName.value = auth.profile.name
    email.value = auth.profile.email
    agreeToTerms.value = false
  },
)

function submitForm() {
  if (!canSubmit.value) return

  emit('submit', { name: fullName.value.trim(), email: email.value.trim() })
}
</script>

<template>
  <AppModal :open="open" :title="text.modalTitle" @close="emit('close')">
    <div v-if="!isSuccess" class="p-5 sm:p-6">
      <div class="flex items-start justify-between gap-3">
        <div>
          <h2 class="text-lg font-bold text-text">{{ text.heading }}</h2>
          <p class="mt-1 text-sm text-text-secondary">{{ text.intro }}</p>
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

      <div class="mt-4 rounded-xl bg-background p-4">
        <p class="text-sm font-semibold leading-snug text-text">{{ title }}</p>

        <div class="mt-2 space-y-1 text-xs text-text-secondary">
          <p class="flex items-center gap-1.5">
            <AppIcon name="calendar" :size="13" class="text-primary" />
            {{ date }}
          </p>
          <p class="flex items-center gap-1.5">
            <AppIcon name="clock" :size="13" class="text-primary" />
            {{ time }}
          </p>
          <p class="flex items-start gap-1.5">
            <AppIcon name="mapPin" :size="13" class="mt-0.5 shrink-0 text-primary" />
            {{ location }}
          </p>
        </div>

        <div class="mt-2 flex items-center justify-between border-t border-border pt-2">
          <span class="text-xs text-text-muted">{{ text.remainingLabel }}</span>
          <span class="text-xs font-semibold text-primary">
            {{ remaining }} {{ text.remainingUnit }}
          </span>
        </div>
      </div>

      <form class="mt-4 space-y-4" novalidate @submit.prevent="submitForm">
        <div>
          <label for="nama-pendaftar" class="field-label">Nama lengkap</label>
          <input
            id="nama-pendaftar"
            v-model="fullName"
            type="text"
            class="input"
            autocomplete="name"
            placeholder="Nama sesuai identitas"
          />
        </div>

        <div>
          <label for="email-pendaftar" class="field-label">Email</label>
          <input
            id="email-pendaftar"
            v-model="email"
            type="email"
            class="input"
            autocomplete="email"
            placeholder="nama@email.com"
          />
          <p v-if="email && !isEmailValid" class="mt-1.5 text-xs text-danger">
            Format email belum valid.
          </p>
        </div>

        <label class="flex items-start gap-2.5 text-xs leading-relaxed text-text-secondary">
          <input
            v-model="agreeToTerms"
            type="checkbox"
            class="mt-0.5 h-4 w-4 shrink-0 rounded border-border-strong text-primary accent-primary"
          />
          <span>{{ text.agree }}</span>
        </label>

        <div class="flex flex-col gap-2 sm:flex-row-reverse">
          <button type="submit" class="btn btn-primary btn-lg flex-1" :disabled="!canSubmit">
            {{ text.submit }}
          </button>

          <button type="button" class="btn btn-ghost btn-lg flex-1" @click="emit('close')">
            Batal
          </button>
        </div>
      </form>
    </div>

    <div v-else class="p-6 text-center" aria-live="polite">
      <div
        class="mx-auto flex h-14 w-14 items-center justify-center rounded-full bg-primary-soft text-primary"
      >
        <AppIcon name="checkCircle" :size="30" />
      </div>

      <h2 class="mt-4 text-xl font-bold text-text">{{ text.successTitle }}</h2>

      <p class="mt-2 text-sm leading-relaxed text-text-secondary">
        {{ text.successText }}
        <span class="font-semibold text-text">{{ title }}</span
        >. Tiket digital tersimpan di Profil › Tiket saya.
      </p>

      <div class="mt-5 space-y-2">
        <button
          type="button"
          class="btn btn-primary btn-lg w-full"
          @click="ticketId !== undefined && emit('viewTicket', ticketId)"
        >
          <AppIcon name="ticket" :size="17" />
          Lihat tiket saya
        </button>

        <button type="button" class="btn btn-ghost btn-lg w-full" @click="emit('close')">
          Tutup
        </button>
      </div>
    </div>
  </AppModal>
</template>
