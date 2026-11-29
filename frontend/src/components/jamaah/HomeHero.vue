<script setup lang="ts">
import { computed } from 'vue'

import { heroMosqueImage } from '@/mocks/mosques'
import { useAuthStore } from '@/stores/auth'
import { formatFullDate } from '@/utils/format'

const auth = useAuthStore()

const greeting = computed(() => {
  if (!auth.isLoggedIn) return 'Assalamu’alaikum'

  const name = auth.profile.name

  return `Assalamu’alaikum, ${name.split(' ')[0] ?? name}`
})
const today = formatFullDate()
</script>

<template>
  <section
    class="relative flex min-h-[190px] items-center overflow-hidden rounded-xl border border-border bg-primary-dark bg-cover bg-center px-5 py-6 sm:min-h-[220px] sm:px-8 lg:min-h-[280px] lg:px-10"
    :style="{ backgroundImage: `url(${heroMosqueImage})` }"
  >
    <!-- Overlay hijau emerald -->
    <div
      aria-hidden="true"
      class="absolute inset-0 bg-gradient-to-r from-emerald-950/95 via-emerald-900/75 to-emerald-800/35"
    ></div>

    <!-- Konten Hero -->
    <div class="relative z-10 max-w-2xl">
      <p class="text-xs font-semibold tracking-wide text-emerald-100 uppercase">
        {{ today }}
      </p>

      <h1 class="mt-2 text-2xl font-bold leading-tight text-white sm:text-3xl lg:text-4xl">
        {{ greeting }}
      </h1>

      <p class="mt-2 max-w-xl text-sm leading-relaxed text-white/90 sm:text-base">
        Temukan masjid, ikuti kajian, dan kelola tiket kegiatanmu dalam satu tempat.
      </p>
    </div>
  </section>
</template>
