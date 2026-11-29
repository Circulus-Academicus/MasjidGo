<script setup lang="ts">
defineProps<{
  title: string
  eyebrow?: string
  description?: string
}>()
</script>

<template>
  <div class="flex flex-wrap items-end justify-between gap-4">
    <div class="min-w-0">
      <p v-if="eyebrow" class="eyebrow">{{ eyebrow }}</p>

      <h1 class="mt-2 text-2xl font-bold tracking-tight text-text sm:text-3xl">
        {{ title }}
      </h1>

      <p v-if="description" class="mt-2 max-w-2xl text-sm leading-relaxed text-text-secondary">
        {{ description }}
      </p>
    </div>

    <div v-if="$slots.actions" class="flex shrink-0 items-center gap-2">
      <slot name="actions" />
    </div>
  </div>
</template>
