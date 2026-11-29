<script setup lang="ts">
import AppIcon from '@/components/ui/AppIcon.vue'
import type { IconName } from '@/components/ui/icons'

defineProps<{
  icon: IconName
  label: string
  value: string
}>()
</script>

<template>
  <div class="flex items-start gap-2.5">
    <span
      class="flex h-8 w-8 shrink-0 items-center justify-center rounded-lg bg-background text-primary"
    >
      <AppIcon :name="icon" :size="15" />
    </span>

    <div class="min-w-0">
      <p class="text-[11px] text-text-muted">{{ label }}</p>
      <p class="text-sm font-semibold text-text">{{ value }}</p>
    </div>
  </div>
</template>
