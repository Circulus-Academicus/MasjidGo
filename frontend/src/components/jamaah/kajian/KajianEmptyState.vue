<script setup lang="ts">
import EmptyState from '@/components/ui/EmptyState.vue'

defineEmits<{
  reset: []
}>()
</script>

<template>
  <EmptyState
    icon="search"
    title="Kajian tidak ditemukan"
    description="Belum ada kajian yang sesuai dengan pencarian atau filter yang kamu pilih. Coba kata kunci lain."
    action-label="Reset filter"
    @action="$emit('reset')"
  />
</template>
