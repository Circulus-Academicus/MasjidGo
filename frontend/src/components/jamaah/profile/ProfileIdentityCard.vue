<script setup lang="ts">
import { computed } from 'vue'

import AppIcon from '@/components/ui/AppIcon.vue'
import type { IconName } from '@/components/ui/icons'
import { getInitials } from '@/utils/format'

const props = defineProps<{
  name: string
  email: string
  phone: string
  city: string
  joinedAt: string
}>()

const initials = computed(() => getInitials(props.name))

const biodata = computed<{ label: string; value: string; icon: IconName; amber?: boolean }[]>(() => [
  { label: 'Email', value: props.email, icon: 'user' },
  { label: 'Nomor telepon', value: props.phone, icon: 'clock' },
  { label: 'Lokasi', value: props.city, icon: 'mapPin', amber: true },
  { label: 'Bergabung sejak', value: props.joinedAt, icon: 'calendar' },
])
</script>

<template>
  <section class="card overflow-hidden">
    <div class="flex items-center gap-4 border-b border-primary-muted/70 bg-primary-soft/50 p-5">
      <span
        class="flex h-14 w-14 shrink-0 items-center justify-center rounded-2xl bg-primary-dark text-lg font-extrabold text-white"
      >
        {{ initials }}
      </span>
      <div class="min-w-0">
        <h2 class="truncate text-lg font-bold text-text">{{ name }}</h2>
        <span class="badge badge-primary mt-1 text-primary-dark">Jamaah terdaftar</span>
      </div>
    </div>

    <dl class="space-y-3.5 p-5 text-sm">
      <div v-for="item in biodata" :key="item.label" class="flex items-start gap-2.5">
        <span
          class="flex h-7 w-7 shrink-0 items-center justify-center rounded-lg"
          :class="item.amber ? 'bg-secondary-soft text-secondary' : 'bg-primary-soft text-primary-dark'"
        >
          <AppIcon :name="item.icon" :size="14" />
        </span>
        <div class="min-w-0">
          <dt class="text-[11px] text-text-muted">{{ item.label }}</dt>
          <dd class="truncate font-medium text-text">{{ item.value }}</dd>
        </div>
      </div>
    </dl>
  </section>
</template>