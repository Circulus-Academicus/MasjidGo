<script setup lang="ts">
import { ref, watch } from 'vue'
const props = withDefaults(
  defineProps<{ modelValue?: string; placeholder?: string; type?: string }>(),
  { type: 'text' },
)
const emit = defineEmits<{ 'update:modelValue': [string] }>()
const v = ref(props.modelValue ?? '')
watch(
  () => props.modelValue,
  (x) => (v.value = x ?? ''),
)
</script>
<template>
  <input
    class="input"
    :type="type"
    :placeholder="placeholder"
    v-model="v"
    @input="emit('update:modelValue', v)"
  />
</template>
