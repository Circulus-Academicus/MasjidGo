<script setup lang="ts">
import AppIcon from '@/components/ui/AppIcon.vue'
import AppModal from '@/components/ui/AppModal.vue'
import ModalHeader from '@/components/ui/ModalHeader.vue'
import { useIdleTimeout } from '@/composables/useIdleTimeout'

const { phase, secondsLeft, stayLoggedIn, logoutNow } = useIdleTimeout()
</script>

<template>
  <AppModal :open="phase === 'warning'" title="Sesi akan berakhir" size="sm" @close="stayLoggedIn">
    <div class="p-5 sm:p-6">
      <ModalHeader title="Sesi akan berakhir" @close="stayLoggedIn" />

      <div class="mt-5 flex flex-col items-center text-center">
        <span
          class="flex size-12 items-center justify-center rounded-full bg-secondary-soft text-secondary"
        >
          <AppIcon name="clock" :size="22" />
        </span>

        <p class="mt-4 text-sm text-text-secondary">
          Kamu tidak beraktivitas beberapa saat. Demi keamanan akun, kamu akan keluar otomatis dalam
        </p>

        <p
          class="mt-3 text-4xl font-bold tabular-nums text-text"
          role="timer"
          aria-live="off"
          data-testid="idle-countdown"
        >
          {{ secondsLeft }} detik
        </p>
      </div>

      <div class="mt-6 flex flex-col gap-2">
        <button type="button" class="btn btn-primary btn-md w-full" @click="stayLoggedIn">
          Tetap masuk
        </button>
        <button type="button" class="btn btn-outline btn-md w-full" @click="logoutNow">
          Keluar sekarang
        </button>
      </div>
    </div>
  </AppModal>
</template>
