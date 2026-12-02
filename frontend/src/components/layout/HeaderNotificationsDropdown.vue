<script setup lang="ts">
import AppIcon from '@/components/ui/AppIcon.vue'
import type { AppNotification } from '@/types/notification'

defineProps<{
  open: boolean
  items: AppNotification[]
  unreadCount: number
}>()

const emit = defineEmits<{
  select: [id: string]
  markAll: []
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
        <button
          v-if="unreadCount"
          type="button"
          class="text-[11px] font-semibold text-primary hover:underline"
          @click="emit('markAll')"
        >
          Tandai semua
        </button>
        <span v-else class="badge badge-primary text-primary-dark">0 baru</span>
      </div>

      <ul v-if="items.length" class="max-h-80 divide-y divide-border overflow-y-auto">
        <li v-for="item in items" :key="item.id">
          <button
            type="button"
            class="flex w-full gap-3 px-4 py-3 text-left transition hover:bg-primary-soft/35"
            @click="emit('select', item.id)"
          >
            <span
              class="mt-0.5 flex h-9 w-9 shrink-0 items-center justify-center rounded-lg"
              :class="item.unread ? 'bg-primary-dark text-white' : 'bg-primary-soft text-primary-dark'"
            >
              <AppIcon :name="item.icon" :size="17" />
            </span>

            <span class="min-w-0">
              <span class="flex items-center gap-2 text-sm font-semibold text-text">
                <span class="truncate">{{ item.title }}</span>
                <span v-if="item.unread" class="h-1.5 w-1.5 shrink-0 rounded-full bg-secondary" />
              </span>
              <span class="mt-0.5 line-clamp-2 block text-xs leading-relaxed text-text-secondary">
                {{ item.message }}
              </span>
              <span class="mt-1 block text-[11px] text-text-muted">{{ item.time }}</span>
            </span>
          </button>
        </li>
      </ul>

      <p v-else class="px-4 py-8 text-center text-xs text-text-muted">
        Belum ada notifikasi.
      </p>
    </div>
  </Transition>
</template>
