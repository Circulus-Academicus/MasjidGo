<script setup lang="ts">
import { useRouter } from 'vue-router'

import AppIcon from './AppIcon.vue'

const props = withDefaults(
  defineProps<{
    title: string
    eyebrow?: string
    /** Tujuan tombol kembali; jika kosong memakai riwayat browser. */
    backTo?: string
  }>(),
  {
    backTo: '',
  },
)

const router = useRouter()

function goBack() {
  if (props.backTo) {
    router.push(props.backTo)
    return
  }

  if (window.history.length > 1) {
    router.back()
    return
  }

  router.push('/')
}
</script>

<template>
  <div class="flex items-center justify-between gap-3">
    <div class="flex min-w-0 items-center gap-3">
      <button type="button" class="btn btn-outline btn-icon" aria-label="Kembali" @click="goBack">
        <AppIcon name="arrowLeft" :size="18" />
      </button>

      <div class="min-w-0">
        <p
          v-if="eyebrow"
          class="text-[11px] font-semibold tracking-[0.14em] text-text-muted uppercase"
        >
          {{ eyebrow }}
        </p>

        <h1 class="truncate text-base font-bold text-text sm:text-lg">
          {{ title }}
        </h1>
      </div>
    </div>

    <div v-if="$slots.actions" class="flex shrink-0 items-center gap-2">
      <slot name="actions" />
    </div>
  </div>
</template>
