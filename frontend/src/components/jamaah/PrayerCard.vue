<script setup lang="ts">
import { computed, onBeforeUnmount, onMounted, ref } from 'vue'
import { RouterLink } from 'vue-router'

import AppIcon from '@/components/ui/AppIcon.vue'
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
    class="relative overflow-hidden rounded-xl bg-gradient-to-br from-emerald-950 via-primary-dark to-primary p-4 text-white shadow-card sm:p-5"
  >
    <div class="relative z-10">
      <div class="flex items-start justify-between gap-3">
        <div class="min-w-0 flex-1">
          <button
            type="button"
            class="inline-flex max-w-full items-center gap-1.5 rounded-full bg-white/15 px-3 py-1 text-xs font-medium text-white/95 ring-1 ring-white/20 transition hover:bg-white/25"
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

          <p class="mt-0.5 text-xs leading-snug text-white/80 sm:text-sm">
            {{ prayerState.next?.time }} WIB · {{ todayLabel }}
          </p>
        </div>

        <div class="shrink-0 rounded-lg bg-white/10 px-3 py-2 text-right ring-1 ring-white/15 sm:px-3.5 sm:py-2.5">
          <p class="text-[10px] font-medium tracking-wide text-white/70 uppercase">
            Menuju salat
          </p>
          <p class="mt-0.5 text-base font-bold tabular-nums sm:text-xl">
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
              : 'bg-white/10 text-white ring-1 ring-white/10'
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

      <div class="mt-4 grid grid-cols-2 gap-2">
        <RouterLink
          to="/kiblat"
          class="btn btn-sm min-w-0 border border-white/25 bg-white/10 px-2.5 text-white transition-colors hover:bg-white/20"
        >
          <AppIcon name="compass" :size="15" class="shrink-0" />
          <span class="truncate">Kompas Kiblat</span>
        </RouterLink>

        <RouterLink
          to="/dzikir"
          class="btn btn-sm min-w-0 border border-white/25 bg-white/10 px-2.5 text-white transition-colors hover:bg-white/20"
        >
          <AppIcon name="moon" :size="15" class="shrink-0" />
          <span class="truncate">Dzikir & Tasbih</span>
        </RouterLink>
      </div>
    </div>
  </section>
</template>