<script setup lang="ts">
import TkIcon from './TkIcon.vue'
import type { IconName } from './icons'
withDefaults(
  defineProps<{
    variant?: 'primary' | 'outline' | 'danger' | 'ghost'
    icon?: IconName
    disabled?: boolean
  }>(),
  { variant: 'primary' },
)
</script>
<template>
  <button :class="['btn', variant]" :disabled="disabled">
    <span><slot /></span><TkIcon v-if="icon" :name="icon" :size="18" />
  </button>
</template>
