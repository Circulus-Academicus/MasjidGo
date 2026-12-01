<script setup lang="ts">
import TkIcon from './TkIcon.vue'
import type { IconName } from './icons'
withDefaults(
  defineProps<{ tone?: 'green' | 'orange' | 'red' | 'gray' | 'gold'; icon?: IconName }>(),
  { tone: 'green' },
)
</script>
<template>
  <span :class="['pill', tone]"><TkIcon v-if="icon" :name="icon" :size="14" /> <slot /></span>
</template>
