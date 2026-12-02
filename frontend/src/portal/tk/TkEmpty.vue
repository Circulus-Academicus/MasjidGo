<script setup lang="ts">
import TkIcon from './TkIcon.vue'
import TkCard from './TkCard.vue'
import TkBtn from './TkBtn.vue'
defineProps<{ mode: 'loading' | 'empty' | 'error' }>()
defineEmits<{ reset: [] }>()
</script>
<template>
  <div v-if="mode === 'loading'" class="skeleton-wrap">
    <div class="skeleton title" />
    <div class="skeleton block" />
    <div class="skeleton block" />
    <div class="skeleton short" />
  </div>
  <TkCard v-else class="state-card">
    <div :class="['state-illustration', mode]">
      <TkIcon :name="mode === 'error' ? 'alert' : 'file'" :size="34" />
    </div>
    <h2>{{ mode === 'error' ? 'Data belum berhasil dimuat' : 'Belum ada data di sini' }}</h2>
    <p>
      {{
        mode === 'error'
          ? 'Periksa koneksi Anda, lalu coba kembali.'
          : 'Mulai tambahkan data agar aktivitas masjid tercatat rapi.'
      }}
    </p>
    <TkBtn :icon="mode === 'error' ? 'wifi' : 'plus'" @click="$emit('reset')">{{
      mode === 'error' ? 'Coba lagi' : 'Muat ulang'
    }}</TkBtn>
  </TkCard>
</template>
