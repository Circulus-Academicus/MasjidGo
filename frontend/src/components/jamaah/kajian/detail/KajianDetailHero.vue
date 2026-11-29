<script setup lang="ts">
import AppIcon from '@/components/ui/AppIcon.vue'
import AppImage from '@/components/ui/AppImage.vue'
import type { IconName } from '@/components/ui/icons'

withDefaults(
  defineProps<{
    image: string
    category: string
    status: string
    /** True bila pendaftaran/pengambilan sudah tertutup (penuh atau selesai). */
    isFull: boolean
    icon?: IconName
  }>(),
  {
    icon: 'bookOpen',
  },
)
</script>

<template>
  <section class="card relative overflow-hidden">
    <AppImage
      :src="image"
      :alt="`Ilustrasi ${category}`"
      wrapper-class="h-52 w-full sm:h-64 lg:h-72"
      loading="eager"
    />

    <div class="absolute inset-0 bg-gradient-to-t from-text/70 via-text/10 to-transparent" />

    <div
      class="absolute inset-x-4 top-4 flex flex-wrap items-start justify-between gap-2 sm:inset-x-5"
    >
      <span
        class="badge bg-surface/95 shadow-sm backdrop-blur"
        :class="isFull ? 'text-danger' : 'text-primary'"
      >
        <AppIcon :name="isFull ? 'close' : 'checkCircle'" :size="13" />
        {{ status }}
      </span>
    </div>

    <div class="absolute inset-x-4 bottom-4 sm:inset-x-5">
      <span
        class="inline-flex items-center gap-1.5 rounded-lg bg-white/15 px-2.5 py-1 text-xs font-semibold text-white backdrop-blur"
      >
        <AppIcon :name="icon" :size="13" />
        {{ category }}
      </span>
    </div>
  </section>
</template>
