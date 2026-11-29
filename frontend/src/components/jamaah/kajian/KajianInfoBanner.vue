<script setup lang="ts">
import AppIcon from '@/components/ui/AppIcon.vue'

defineProps<{
  title?: string
  description?: string
}>()
</script>

<template>
  <div
    class="flex items-start gap-3 rounded-lg border border-primary-muted bg-primary-soft p-4 sm:p-5"
  >
    <span
      class="flex h-9 w-9 shrink-0 items-center justify-center rounded-md bg-surface text-primary shadow-sm"
    >
      <AppIcon name="ticket" :size="17" />
    </span>

    <div class="min-w-0">
      <h3 class="text-sm font-bold text-primary-dark">
        {{ title ?? 'Pendaftaran kajian gratis' }}
      </h3>

      <p class="mt-1 text-xs leading-relaxed text-primary-dark/75 sm:text-sm">
        {{
          description ?? 'Tiket digital tersimpan otomatis di Profil › Tiket saya setelah mendaftar.'
        }}
      </p>
    </div>
  </div>
</template>
