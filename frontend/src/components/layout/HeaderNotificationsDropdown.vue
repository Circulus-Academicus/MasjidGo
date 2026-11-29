<script setup lang="ts">
import AppIcon from '@/components/ui/AppIcon.vue'
import type { AppNotification } from '@/types/notification'

defineProps<{
  open: boolean
  items: AppNotification[]
  unreadCount: number
}>()
</script>

<template>
  <Transition
    enter-active-class="transition duration-150 ease-out"
    enter-from-class="translate-y-1 opacity-0"
    enter-to-class="translate-y-0 opacity-100"
    leave-active-class="transition duration-100 ease-in"
    leave-from-class="opacity-100"
    leave-to-class="translate-y-1 opacity-0"
  >
    <div
      v-if="open"
      class="absolute top-[calc(100%+0.75rem)] right-0 w-[min(22rem,calc(100vw-2rem))] overflow-hidden rounded-xl border border-primary-muted/70 bg-surface shadow-pop"
    >
      <div class="flex items-center justify-between border-b border-border bg-primary-soft/45 px-4 py-3">
        <p class="text-sm font-bold text-text">Notifikasi</p>
        <span class="badge badge-primary text-primary-dark">{{ unreadCount }} baru</span>
      </div>

      <ul class="max-h-80 divide-y divide-border overflow-y-auto">
        <li
          v-for="item in items"
          :key="item.id"
          class="flex gap-3 px-4 py-3 transition hover:bg-primary-soft/35"
        >
          <span
            class="mt-0.5 flex h-9 w-9 shrink-0 items-center justify-center rounded-lg"
            :class="item.unread ? 'bg-primary-dark text-white' : 'bg-primary-soft text-primary-dark'"
          >
            <AppIcon :name="item.icon" :size="17" />
          </span>

          <div class="min-w-0">
            <p class="flex items-center gap-2 text-sm font-semibold text-text">
              <span class="truncate">{{ item.title }}</span>
              <span v-if="item.unread" class="h-1.5 w-1.5 shrink-0 rounded-full bg-secondary" />
            </p>
            <p class="mt-0.5 line-clamp-2 text-xs leading-relaxed text-text-secondary">
              {{ item.message }}
            </p>
            <p class="mt-1 text-[11px] text-text-muted">{{ item.time }}</p>
          </div>
        </li>
      </ul>
    </div>
  </Transition>
</template>