<script setup lang="ts">
import { computed, onMounted, onUnmounted } from 'vue'
import { X, FileText, Download } from 'lucide-vue-next'

const props = defineProps<{
  isOpen: boolean
  url: string
  title?: string
}>()

const displayUrl = computed(() => {
  if (!props.url) return ''
  if (
    props.url.startsWith('http://') ||
    props.url.startsWith('https://') ||
    props.url.startsWith('data:') ||
    props.url.startsWith('blob:')
  ) {
    return props.url
  }
  const clean = props.url.replace(/^\/+/, '')
  if (!clean.startsWith('uploads/')) {
    return '/uploads/' + clean
  }
  return '/' + clean
})

const emit = defineEmits<{
  (e: 'close'): void
}>()

function handleKeyDown(e: KeyboardEvent) {
  if (e.key === 'Escape' && props.isOpen) {
    emit('close')
  }
}

onMounted(() => {
  window.addEventListener('keydown', handleKeyDown)
})

onUnmounted(() => {
  window.removeEventListener('keydown', handleKeyDown)
})
</script>

<template>
  <div
    v-if="isOpen"
    class="fixed inset-0 z-50 flex items-center justify-center p-4 bg-slate-950/70"
    role="dialog"
    aria-modal="true"
  >
    <div class="bg-surface rounded-xl border border-line max-w-4xl w-full h-[85vh] flex flex-col shadow-2xl overflow-hidden">
      <!-- Modal Header -->
      <div class="px-5 py-3 border-b border-line flex items-center justify-between bg-slate-50">
        <div class="flex items-center gap-2">
          <FileText class="w-4 h-4 text-primary-700" />
          <h3 class="text-xs font-bold text-content-primary">{{ title || 'Pratinjau Dokumen SK Takmir' }}</h3>
        </div>

        <div class="flex items-center gap-2">
          <a
            :href="displayUrl"
            target="_blank"
            rel="noopener noreferrer"
            class="px-2.5 py-1 text-xs font-semibold rounded bg-slate-100 text-content-primary hover:bg-slate-200 transition flex items-center gap-1 border border-line"
          >
            <Download class="w-3.5 h-3.5" />
            <span>Buka di Tab Baru</span>
          </a>
          <button
            type="button"
            @click="emit('close')"
            class="p-1 rounded text-content-secondary hover:text-content-primary transition"
            aria-label="Tutup Pratinjau"
          >
            <X class="w-5 h-5" />
          </button>
        </div>
      </div>

      <!-- Content Viewer -->
      <div class="flex-1 bg-slate-100 overflow-auto p-2 flex items-center justify-center">
        <iframe
          v-if="displayUrl.includes('.pdf') || displayUrl.startsWith('data:application/pdf')"
          :src="displayUrl"
          class="w-full h-full border-0 rounded bg-white"
          title="Dokumen SK Takmir"
        ></iframe>
        <img
          v-else
          :src="displayUrl"
          alt="Dokumen SK Takmir"
          class="max-w-full max-h-full object-contain rounded shadow-sm bg-white"
        />
      </div>
    </div>
  </div>
</template>
