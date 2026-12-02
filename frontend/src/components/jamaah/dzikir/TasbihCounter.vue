<script setup lang="ts">
import { computed, onBeforeUnmount, ref } from 'vue'

import AppIcon from '@/components/ui/AppIcon.vue'
import { useToast } from '@/composables/useToast'
import { tasbihPresets } from '@/constants/dzikir'
import { useTasbihStore } from '@/stores/tasbih'
import { formatNumber } from '@/utils/format'

const RING_RADIUS = 54
const RING_LENGTH = 2 * Math.PI * RING_RADIUS
const targetOptions = [33, 99, 100, 0]

const store = useTasbihStore()
const { show } = useToast()

const ringOffset = computed(() => RING_LENGTH * (1 - store.progress / 100))
const targetLabel = computed(() =>
  store.target > 0 ? `dari ${formatNumber(store.target)}` : 'tanpa target',
)

const stats = computed(() => [
  { label: 'Putaran selesai', value: formatNumber(store.rounds) },
  { label: 'Total hitungan', value: formatNumber(store.total) },
])

function tap() {
  if (store.increment()) {
    show('Satu putaran selesai. Alhamdulillah!', 'success')
  }
}

// Reset butuh dua kali tekan agar hitungan tidak hilang karena salah sentuh.
const isConfirmingReset = ref(false)
let resetTimer: ReturnType<typeof setTimeout> | undefined

function requestReset() {
  if (!isConfirmingReset.value) {
    isConfirmingReset.value = true
    resetTimer = setTimeout(() => {
      isConfirmingReset.value = false
    }, 3000)

    return
  }

  clearTimeout(resetTimer)
  isConfirmingReset.value = false
  store.reset()
}

onBeforeUnmount(() => clearTimeout(resetTimer))
</script>

<template>
  <div class="space-y-5">
    <!-- Pilihan bacaan -->
    <div
      class="-mx-1 flex gap-2 overflow-x-auto px-1 pb-1"
      role="group"
      aria-label="Pilih bacaan dzikir"
    >
      <button
        v-for="item in tasbihPresets"
        :key="item.id"
        type="button"
        class="chip"
        :class="store.presetId === item.id && 'chip-active'"
        :aria-pressed="store.presetId === item.id"
        @click="store.selectPreset(item.id)"
      >
        {{ item.label }}
      </button>
    </div>

    <div class="grid gap-5 lg:grid-cols-5 lg:items-start">
      <!-- Bacaan -->
      <section class="card card-pad text-center lg:col-span-3">
        <p
          v-if="store.preset.arabic"
          dir="rtl"
          lang="ar"
          class="arabic text-3xl leading-loose text-text sm:text-4xl"
        >
          {{ store.preset.arabic }}
        </p>

        <p class="text-sm font-semibold text-primary-dark" :class="store.preset.arabic && 'mt-2'">
          {{ store.preset.latin }}
        </p>
        <p class="mt-1 text-xs text-text-secondary">{{ store.preset.meaning }}</p>

        <!-- Penghitung -->
        <div class="relative mx-auto mt-6 h-64 w-64 sm:h-72 sm:w-72">
          <svg
            class="absolute inset-0 h-full w-full -rotate-90"
            viewBox="0 0 120 120"
            aria-hidden="true"
          >
            <circle cx="60" cy="60" :r="RING_RADIUS" fill="none" stroke-width="5" class="stroke-primary-soft" />
            <circle
              cx="60"
              cy="60"
              :r="RING_RADIUS"
              fill="none"
              stroke-width="5"
              stroke-linecap="round"
              class="stroke-primary transition-all duration-200"
              :stroke-dasharray="RING_LENGTH"
              :stroke-dashoffset="ringOffset"
            />
          </svg>

          <button
            type="button"
            class="absolute inset-4 flex touch-manipulation flex-col items-center justify-center rounded-full bg-primary-dark text-white shadow-md transition select-none hover:bg-primary active:scale-95"
            aria-label="Tambah hitungan"
            @click="tap"
          >
            <span class="text-6xl font-extrabold tabular-nums">{{ formatNumber(store.count) }}</span>
            <span class="mt-1 text-xs font-medium text-white/80">{{ targetLabel }}</span>
            <span class="mt-3 text-[11px] text-white/60">Ketuk untuk menghitung</span>
          </button>
        </div>

        <p class="sr-only" aria-live="polite">
          Hitungan {{ store.count }} {{ targetLabel }}
        </p>

        <div class="mt-5 flex items-center justify-center gap-2">
          <button
            type="button"
            class="btn btn-outline btn-md"
            :disabled="store.count === 0"
            @click="store.undo()"
          >
            <AppIcon name="undo" :size="16" />
            Kurangi 1
          </button>

          <button
            type="button"
            class="btn btn-md"
            :class="isConfirmingReset ? 'btn-danger' : 'btn-ghost'"
            @click="requestReset"
          >
            <AppIcon name="refresh" :size="16" />
            {{ isConfirmingReset ? 'Ketuk lagi untuk reset' : 'Reset' }}
          </button>
        </div>
      </section>

      <!-- Pengaturan & ringkasan -->
      <aside class="space-y-4 lg:col-span-2">
        <section class="card card-pad">
          <p class="text-sm font-bold text-text">Target hitungan</p>

          <div class="mt-3 flex flex-wrap gap-2" role="group" aria-label="Pilih target hitungan">
            <button
              v-for="option in targetOptions"
              :key="option"
              type="button"
              class="chip"
              :class="store.target === option && 'chip-active'"
              :aria-pressed="store.target === option"
              @click="store.setTarget(option)"
            >
              {{ option === 0 ? 'Bebas' : option }}
            </button>
          </div>

          <p class="mt-2 text-[11px] text-text-muted">
            Mengganti target memulai hitungan dari awal.
          </p>
        </section>

        <section class="card card-pad">
          <div class="grid grid-cols-2 gap-3">
            <div v-for="stat in stats" :key="stat.label" class="rounded-xl bg-background p-3">
              <p class="text-[11px] text-text-muted">{{ stat.label }}</p>
              <p class="mt-1 text-xl font-extrabold text-primary-dark tabular-nums">
                {{ stat.value }}
              </p>
            </div>
          </div>

          <label
            class="mt-4 flex cursor-pointer items-center justify-between gap-3 rounded-lg border border-border bg-surface-muted/50 px-3.5 py-2.5"
          >
            <span>
              <span class="block text-sm font-semibold text-text">Getar saat menghitung</span>
              <span class="block text-xs text-text-muted">Hanya di perangkat yang mendukung</span>
            </span>
            <input v-model="store.haptics" type="checkbox" class="h-4 w-4 accent-primary" />
          </label>
        </section>
      </aside>
    </div>
  </div>
</template>

<style scoped>
.arabic {
  font-family: 'Amiri', 'Scheherazade New', 'Noto Naskh Arabic', 'Traditional Arabic', serif;
}
</style>
