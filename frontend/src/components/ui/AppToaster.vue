<script setup lang="ts">
import AppIcon from './AppIcon.vue'
import { useToast, type ToastTone } from '../../composables/useToast'

const { toasts, dismiss } = useToast()

const toneStyles: Record<ToastTone, string> = {
  success: 'border-primary-muted bg-primary-soft text-primary-dark',
  info: 'border-border bg-surface text-text-secondary',
  warning: 'border-secondary/30 bg-secondary-soft text-secondary',
}

const toneIcons: Record<ToastTone, 'checkCircle' | 'info'> = {
  success: 'checkCircle',
  info: 'info',
  warning: 'info',
}
</script>

<template>
  <div
    class="pointer-events-none fixed inset-x-4 bottom-24 z-[110] flex flex-col items-center gap-2 sm:inset-x-auto sm:right-6 sm:bottom-6 sm:items-end"
    role="status"
    aria-live="polite"
  >
    <TransitionGroup
      enter-active-class="transition duration-200 ease-out"
      enter-from-class="translate-y-2 opacity-0"
      enter-to-class="translate-y-0 opacity-100"
      leave-active-class="transition duration-150 ease-in"
      leave-from-class="opacity-100"
      leave-to-class="translate-y-1 opacity-0"
    >
      <div
        v-for="toast in toasts"
        :key="toast.id"
        :class="[
          'pointer-events-auto flex w-full items-center gap-3 rounded-xl border px-4 py-3 shadow-pop sm:max-w-sm',
          toneStyles[toast.tone],
        ]"
      >
        <AppIcon :name="toneIcons[toast.tone]" :size="18" class="shrink-0" />

        <p class="min-w-0 flex-1 text-sm font-medium leading-snug">
          {{ toast.message }}
        </p>

        <button
          type="button"
          class="shrink-0 rounded-full p-1 opacity-70 transition hover:opacity-100"
          aria-label="Tutup notifikasi"
          @click="dismiss(toast.id)"
        >
          <AppIcon name="close" :size="14" />
        </button>
      </div>
    </TransitionGroup>
  </div>
</template>
