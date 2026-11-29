<script setup lang="ts">
import AppIcon from '@/components/ui/AppIcon.vue'
import DetailToolbar from '@/components/ui/DetailToolbar.vue'

defineProps<{
  isBookmarked: boolean
}>()

const emit = defineEmits<{
  toggleBookmark: []
  share: []
}>()
</script>

<template>
  <DetailToolbar eyebrow="Detail masjid" title="Profil &amp; kegiatan" back-to="/jelajahi">
    <template #actions>
      <button
        type="button"
        class="btn btn-outline btn-icon"
        :class="isBookmarked && 'border-primary-muted bg-primary-soft text-primary'"
        :aria-pressed="isBookmarked"
        aria-label="Simpan ke favorit"
        @click="emit('toggleBookmark')"
      >
        <AppIcon name="bookmark" :size="18" />
      </button>

      <button
        type="button"
        class="btn btn-outline btn-icon"
        aria-label="Bagikan halaman masjid"
        @click="emit('share')"
      >
        <AppIcon name="share" :size="18" />
      </button>
    </template>
  </DetailToolbar>
</template>
