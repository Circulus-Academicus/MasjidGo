<script setup lang="ts">
defineProps<{ active: boolean }>()
defineEmits<{ toggle: [] }>()
</script>
<template>
  <button
    :class="['toggle', { active }]"
    :aria-pressed="active"
    :aria-label="active ? 'Nonaktifkan' : 'Aktifkan'"
    @click="$emit('toggle')"
  >
    <span />
  </button>
</template>
