<script setup lang="ts">
import AppIcon from '@/components/ui/AppIcon.vue'
import type { TicketStatus } from '@/types/jamaah'

defineProps<{
  category: string
  status: TicketStatus
  title: string
  subtitle: string
  date: string
  time: string
}>()

const statusClass: Record<TicketStatus, string> = {
  'Akan Datang': 'bg-white text-primary',
  Selesai: 'bg-white/90 text-text-secondary',
  Dibatalkan: 'bg-white text-danger',
}
</script>

<template>
  <div class="bg-primary-dark p-5 text-white sm:p-6">
    <div class="flex flex-wrap items-start justify-between gap-3">
      <span class="badge badge-on-primary">
        <AppIcon name="ticket" :size="13" />
        {{ category }}
      </span>

      <span class="badge" :class="statusClass[status]">
        {{ status }}
      </span>
    </div>

    <h2 class="mt-4 text-xl font-extrabold leading-tight sm:text-2xl">
      {{ title }}
    </h2>

    <p class="mt-1 text-sm text-white/80">
      {{ subtitle }}
    </p>

    <div class="mt-4 flex flex-wrap gap-x-4 gap-y-2 text-xs text-white/85">
      <span class="flex items-center gap-1.5">
        <AppIcon name="calendar" :size="14" />
        {{ date }}
      </span>

      <span class="flex items-center gap-1.5">
        <AppIcon name="clock" :size="14" />
        {{ time }}
      </span>
    </div>
  </div>
</template>
