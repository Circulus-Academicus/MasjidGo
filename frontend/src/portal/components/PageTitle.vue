<script setup lang="ts">
import { ArrowLeft } from '@lucide/vue'
defineProps<{ title: string; description: string; back?: boolean }>()
defineEmits<{ back: [] }>()
</script>
<template>
  <div class="page-title">
    <div class="title-line">
      <button v-if="back" class="icon-btn" aria-label="Kembali" @click="$emit('back')">
        <ArrowLeft :size="19" />
      </button>
      <div>
        <h1>{{ title }}</h1>
        <p>{{ description }}</p>
      </div>
    </div>
    <slot name="action" />
  </div>
</template>
