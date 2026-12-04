<script setup lang="ts">
import { computed } from 'vue'

import AppIcon from '@/components/ui/AppIcon.vue'

const props = defineProps<{
  description: string
  fullDescription: string
  facilities: string[]
  isExpanded: boolean
}>()

const emit = defineEmits<{
  toggle: []
}>()

const hasMoreDescription = computed(() => {
  const shortText = props.description?.trim() ?? ''
  const fullText = props.fullDescription?.trim() ?? ''
  return fullText.length > shortText.length
})
</script>

<template>
  <section class="card card-pad space-y-4">
    <h3 class="text-base font-bold text-text">Tentang masjid</h3>

    <p class="text-sm leading-7 text-text-secondary">
      {{ isExpanded ? fullDescription : description }}
    </p>

    <button v-if="hasMoreDescription" type="button" class="link-more" @click="emit('toggle')">
      {{ isExpanded ? 'Tampilkan lebih sedikit' : 'Selengkapnya' }}
      <AppIcon
        name="chevronDown"
        :size="15"
        class="transition"
        :class="isExpanded && 'rotate-180'"
      />
    </button>

    <div v-if="facilities.length" class="border-t border-border pt-4">
      <p class="text-xs font-semibold tracking-wide text-text-muted uppercase">Fasilitas</p>

      <ul class="mt-2.5 flex flex-wrap gap-x-5 gap-y-2">
        <li
          v-for="facility in facilities"
          :key="facility"
          class="inline-flex items-center gap-1.5 text-xs font-medium text-text-secondary"
        >
          <AppIcon name="check" :size="13" class="text-primary" />
          {{ facility }}
        </li>
      </ul>
    </div>
  </section>
</template>