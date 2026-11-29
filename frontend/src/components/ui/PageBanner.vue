<script setup lang="ts">
defineProps<{
  title: string
  description?: string
  badge?: string
}>()
</script>

<template>
  <section class="rounded-2xl bg-primary-dark p-5 text-white sm:p-6">
    <div class="flex flex-col gap-4 sm:flex-row sm:items-center sm:justify-between">
      <div class="max-w-xl min-w-0">
        <span v-if="badge" class="badge badge-on-primary">{{ badge }}</span>

        <h1 class="text-2xl font-bold tracking-tight text-white sm:text-3xl" :class="badge && 'mt-2'">
          {{ title }}
        </h1>

        <p v-if="description" class="mt-1 text-sm text-white/80">{{ description }}</p>
      </div>

      <div v-if="$slots.actions" class="shrink-0">
        <slot name="actions" />
      </div>
    </div>

    <div v-if="$slots.default" class="mt-4">
      <slot />
    </div>
  </section>
</template>
