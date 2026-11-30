<script setup lang="ts">
withDefaults(defineProps<{ variant?: string; disabled?: boolean; type?: "button" | "submit" }>(), {
  variant: "primary",
  type: "button",
});
</script>
<template>
  <button :type="type" :class="['btn', 'btn-' + variant]" :disabled="disabled">
    <span><slot /></span>
    <slot name="icon" />
  </button>
</template>
