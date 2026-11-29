<script setup lang="ts">
import { reactive } from 'vue'

import ModalHeader from '@/components/ui/ModalHeader.vue'

const emit = defineEmits<{
  save: []
  close: []
}>()

const options = [
  {
    key: 'kajianReminder',
    title: 'Pengingat jadwal kajian',
    description: 'Notifikasi sebelum kajian yang diikuti dimulai',
  },
  {
    key: 'ticketUpdate',
    title: 'Status tiket & kupon',
    description: 'Info tiket kajian dan kupon Jumat Berkah',
  },
  {
    key: 'donationNews',
    title: 'Kabar donasi',
    description: 'Update program donasi masjid sekitar',
  },
] as const

// Dummy: belum disimpan ke server.
const enabled = reactive<Record<(typeof options)[number]['key'], boolean>>({
  kajianReminder: true,
  ticketUpdate: true,
  donationNews: false,
})
</script>

<template>
  <div class="space-y-4 p-5 sm:p-6">
    <ModalHeader title="Pengaturan notifikasi" @close="emit('close')" />

    <div class="space-y-2.5">
      <label
        v-for="option in options"
        :key="option.key"
        class="flex cursor-pointer items-center justify-between gap-3 rounded-lg border border-border p-3.5"
      >
        <div>
          <p class="text-sm font-semibold text-text">{{ option.title }}</p>
          <p class="text-xs text-text-muted">{{ option.description }}</p>
        </div>
        <input v-model="enabled[option.key]" type="checkbox" class="h-4 w-4 accent-primary-dark" />
      </label>
    </div>

    <div class="flex justify-end gap-2 pt-2">
      <button type="button" class="btn btn-ghost btn-md" @click="emit('close')">Batal</button>
      <button
        type="button"
        class="btn btn-primary btn-md bg-primary-dark hover:bg-primary-hover"
        @click="emit('save')"
      >
        Simpan
      </button>
    </div>
  </div>
</template>
