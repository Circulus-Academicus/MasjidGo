<script setup lang="ts">
import { computed, type Component } from 'vue'
import { CheckCircle2, XCircle, AlertCircle, Clock3 } from '@lucide/vue'
const props = withDefaults(defineProps<{ tone?: string }>(), { tone: 'gray' })
const Ic = computed(
  () =>
    (({ green: CheckCircle2, red: XCircle, orange: AlertCircle }) as Record<string, Component>)[
      props.tone
    ] ?? Clock3,
)
</script>
<template>
  <span :class="['badge', 'badge-' + tone]">
    <slot name="icon"><component :is="Ic" :size="13" /></slot>
    <slot />
  </span>
</template>
