<script setup lang="ts">
import AppIcon from '@/components/ui/AppIcon.vue'

defineProps<{
  name: string
  address: string
  city: string
}>()

const emit = defineEmits<{
  openMaps: []
}>()
</script>

<template>
  <section class="card overflow-hidden">
    <div class="flex flex-wrap items-center justify-between gap-3 p-5 sm:p-6">
      <h3 class="text-base font-bold text-text">Lokasi &amp; akses</h3>

      <button type="button" class="link-more" @click="emit('openMaps')">
        Buka di Google Maps
        <AppIcon name="external" :size="15" />
      </button>
    </div>

    <div
      class="relative mx-5 mb-4 h-44 overflow-hidden rounded-lg border border-border bg-surface-muted sm:mx-6 sm:h-52"
    >
      <div
        aria-hidden="true"
        class="absolute inset-0 opacity-60"
        style="
          background-image:
            linear-gradient(to right, #e3e8e5 1px, transparent 1px),
            linear-gradient(to bottom, #e3e8e5 1px, transparent 1px);
          background-size: 36px 36px;
        "
      />

      <div class="relative flex h-full flex-col items-center justify-center px-6 text-center">
        <span
          class="flex h-11 w-11 items-center justify-center rounded-full bg-primary text-white shadow-card"
        >
          <AppIcon name="mosque" :size="20" />
        </span>

        <p class="mt-3 text-sm font-bold text-primary-dark">{{ name }}</p>
        <p class="mt-0.5 text-xs text-text-secondary">{{ city }}</p>

        <button
          type="button"
          class="mt-3 text-xs font-semibold text-primary transition hover:text-primary-hover"
          @click="emit('openMaps')"
        >
          Lihat rute
        </button>
      </div>
    </div>

    <div class="px-5 pb-5 sm:px-6 sm:pb-6">
      <p class="flex items-start gap-2 text-sm leading-relaxed text-text-secondary">
        <AppIcon name="mapPin" :size="15" class="mt-0.5 shrink-0 text-primary" />
        <span>{{ address }}</span>
      </p>
    </div>
  </section>
</template>
