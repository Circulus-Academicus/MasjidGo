<script setup lang="ts">
import { computed } from 'vue'

import AppIcon from '@/components/ui/AppIcon.vue'

const props = defineProps<{
  mosqueName?: string
}>()

const steps = computed(() => [
  {
    number: 1,
    title: 'Ambil kupon di aplikasi',
    description:
      'Pastikan kamu telah menekan tombol ambil kupon saat kuota masih tersedia di halaman ini.',
  },
  {
    number: 2,
    title: 'Hadir Sholat Jumat di masjid',
    description: `Datang tepat waktu ke ${props.mosqueName || 'masjid penyelenggara'} untuk menunaikan ibadah Sholat Jumat secara berjamaah.`,
  },
  {
    number: 3,
    title: 'Buka menu Tiket saya',
    description:
      'Tunjukkan kode QR kupon digital kepada panitia di meja pembagian Jumat Berkah setelah selesai sholat.',
  },
])
</script>

<template>
  <section class="card card-pad space-y-4">
    <div class="flex items-center gap-2">
      <AppIcon name="bookOpen" :size="18" class="shrink-0 text-primary" />
      <h2 class="text-base font-bold text-text">Panduan pengambilan & adab</h2>
    </div>

    <ol class="space-y-3">
      <li
        v-for="step in steps"
        :key="step.number"
        class="flex items-start gap-3.5 rounded-xl bg-background p-3.5 sm:p-4"
      >
        <span
          class="flex h-7 w-7 shrink-0 items-center justify-center rounded-full bg-primary text-xs font-bold text-white"
        >
          {{ step.number }}
        </span>

        <div class="min-w-0 space-y-1">
          <h3 class="text-sm font-bold text-text">{{ step.title }}</h3>
          <p class="text-xs leading-relaxed text-text-secondary sm:text-sm">
            {{ step.description }}
          </p>
        </div>
      </li>
    </ol>

    <div
      class="flex items-start gap-3 rounded-xl border border-warning/20 bg-warning-soft p-3.5 text-xs leading-relaxed text-text-secondary sm:items-center"
    >
      <AppIcon name="heart" :size="16" class="mt-0.5 shrink-0 text-warning sm:mt-0" />
      <p>
        Mari saling mendahulukan sesama jamaah yang lebih membutuhkan dan menjaga ketertiban
        antrean bersama.
      </p>
    </div>
  </section>
</template>