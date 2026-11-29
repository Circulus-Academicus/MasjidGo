<script setup lang="ts">
import AppIcon from '@/components/ui/AppIcon.vue'
import type { DzikirItem } from '@/types/dzikir'

defineProps<{
  item: DzikirItem
}>()

defineEmits<{
  count: [item: DzikirItem]
}>()
</script>

<template>
  <article class="card card-pad">
    <div class="flex items-start justify-between gap-3">
      <h3 class="text-base font-bold text-text">{{ item.title }}</h3>

      <span class="badge badge-primary shrink-0">{{ item.count }}×</span>
    </div>

    <p dir="rtl" lang="ar" class="arabic mt-4 text-2xl leading-loose text-text sm:text-3xl">
      {{ item.arabic }}
    </p>

    <p class="mt-3 text-sm font-medium leading-relaxed text-primary-dark">{{ item.latin }}</p>
    <p class="mt-2 text-sm leading-relaxed text-text-secondary">{{ item.meaning }}</p>

    <p v-if="item.note" class="callout callout-primary mt-3 text-xs">{{ item.note }}</p>

    <div class="mt-4 flex flex-wrap items-center justify-between gap-2 border-t border-border pt-3">
      <span class="text-[11px] text-text-muted">
        {{ item.source ? `Sumber: ${item.source}` : 'Dzikir umum' }}
      </span>

      <button
        v-if="item.counterId && item.count > 1"
        type="button"
        class="btn btn-outline btn-sm"
        @click="$emit('count', item)"
      >
        <AppIcon name="sparkles" :size="14" />
        Hitung dengan tasbih
      </button>
    </div>
  </article>
</template>

<style scoped>
.arabic {
  font-family: 'Amiri', 'Scheherazade New', 'Noto Naskh Arabic', 'Traditional Arabic', serif;
}
</style>
