<script setup lang="ts">
import { RouterLink } from 'vue-router'

import AppIcon from '@/components/ui/AppIcon.vue'
import type { Ticket } from '@/types/jamaah'

defineProps<{
  ticket: Ticket
}>()

const statusClass: Record<Ticket['status'], string> = {
  'Akan Datang': 'badge-primary',
  Selesai: 'badge-neutral',
  Dibatalkan: 'badge-danger',
}
</script>

<template>
  <RouterLink
    :to="`/profil/tiket/${ticket.id}`"
    class="card card-hover group flex flex-col overflow-hidden"
  >
    <div
      class="flex items-center justify-between gap-3 border-b border-border bg-background px-4 py-3"
    >
      <span class="text-[11px] font-semibold tracking-wide text-text-muted uppercase">
        {{ ticket.subtitle }}
      </span>

      <span class="badge" :class="statusClass[ticket.status]">
        {{ ticket.status }}
      </span>
    </div>

    <div class="flex flex-1 flex-col p-4 sm:p-5">
      <h3 class="text-base font-bold leading-snug text-text transition group-hover:text-primary">
        {{ ticket.title }}
      </h3>

      <p class="mt-1.5 flex items-center gap-1.5 text-sm text-text-secondary">
        <AppIcon name="mosque" :size="15" class="shrink-0 text-text-muted" />
        <span class="truncate">{{ ticket.mosque }}</span>
      </p>

      <div class="mt-3 mb-4 grid grid-cols-2 gap-2 text-xs">
        <div class="flex items-start gap-1.5">
          <AppIcon name="calendar" :size="14" class="mt-0.5 shrink-0 text-primary" />
          <span class="font-medium text-text-secondary">{{ ticket.date }}</span>
        </div>

        <div class="flex items-start gap-1.5">
          <AppIcon name="clock" :size="14" class="mt-0.5 shrink-0 text-primary" />
          <span class="font-medium text-text-secondary">{{ ticket.time }}</span>
        </div>
      </div>

      <div class="mt-auto flex items-center justify-between gap-2 border-t border-border pt-3">
        <span class="font-mono text-[11px] tracking-wide text-text-muted">
          {{ ticket.bookingCode }}
        </span>

        <span
          class="inline-flex items-center gap-1 rounded-md bg-primary-soft px-3 py-1.5 text-xs font-semibold text-primary transition group-hover:bg-primary group-hover:text-white"
        >
          Lihat tiket
          <AppIcon name="chevronRight" :size="14" class="transition group-hover:translate-x-0.5" />
        </span>
      </div>
    </div>
  </RouterLink>
</template>
