<script setup lang="ts">
import { computed } from 'vue'

import AppIcon from '@/components/ui/AppIcon.vue'

const props = defineProps<{
  bearing: number
  heading: number | null
  distanceKm: number
  locationLabel: string
}>()

const dialRotation = computed(() => (props.heading === null ? 0 : -props.heading))
const pointerRotation = computed(() =>
  props.heading === null ? props.bearing : props.bearing - props.heading,
)
const formattedBearing = computed(() => `${props.bearing.toFixed(1)}°`)
</script>

<template>
  <section class="card card-pad">
    <div class="flex flex-wrap items-center justify-between gap-2">
      <div>
        <span class="badge bg-primary-dark text-white">Arah kiblat</span>
        <h2 class="mt-2 text-2xl font-extrabold text-primary-dark">
          {{ formattedBearing }}
          <span class="text-sm font-semibold text-text-secondary">dari Utara</span>
        </h2>
      </div>

      <div class="text-right">
        <p class="meta-text">Jarak ke Ka'bah</p>
        <p class="text-sm font-bold text-primary-dark">
          {{ distanceKm.toLocaleString('id-ID') }} km
        </p>
      </div>
    </div>

    <div class="mt-6 flex flex-col items-center">
      <div
        class="relative flex h-60 w-60 items-center justify-center rounded-full border-2 border-primary-dark/30 bg-primary-dark/5"
      >
        <div
          class="absolute inset-3 rounded-full border border-primary-dark/20 text-primary-dark bg-surface transition-transform duration-150"
          :style="{ transform: `rotate(${dialRotation}deg)` }"
        >
          <span class="absolute top-2 left-1/2 -translate-x-1/2 text-xs font-extrabold text-primary-dark">
            U
          </span>
          <span class="meta-text absolute bottom-2 left-1/2 -translate-x-1/2 font-semibold">S</span>
          <span class="meta-text absolute top-1/2 left-2.5 -translate-y-1/2 font-semibold">B</span>
          <span class="meta-text absolute top-1/2 right-2.5 -translate-y-1/2 font-semibold">T</span>
        </div>

        <div
          class="pointer-events-none absolute inset-5 flex items-start justify-center transition-transform duration-150"
          :style="{ transform: `rotate(${pointerRotation}deg)` }"
        >
          <div class="flex flex-col items-center">
            <span class="badge bg-primary-dark px-2 py-0.5 text-[11px] font-bold text-white">
              Kiblat
            </span>
            <span class="mt-1 h-20 w-1 rounded-full bg-primary-dark" />
          </div>
        </div>

        <div
          class="relative z-10 flex h-10 w-10 items-center justify-center rounded-full border border-primary-dark bg-primary-dark text-white"
        >
          <AppIcon name="compass" :size="18" />
        </div>
      </div>

      <p class="mt-4 text-center text-xs font-semibold text-primary-dark">
        Lokasi aktif: {{ locationLabel }}
      </p>
      <p class="meta-text mt-1 text-center">
        <template v-if="heading !== null">
          Sensor kompas aktif · arah perangkat {{ Math.round(heading) }}°
        </template>
        <template v-else>
          Mode sudut tetap · gunakan bearing {{ formattedBearing }} dari arah Utara kompas fisik
        </template>
      </p>
    </div>
  </section>
</template>