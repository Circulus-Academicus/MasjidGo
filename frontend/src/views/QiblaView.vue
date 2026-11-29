<script setup lang="ts">
import AppLayout from '@/components/layout/AppLayout.vue'
import QiblaDial from '@/components/qibla/QiblaDial.vue'
import AppIcon from '@/components/ui/AppIcon.vue'
import DetailToolbar from '@/components/ui/DetailToolbar.vue'
import { useQibla } from '@/composables/useQibla'
import { CITY_PRESETS } from '@/utils/qibla'

const {
  activeCityId,
  locationLabel,
  isLocating,
  heading,
  bearing,
  distanceKm,
  selectCity,
  locateMe,
  enableCompassSensor,
} = useQibla()
</script>

<template>
  <AppLayout>
    <div class="mx-auto max-w-3xl space-y-5">
      <div class="flex flex-wrap items-center justify-between gap-3">
        <DetailToolbar eyebrow="Panduan ibadah" title="Kompas Kiblat" back-to="/" />

        <div class="flex flex-wrap items-center gap-2">
          <button
            type="button"
            class="btn btn-outline btn-sm text-primary-dark"
            @click="enableCompassSensor"
          >
            <AppIcon name="compass" :size="15" />
            Aktifkan kompas
          </button>

          <button
            type="button"
            class="btn btn-primary btn-sm"
            :disabled="isLocating"
            @click="locateMe"
          >
            <AppIcon name="compass" :size="15" />
            {{ isLocating ? 'Mencari lokasi...' : 'Gunakan lokasi saya' }}
          </button>
        </div>
      </div>

      <QiblaDial
        :bearing="bearing"
        :heading="heading"
        :distance-km="distanceKm"
        :location-label="locationLabel"
      />

      <section class="card card-pad space-y-3">
        <div class="flex items-center justify-between gap-2">
          <h2 class="text-sm font-bold text-primary-dark">Pilih kota acuan</h2>
          <span class="meta-text">Fallback bila GPS mati</span>
        </div>

        <div class="flex flex-wrap gap-2">
          <button
            v-for="city in CITY_PRESETS"
            :key="city.id"
            type="button"
            class="btn btn-sm"
            :class="activeCityId === city.id ? 'btn-secondary text-primary-dark' : 'btn-outline'"
            @click="selectCity(city)"
          >
            {{ city.name }}
          </button>
        </div>
      </section>

      <div class="callout callout-primary text-xs">
        <AppIcon name="shieldCheck" :size="16" class="mt-0.5 shrink-0 text-primary-dark" />
        <p>
          Jauhkan perangkat dari casing magnetik atau permukaan logam saat memakai sensor kompas,
          lalu pastikan kembali dengan patokan arah masjid setempat sebelum sholat.
        </p>
      </div>
    </div>
  </AppLayout>
</template>