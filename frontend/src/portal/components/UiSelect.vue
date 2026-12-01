<script setup lang="ts">
import { ref, watch } from 'vue'
import { ChevronDown } from '@lucide/vue'
const props = defineProps<{ modelValue?: string }>()
const emit = defineEmits<{ 'update:modelValue': [string] }>()
const v = ref(props.modelValue)
watch(
  () => props.modelValue,
  (x) => (v.value = x),
)
</script>
<template>
  <div class="select-wrap">
    <select class="input" v-model="v" @change="emit('update:modelValue', v ?? '')">
      <slot />
    </select>
    <ChevronDown :size="16" />
  </div>
</template>
