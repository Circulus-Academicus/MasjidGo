<script setup lang="ts">
defineProps<{ title: string; subtitle: string }>()
</script>
<template>
  <div class="page-title">
    <div>
      <h1>{{ title }}</h1>
      <p>{{ subtitle }}</p>
    </div>
    <slot />
  </div>
</template>
