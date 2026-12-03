<script setup lang="ts">
import { Search, X } from '@lucide/vue'
defineProps<{ placeholder: string; modelValue?: string }>()
defineEmits<{ 'update:modelValue': [string]; submit: [] }>()
</script>
<template>
  <div class="search-box">
    <Search :size="17" />
    <input
      :placeholder="placeholder"
      :value="modelValue"
      @input="$emit('update:modelValue', ($event.target as HTMLInputElement).value)"
      @keydown.enter="$emit('submit')"
    />
    <button v-if="modelValue" aria-label="Hapus pencarian" @click="$emit('update:modelValue', '')">
      <X :size="15" />
    </button>
  </div>
</template>
