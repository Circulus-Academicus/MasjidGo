<script setup lang="ts">
defineProps<{ label: string; error?: string; hint?: string; wide?: boolean }>()
</script>
<template>
  <label :class="{ wide }">
    {{ label }}
    <slot />
    <small v-if="error" class="field-error" role="alert">{{ error }}</small>
    <small v-else-if="hint" class="field-hint">{{ hint }}</small>
  </label>
</template>
