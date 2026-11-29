<script setup lang="ts">
import { computed } from 'vue'

import AppIcon from '@/components/ui/AppIcon.vue'

const props = withDefaults(
  defineProps<{
    registered: number
    quota: number
    title?: string
    /** Satuan yang sudah terisi, mis. "peserta" atau "kupon". */
    usedLabel?: string
    /** Satuan sisa, mis. "kursi" atau "kupon". */
    leftLabel?: string
  }>(),
  {
    title: 'Kuota peserta',
    usedLabel: 'peserta',
    leftLabel: 'kursi',
  },
)

const percentage = computed(() => {
  if (props.quota <= 0) return 0

  return Math.min((props.registered / props.quota) * 100, 100)
})

const remaining = computed(() => Math.max(props.quota - props.registered, 0))
</script>

<template>
  <section class="card card-pad">
    <div class="flex items-center justify-between gap-3">
      <h3 class="text-sm font-bold text-text">{{ title }}</h3>

      <span class="text-xs font-semibold text-primary"> {{ Math.round(percentage) }}% terisi </span>
    </div>

    <div class="mt-3 h-2 overflow-hidden rounded-full bg-surface-muted">
      <div
        class="h-full rounded-full bg-primary transition-all"
        :style="{ width: `${percentage}%` }"
      />
    </div>

    <div class="mt-2.5 flex items-center justify-between gap-2 text-xs text-text-muted">
      <span>{{ registered }} dari {{ quota }} {{ usedLabel }}</span>
      <span class="font-semibold text-text-secondary">Sisa {{ remaining }} {{ leftLabel }}</span>
    </div>

    <p v-if="remaining > 0 && remaining <= 10" class="callout callout-warning mt-4">
      <AppIcon name="clock" :size="16" class="mt-0.5 shrink-0" />
      <span class="text-xs leading-relaxed">
        Kuota hampir penuh. Segera ambil bagianmu sebelum seluruhnya terisi.
      </span>
    </p>

    <p v-else-if="remaining === 0" class="callout callout-warning mt-4">
      <AppIcon name="info" :size="16" class="mt-0.5 shrink-0" />
      <span class="text-xs leading-relaxed"> Maaf, kuota sudah penuh. </span>
    </p>
  </section>
</template>
