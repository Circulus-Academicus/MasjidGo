<script setup lang="ts">
import { computed, onBeforeUnmount, onMounted, ref } from 'vue'
import { RouterLink } from 'vue-router'

import AppIcon from '@/components/ui/AppIcon.vue'
import { authMosqueImage } from '@/mocks/mosques'
import { useLocationStore } from '@/stores/location'
import { usePrayerStore } from '@/stores/prayer'
import { formatCountdown, formatFullDate, getPrayerState } from '@/utils/format'

const location = useLocationStore()
const prayer = usePrayerStore()

const now = ref(new Date())
let timer: ReturnType<typeof setInterval> | undefined

const times = computed(() => prayer.times)
const city = computed(() => location.cityName)
const prayerState = computed(() => getPrayerState(times.value, now.value))
const countdown = computed(() =>
  prayerState.value.next ? formatCountdown(prayerState.value.remainingMs) : '--:--:--',
)
const todayLabel = computed(() => formatFullDate(now.value))

function isNextPrayer(name: string): boolean {
  return prayerState.value.next?.name === name
}

onMounted(() => {
  void prayer.ensureLoaded()

  timer = setInterval(() => {
    now.value = new Date()
  }, 1000)
})

onBeforeUnmount(() => {
  if (timer) clearInterval(timer)
})
</script>

<template>
  <section
    class="relative overflow-hidden rounded-xl bg-primary-dark bg-cover bg-center p-4 text-white shadow-card sm:p-5"
    :style="{ backgroundImage: `url(${authMosqueImage})` }"
  >
    <!-- Overlay supaya teks tetap jelas terbaca -->
    <div
      aria-hidden="true"
      class="absolute inset-0 bg-gradient-to-r from-emerald-950/90 via-primary-dark/80 to-primary-dark/65"
    ></div>

    <div class="relative z-10">
      <div class="flex flex-wrap items-start justify-between gap-3">
        <div class="min-w-0">
          <button
            type="button"
            class="inline-flex max-w-full items-center gap-1.5 rounded-full bg-white/15 px-3 py-1.5 text-xs font-medium text-white/95 ring-1 ring-white/20 transition hover:bg-white/25"
            aria-label="Ubah lokasi kota"
            @click="location.openPicker()"
          >
            <AppIcon name="mapPin" :size="13" class="shrink-0" />
            <span class="truncate">{{ location.isLocating ? 'Mendeteksi...' : city }}</span>
            <AppIcon name="chevronDown" :size="12" class="shrink-0 text-white/75" />
          </button>

          <p class="mt-2.5 text-[11px] font-semibold tracking-wide text-white/70 uppercase">
            Salat berikutnya
          </p>

          <h2 class="mt-0.5 text-2xl font-extrabold tracking-tight sm:text-3xl">
            {{ prayerState.next?.name ?? 'Jadwal salat' }}
          </h2>

          <p class="mt-0.5 text-xs text-white/80 sm:text-sm">
            {{ prayerState.next?.time }} WIB · {{ todayLabel }}
          </p>
        </div>

        <div class="rounded-lg bg-white/10 px-3.5 py-2.5 text-right backdrop-blur-xs ring-1 ring-white/15">
          <p class="text-[10px] font-medium tracking-wide text-white/70 uppercase">
            Menuju salat
          </p>
          <p class="mt-0.5 text-lg font-bold tabular-nums sm:text-xl">
            {{ countdown }}
          </p>
        </div>
      </div>

      <div class="mt-4 grid grid-cols-5 gap-1.5">
        <div
          v-for="prayer in times"
          :key="prayer.name"
          class="rounded-md px-1 py-2 text-center transition-colors"
          :class="
            isNextPrayer(prayer.name)
              ? 'bg-white text-primary-dark shadow-sm'
              : 'bg-black/25 text-white backdrop-blur-xs'
          "
        >
          <p
            class="text-[10px] font-medium sm:text-[11px]"
            :class="isNextPrayer(prayer.name) ? 'text-primary-dark/70' : 'text-white/75'"
          >
            {{ prayer.name }}
          </p>
          <p class="mt-0.5 text-[11px] font-bold tabular-nums sm:text-xs">
            {{ prayer.time }}
          </p>
        </div>
      </div>

      <p v-if="prayer.status === 'error'" class="mt-2 text-[11px] text-white/80">
        Jadwal salat gagal dimuat. Buka halaman ini lagi untuk mencoba ulang.
      </p>

      <div class="mt-4 flex flex-col gap-2 sm:flex-row">
        <RouterLink to="/kiblat" 
        class="btn btn-sm flex-1 border border-white/30 bg-black/20 text-white transition-colors hover:bg-white/15">
          <AppIcon name="compass" :size="15" />
          Kompas Kiblat
        </RouterLink>

        <RouterLink
          to="/dzikir"
          class="btn btn-sm flex-1 border border-white/30 bg-black/20 text-white transition-colors hover:bg-white/15"
        >
          <AppIcon name="moon" :size="15" />
          Dzikir & Tasbih
        </RouterLink>
      </div>
      </div>
  </section>
</template>
