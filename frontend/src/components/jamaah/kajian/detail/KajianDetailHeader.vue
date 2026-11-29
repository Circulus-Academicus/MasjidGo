<script setup lang="ts">
import AppIcon from '@/components/ui/AppIcon.vue'
import DetailToolbar from '@/components/ui/DetailToolbar.vue'

withDefaults(
  defineProps<{
    eyebrow?: string
    title?: string
    backTo?: string
    shareLabel?: string
  }>(),
  {
    eyebrow: 'Tiket kajian',
    title: 'Detail kajian',
    backTo: '/tiket?jenis=kajian',
    shareLabel: 'Bagikan kajian',
  },
)

defineEmits<{
  share: []
}>()
</script>

<template>
  <DetailToolbar :eyebrow="eyebrow" :title="title" :back-to="backTo">
    <template #actions>
      <button
        type="button"
        class="btn btn-outline btn-icon"
        :aria-label="shareLabel"
        @click="$emit('share')"
      >
        <AppIcon name="share" :size="18" />
      </button>
    </template>
  </DetailToolbar>
</template>
