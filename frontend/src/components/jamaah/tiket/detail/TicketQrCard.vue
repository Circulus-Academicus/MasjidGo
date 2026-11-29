<script setup lang="ts">
import AppIcon from '@/components/ui/AppIcon.vue'
</script>

<template>
  <section class="card card-pad text-center">
    <h2 class="text-sm font-bold text-text">Kode QR tiket</h2>

    <p class="mt-1 text-xs leading-relaxed text-text-secondary">
      Tunjukkan kode ini kepada panitia untuk verifikasi kehadiran.
    </p>

    <!-- Placeholder: ganti dengan QR sungguhan saat backend menyediakan kodenya. -->
    <div
      class="mx-auto mt-4 flex aspect-square w-full max-w-56 flex-col items-center justify-center rounded-lg border-2 border-dashed border-primary-muted bg-primary-soft p-4"
    >
      <AppIcon name="qr" :size="56" class="text-primary" />
      <p class="mt-2 text-[11px] font-semibold text-primary-dark">Pratinjau QR</p>
    </div>
  </section>
</template>
