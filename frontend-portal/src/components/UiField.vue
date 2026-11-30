<script setup lang="ts">
defineProps<{ label: string }>();
</script>
<template>
  <label class="field">
    <span class="field-label"><slot name="icon" />{{ label }}</span>
    <slot />
  </label>
</template>
