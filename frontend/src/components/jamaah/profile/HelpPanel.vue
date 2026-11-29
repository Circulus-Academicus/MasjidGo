<script setup lang="ts">
import ModalHeader from '@/components/ui/ModalHeader.vue'

defineEmits<{
  close: []
}>()
</script>

<template>
  <div class="space-y-4 p-5 sm:p-6">
    <ModalHeader title="Bantuan & dukungan" @close="$emit('close')" />

    <p class="text-sm leading-relaxed text-text-secondary">
      Butuh bantuan terkait pendaftaran kajian, e-tiket, atau verifikasi program masjid? Hubungi
      admin MasjidGo melalui kanal resmi di bawah ini.
    </p>

    <div class="rounded-lg border border-primary-muted bg-primary-soft/50 p-3.5 text-xs text-text">
      <p class="font-bold text-primary-dark">Kontak Admin MasjidGo</p>
      <p class="mt-1 text-text-secondary">
        Email: bantuan@masjidgo.id · Jam layanan 08.00–20.00 WIB
      </p>
    </div>

    <button type="button" class="btn btn-outline btn-md w-full" @click="$emit('close')">
      Tutup
    </button>
  </div>
</template>
