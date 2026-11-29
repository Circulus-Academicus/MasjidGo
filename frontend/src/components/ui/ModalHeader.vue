<script setup lang="ts">
import AppIcon from '@/components/ui/AppIcon.vue'

defineProps<{
  title: string
}>()

defineEmits<{
  close: []
}>()
</script>

<template>
  <div class="flex items-center justify-between">
    <h2 class="text-lg font-bold text-text">{{ title }}</h2>

    <button
      type="button"
      class="btn btn-ghost btn-icon"
      aria-label="Tutup dialog"
      @click="$emit('close')"
    >
      <AppIcon name="close" :size="18" />
    </button>
  </div>
</template>
