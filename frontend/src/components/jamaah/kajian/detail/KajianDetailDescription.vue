<script setup lang="ts">
withDefaults(
  defineProps<{
    description: string
    heading?: string
  }>(),
  {
    heading: 'Tentang kajian',
  },
)
</script>

<template>
  <section class="card card-pad">
    <h3 class="text-base font-bold text-text">{{ heading }}</h3>

    <p class="mt-3 text-sm leading-7 text-text-secondary">
      {{ description }}
    </p>
  </section>
</template>
