<script setup lang="ts">
import { computed } from 'vue'

import EmptyState from '@/components/ui/EmptyState.vue'

const props = defineProps<{
  category: string
  kind?: 'kajian' | 'jumat'
}>()

const actionTo = computed(() =>
  props.kind === 'jumat' ? '/tiket?jenis=jumat-berkah' : '/tiket?jenis=kajian',
)
</script>

<template>
  <EmptyState
    icon="ticket"
    title="Belum ada tiket"
    :description="`Kamu belum memiliki ${category}. Ikuti kegiatan masjid dan tiketmu akan muncul di halaman ini.`"
    action-label="Cari kegiatan"
    :action-to="actionTo"
  />
</template>
