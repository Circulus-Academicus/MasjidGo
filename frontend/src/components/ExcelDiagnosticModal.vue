<script setup lang="ts">
import { onMounted, onUnmounted } from 'vue'
import { AlertTriangle, X } from 'lucide-vue-next'
import type { ExcelRowError } from '@/types'

const props = defineProps<{
  isOpen: boolean
  errors: ExcelRowError[]
  message?: string
}>()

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
    class="fixed inset-0 z-50 flex items-center justify-center p-4 bg-slate-900/60"
    role="dialog"
    aria-modal="true"
    aria-labelledby="diagnostic-title"
  >
    <div class="bg-surface rounded-xl border border-line max-w-2xl w-full max-h-[85vh] flex flex-col shadow-xl overflow-hidden animate-in fade-in zoom-in-95">
      <!-- Modal Header -->
      <div class="px-6 py-4 border-b border-line flex items-center justify-between bg-red-50">
        <div class="flex items-center gap-2.5">
          <div class="w-8 h-8 rounded-full bg-red-100 flex items-center justify-center text-semantic-danger">
            <AlertTriangle class="w-5 h-5" />
          </div>
          <div>
            <h3 id="diagnostic-title" class="text-base font-bold text-red-950">
              Validasi Berkas Excel Gagal (HTTP 422)
            </h3>
            <p class="text-xs text-red-800">
              {{ message || 'Terdapat kesalahan format baris atau kolom pada lembar kerja Excel Anda.' }}
            </p>
          </div>
        </div>
        <button
          type="button"
          @click="emit('close')"
          class="p-1.5 rounded-lg text-red-900 hover:bg-red-200 transition"
          aria-label="Tutup dialog"
        >
          <X class="w-5 h-5" />
        </button>
      </div>

      <!-- Table Body -->
      <div class="p-6 overflow-y-auto flex-1">
        <p class="text-xs text-content-secondary mb-3">
          Silakan perbaiki data pada baris-baris berikut di berkas Excel Anda, lalu lakukan unggah ulang:
        </p>

        <div class="border border-line rounded-lg overflow-hidden">
          <table class="w-full text-left text-xs border-collapse">
            <thead class="bg-slate-50 border-b border-line text-content-secondary">
              <tr>
                <th class="py-2.5 px-3 font-semibold text-center w-16">Baris</th>
                <th class="py-2.5 px-3 font-semibold w-28">Kolom</th>
                <th class="py-2.5 px-3 font-semibold">Uraian Kesalahan</th>
              </tr>
            </thead>
            <tbody class="divide-y divide-line text-content-primary">
              <tr
                v-for="(item, idx) in errors"
                :key="idx"
                class="hover:bg-slate-50 transition"
              >
                <td class="py-2.5 px-3 text-center font-bold tabular-nums text-semantic-danger">
                  #{{ item.row }}
                </td>
                <td class="py-2.5 px-3 font-medium text-slate-700">
                  <span class="px-2 py-0.5 rounded bg-slate-100 border border-line">
                    {{ item.column }}
                  </span>
                </td>
                <td class="py-2.5 px-3 text-content-secondary">
                  {{ item.message }}
                </td>
              </tr>
            </tbody>
          </table>
        </div>
      </div>

      <!-- Modal Footer -->
      <div class="px-6 py-3 border-t border-line bg-slate-50 flex items-center justify-end">
        <button
          type="button"
          @click="emit('close')"
          class="px-4 py-2 text-xs font-semibold rounded-lg bg-content-primary text-white hover:bg-slate-800 transition"
        >
          Tutup & Koreksi Berkas
        </button>
      </div>
    </div>
  </div>
</template>
